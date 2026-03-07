package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/yourusername/bus-tracking-platform/internal/models"
)

// Sentinel errors
var (
	ErrTripNotFound      = errors.New("trip not found")
	ErrTripNotScheduled  = errors.New("trip must be in 'scheduled' state to start")
	ErrTripNotInProgress = errors.New("trip must be in 'in_progress' state to end")
	ErrTripAlreadyActive = errors.New("driver already has an active trip in progress")
	ErrNotTripDriver     = errors.New("you are not the assigned driver for this trip")
	ErrBusNotOwned       = errors.New("bus does not belong to your operator")
	ErrRouteNotOwned     = errors.New("route does not belong to your operator")
)

// CreateTripRequest is the payload an operator sends to schedule a new trip.
type CreateTripRequest struct {
	RouteID        uuid.UUID `json:"route_id"`
	BusID          uuid.UUID `json:"bus_id"`
	DriverID       uuid.UUID `json:"driver_id"`
	ScheduledStart time.Time `json:"scheduled_start"`
	ScheduledEnd   time.Time `json:"scheduled_end"`
}

// CreateTrip schedules a new trip. Validates that the bus and route both
// belong to the calling operator before creating.
func (s *TripService) CreateTrip(ctx context.Context, operatorID uuid.UUID, req CreateTripRequest) (*models.Trip, error) {
	if req.RouteID == uuid.Nil || req.BusID == uuid.Nil || req.DriverID == uuid.Nil {
		return nil, errors.New("route_id, bus_id, and driver_id are required")
	}
	if req.ScheduledStart.IsZero() || req.ScheduledEnd.IsZero() {
		return nil, errors.New("scheduled_start and scheduled_end are required")
	}
	if !req.ScheduledEnd.After(req.ScheduledStart) {
		return nil, errors.New("scheduled_end must be after scheduled_start")
	}

	// Verify bus belongs to this operator
	bus, err := s.busRepo.GetByID(ctx, req.BusID)
	if err != nil {
		return nil, fmt.Errorf("bus not found: %w", err)
	}
	if bus.OperatorID != operatorID {
		return nil, ErrBusNotOwned
	}

	// Verify route belongs to this operator
	route, err := s.routeRepo.GetByID(ctx, req.RouteID)
	if err != nil {
		return nil, fmt.Errorf("route not found: %w", err)
	}
	if route.OperatorID != operatorID {
		return nil, ErrRouteNotOwned
	}

	trip := &models.Trip{
		ID:             uuid.New(),
		RouteID:        req.RouteID,
		BusID:          req.BusID,
		DriverID:       req.DriverID,
		ScheduledStart: req.ScheduledStart,
		ScheduledEnd:   req.ScheduledEnd,
		Status:         models.TripScheduled,
		LastUpdated:    time.Now(),
	}

	if err := s.tripRepo.Create(ctx, trip); err != nil {
		return nil, fmt.Errorf("creating trip: %w", err)
	}

	return trip, nil
}

// GetTrip returns a single trip by ID.
func (s *TripService) GetTrip(ctx context.Context, id uuid.UUID) (*models.Trip, error) {
	trip, err := s.tripRepo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrTripNotFound
	}
	return trip, nil
}

// GetActiveTrips returns all trips currently in progress.
func (s *TripService) GetActiveTrips(ctx context.Context) ([]*models.Trip, error) {
	return s.tripRepo.GetActive(ctx)
}

// GetTripsByRoute returns all trips for a given route.
func (s *TripService) GetTripsByRoute(ctx context.Context, routeID uuid.UUID) ([]*models.Trip, error) {
	return s.tripRepo.GetByRouteID(ctx, routeID)
}

// GetMyTrips returns all trips assigned to a driver.
func (s *TripService) GetMyTrips(ctx context.Context, driverID uuid.UUID) ([]*models.Trip, error) {
	return s.tripRepo.GetByDriverID(ctx, driverID)
}

// StartTrip transitions a scheduled trip to in_progress.
// Only the assigned driver may start a trip.
func (s *TripService) StartTrip(ctx context.Context, tripID, driverID uuid.UUID) (*models.Trip, error) {
	trip, err := s.tripRepo.GetByID(ctx, tripID)
	if err != nil {
		return nil, ErrTripNotFound
	}
	if trip.DriverID != driverID {
		return nil, ErrNotTripDriver
	}
	if trip.Status != models.TripScheduled {
		return nil, ErrTripNotScheduled
	}

	// Ensure the driver has no other trip currently in progress
	driverTrips, err := s.tripRepo.GetByDriverID(ctx, driverID)
	if err != nil {
		return nil, fmt.Errorf("checking driver trips: %w", err)
	}
	for _, t := range driverTrips {
		if t.ID != tripID && t.Status == models.TripInProgress {
			return nil, ErrTripAlreadyActive
		}
	}

	now := time.Now()

	if err := s.tripRepo.UpdateStatus(ctx, tripID, models.TripInProgress); err != nil {
		return nil, fmt.Errorf("updating trip status: %w", err)
	}
	if err := s.tripRepo.SetActualStart(ctx, tripID, now); err != nil {
		return nil, fmt.Errorf("setting actual start: %w", err)
	}

	trip.Status = models.TripInProgress
	trip.ActualStart = &now
	return trip, nil
}

// EndTrip transitions an in_progress trip to completed.
// Only the assigned driver may end a trip.
func (s *TripService) EndTrip(ctx context.Context, tripID, driverID uuid.UUID) (*models.Trip, error) {
	trip, err := s.tripRepo.GetByID(ctx, tripID)
	if err != nil {
		return nil, ErrTripNotFound
	}
	if trip.DriverID != driverID {
		return nil, ErrNotTripDriver
	}
	if trip.Status != models.TripInProgress {
		return nil, ErrTripNotInProgress
	}

	now := time.Now()

	if err := s.tripRepo.UpdateStatus(ctx, tripID, models.TripCompleted); err != nil {
		return nil, fmt.Errorf("updating trip status: %w", err)
	}
	if err := s.tripRepo.SetActualEnd(ctx, tripID, now); err != nil {
		return nil, fmt.Errorf("setting actual end: %w", err)
	}

	trip.Status = models.TripCompleted
	trip.ActualEnd = &now
	return trip, nil
}

// CancelTrip allows an operator to cancel a scheduled or in_progress trip.
func (s *TripService) CancelTrip(ctx context.Context, tripID, operatorID uuid.UUID) error {
	trip, err := s.tripRepo.GetByID(ctx, tripID)
	if err != nil {
		return ErrTripNotFound
	}
	if trip.Status == models.TripCompleted || trip.Status == models.TripCancelled {
		return fmt.Errorf("cannot cancel a trip with status '%s'", trip.Status)
	}

	// Verify the trip's route belongs to this operator
	route, err := s.routeRepo.GetByID(ctx, trip.RouteID)
	if err != nil {
		return fmt.Errorf("fetching route: %w", err)
	}
	if route.OperatorID != operatorID {
		return ErrRouteNotOwned
	}

	return s.tripRepo.UpdateStatus(ctx, tripID, models.TripCancelled)
}