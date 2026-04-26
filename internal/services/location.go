package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
	"github.com/yourusername/bus-tracking-platform/internal/models"
	geo "github.com/yourusername/bus-tracking-platform/pkg/geospatial"
)

const (
	redisLocationKey = "bus:location:%s"
	locationTTL      = 5 * time.Minute

	// Bus must be within 80m of a stop to be considered "arrived"
	arrivalRadiusMeters = 80.0
	// Bus must move beyond 120m from a stop to be considered "departed"
	departureRadiusMeters = 120.0
)

var (
	ErrTripNotActive = errors.New("trip is not currently in progress")
	ErrInvalidCoords = errors.New("invalid GPS coordinates")
)

// ProcessGPSUpdate is the core real-time pipeline:
// validate → persist → update trip → cache → detect stops → broadcast
func (s *LocationService) ProcessGPSUpdate(ctx context.Context, tripID uuid.UUID, update *models.GPSUpdate) error {
	// 1. Validate coordinates
	if !geo.ValidateGPSCoordinates(update.Latitude, update.Longitude) {
		return ErrInvalidCoords
	}

	// 2. Fetch trip — verify active and get route/bus IDs
	trip, err := s.tripRepo.GetByID(ctx, tripID)
	if err != nil {
		return fmt.Errorf("trip not found: %w", err)
	}
	if trip.Status != models.TripInProgress {
		return ErrTripNotActive
	}

	if update.Timestamp.IsZero() {
		update.Timestamp = time.Now()
	}

	// 3. Persist GPS point
	gpsLocation := &models.GPSLocation{
		ID:        uuid.New(),
		TripID:    tripID,
		BusID:     trip.BusID,
		Latitude:  update.Latitude,
		Longitude: update.Longitude,
		Accuracy:  update.Accuracy,
		Speed:     update.Speed,
		Heading:   update.Heading,
		Timestamp: update.Timestamp,
	}
	if err := s.gpsRepo.Insert(ctx, gpsLocation); err != nil {
		return fmt.Errorf("saving GPS location: %w", err)
	}

	// 4. Update trip's current lat/lng
	if err := s.tripRepo.UpdateLocation(ctx, tripID, update.Latitude, update.Longitude); err != nil {
		log.Warn().Err(err).Str("trip_id", tripID.String()).Msg("failed to update trip location")
	}

	// 5. Build base broadcast payload
	busPos := geo.Point{Lat: update.Latitude, Lng: update.Longitude}
	locationUpdate := &models.BusLocationUpdate{
		TripID:    tripID,
		BusID:     trip.BusID,
		RouteID:   trip.RouteID,
		Latitude:  update.Latitude,
		Longitude: update.Longitude,
		Speed:     update.Speed,
		Heading:   update.Heading,
		Timestamp: update.Timestamp,
	}

	// 6. Stop detection and ETA calculation
	nextStopID, nextStopETA := s.processStops(ctx, trip, busPos, update.Speed, locationUpdate)
	locationUpdate.NextStopID = nextStopID
	locationUpdate.NextStopETA = nextStopETA

	// 7. Cache in Redis (best-effort — don't fail the pipeline if Redis is down)
	if err := s.cacheLocation(ctx, tripID, locationUpdate); err != nil {
		log.Warn().Err(err).Str("trip_id", tripID.String()).Msg("failed to cache location in Redis")
	}

	// 8. Broadcast location update to all passengers on this route
	if err := s.hub.BroadcastLocationUpdate(trip.RouteID, locationUpdate); err != nil {
		log.Warn().Err(err).Str("trip_id", tripID.String()).Msg("failed to broadcast location update")
	}

	return nil
}

// processStops checks each stop on the route, detects arrivals/departures,
// updates trip_stop_statuses, broadcasts stop events, and returns the next stop + ETA.
func (s *LocationService) processStops(
	ctx context.Context,
	trip *models.Trip,
	busPos geo.Point,
	speedKmh float64,
	locationUpdate *models.BusLocationUpdate,
) (*uuid.UUID, *int) {
	routeStops, err := s.routeRepo.GetRouteStops(ctx, trip.RouteID)
	if err != nil || len(routeStops) == 0 {
		return nil, nil
	}

	stopStatuses, err := s.tssRepo.GetByTrip(ctx, trip.ID)
	if err != nil {
		if initErr := s.tssRepo.InitForTrip(ctx, trip.ID, routeStops); initErr != nil {
			log.Warn().Err(initErr).Str("trip_id", trip.ID.String()).Msg("failed to init stop statuses")
			return nil, nil
		}
		stopStatuses, _ = s.tssRepo.GetByTrip(ctx, trip.ID)
	}

	statusByStop := make(map[uuid.UUID]*models.TripStopStatus)
	for _, ss := range stopStatuses {
		statusByStop[ss.StopID] = ss
	}

	var nextStopID *uuid.UUID
	var nextStopETA *int

	for _, rs := range routeStops {
		stop, err := s.stopRepo.GetByID(ctx, rs.StopID)
		if err != nil {
			continue
		}

		stopPos := geo.Point{Lat: stop.Latitude, Lng: stop.Longitude}
		distance := geo.Distance(busPos, stopPos)
		ss := statusByStop[rs.StopID]

		if ss == nil {
			continue
		}

		now := time.Now()

		switch ss.Status {
		case models.StopPending, models.StopApproaching:
			if geo.IsWithinRadius(stopPos, busPos, arrivalRadiusMeters) {
				if err := s.tssRepo.SetArrival(ctx, trip.ID, rs.StopID, now); err != nil {
					log.Warn().Err(err).Str("stop_id", rs.StopID.String()).Msg("failed to set arrival")
				}
				if err := s.tripRepo.UpdateCurrentStop(ctx, trip.ID, &rs.StopID); err != nil {
					log.Warn().Err(err).Str("stop_id", rs.StopID.String()).Msg("failed to update current stop")
				}
				locationUpdate.CurrentStopID = &rs.StopID

				s.hub.BroadcastStopUpdate(trip.RouteID, map[string]interface{}{
					"trip_id":   trip.ID,
					"stop_id":   rs.StopID,
					"stop_name": stop.Name,
					"status":    models.StopArrived,
					"time":      now,
				})

			} else if distance < 500 && ss.Status == models.StopPending {
				if err := s.tssRepo.UpdateStatus(ctx, trip.ID, rs.StopID, models.StopApproaching); err != nil {
					log.Warn().Err(err).Str("stop_id", rs.StopID.String()).Msg("failed to update approaching status")
				}

				etaSeconds := geo.CalculateETA(distance, speedKmh)
				if etaSeconds > 0 {
					eta := now.Add(time.Duration(etaSeconds) * time.Second)
					s.tssRepo.SetEstimatedArrival(ctx, trip.ID, rs.StopID, eta)

					stopIDCopy := rs.StopID
					nextStopID = &stopIDCopy
					nextStopETA = &etaSeconds

					s.hub.BroadcastStopUpdate(trip.RouteID, map[string]interface{}{
						"trip_id":   trip.ID,
						"stop_id":   rs.StopID,
						"stop_name": stop.Name,
						"status":    models.StopApproaching,
						"eta_secs":  etaSeconds,
						"eta_time":  eta,
					})
				}
			} else if nextStopID == nil {
				etaSeconds := geo.CalculateETA(distance, speedKmh)
				stopIDCopy := rs.StopID
				nextStopID = &stopIDCopy
				if etaSeconds > 0 {
					nextStopETA = &etaSeconds
				}
			}

		case models.StopArrived:
			if !geo.IsWithinRadius(stopPos, busPos, departureRadiusMeters) {
				if err := s.tssRepo.SetDeparture(ctx, trip.ID, rs.StopID, now); err != nil {
					log.Warn().Err(err).Str("stop_id", rs.StopID.String()).Msg("failed to set departure")
				}

				s.hub.BroadcastStopUpdate(trip.RouteID, map[string]interface{}{
					"trip_id":   trip.ID,
					"stop_id":   rs.StopID,
					"stop_name": stop.Name,
					"status":    models.StopDeparted,
					"time":      now,
				})
			}
		}
	}

	return nextStopID, nextStopETA
}

// GetLatestLocation returns the cached latest location, falling back to DB transparently.
// Redis errors are logged but never surfaced to the caller.
func (s *LocationService) GetLatestLocation(ctx context.Context, tripID uuid.UUID) (*models.BusLocationUpdate, error) {
	key := fmt.Sprintf(redisLocationKey, tripID.String())
	data, err := s.redis.Get(ctx, key).Bytes()
	if err == nil {
		var loc models.BusLocationUpdate
		if jsonErr := json.Unmarshal(data, &loc); jsonErr == nil {
			return &loc, nil
		}
		log.Warn().Str("trip_id", tripID.String()).Msg("corrupted location cache entry, falling back to DB")
	} else if !errors.Is(err, redis.Nil) {
		// Redis is down — log and fall through silently
		log.Warn().Err(err).Str("trip_id", tripID.String()).Msg("Redis unavailable, falling back to DB for location")
	}

	// Fall back to DB (cache miss, Redis down, or corrupted entry)
	gpsLoc, err := s.gpsRepo.GetLatest(ctx, tripID)
	if err != nil {
		return nil, fmt.Errorf("no location data found for trip: %w", err)
	}

	return &models.BusLocationUpdate{
		TripID:    gpsLoc.TripID,
		BusID:     gpsLoc.BusID,
		Latitude:  gpsLoc.Latitude,
		Longitude: gpsLoc.Longitude,
		Speed:     gpsLoc.Speed,
		Heading:   gpsLoc.Heading,
		Timestamp: gpsLoc.Timestamp,
	}, nil
}

// GetLocationTrail returns the last N GPS points for a trip.
func (s *LocationService) GetLocationTrail(ctx context.Context, tripID uuid.UUID, limit int) ([]*models.GPSLocation, error) {
	return s.gpsRepo.GetTrail(ctx, tripID, limit)
}

// GetStopStatuses returns all stop statuses for a trip.
func (s *LocationService) GetStopStatuses(ctx context.Context, tripID uuid.UUID) ([]*models.TripStopStatus, error) {
	return s.tssRepo.GetByTrip(ctx, tripID)
}

func (s *LocationService) cacheLocation(ctx context.Context, tripID uuid.UUID, loc *models.BusLocationUpdate) error {
	data, err := json.Marshal(loc)
	if err != nil {
		return err
	}
	return s.redis.Set(ctx, fmt.Sprintf(redisLocationKey, tripID.String()), data, locationTTL).Err()
}