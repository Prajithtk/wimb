package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/yourusername/bus-tracking-platform/internal/models"
)

const (
	// Redis key prefix for latest bus location: "bus:location:<trip_id>"
	redisLocationKey = "bus:location:%s"
	// How long to keep the cached location in Redis
	locationTTL = 5 * time.Minute
)

var (
	ErrTripNotActive  = errors.New("trip is not currently in progress")
	ErrInvalidCoords  = errors.New("invalid GPS coordinates")
)

// ProcessGPSUpdate is the core of real-time tracking.
// It validates, persists, caches, and broadcasts a driver's location update.
func (s *LocationService) ProcessGPSUpdate(ctx context.Context, tripID uuid.UUID, update *models.GPSUpdate) error {
	// 1. Validate coordinates
	if update.Latitude < -90 || update.Latitude > 90 {
		return ErrInvalidCoords
	}
	if update.Longitude < -180 || update.Longitude > 180 {
		return ErrInvalidCoords
	}

	// 2. Fetch trip to verify it's active and get route/bus info
	trip, err := s.tripRepo.GetByID(ctx, tripID)
	if err != nil {
		return fmt.Errorf("trip not found: %w", err)
	}
	if trip.Status != models.TripInProgress {
		return ErrTripNotActive
	}

	// 3. Set timestamp if not provided by client
	if update.Timestamp.IsZero() {
		update.Timestamp = time.Now()
	}

	// 4. Persist GPS point to database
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

	// 5. Update the trip's current position in the trips table
	if err := s.tripRepo.UpdateLocation(ctx, tripID, update.Latitude, update.Longitude); err != nil {
		// Non-fatal — log but continue
		fmt.Printf("warning: failed to update trip location: %v\n", err)
	}

	// 6. Cache latest location in Redis for fast passenger reads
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

	if err := s.cacheLocation(ctx, tripID, locationUpdate); err != nil {
		// Non-fatal — log but continue
		fmt.Printf("warning: failed to cache location: %v\n", err)
	}

	// 7. Broadcast to all passengers watching this route via WebSocket
	if err := s.hub.BroadcastLocationUpdate(trip.RouteID, locationUpdate); err != nil {
		fmt.Printf("warning: failed to broadcast location: %v\n", err)
	}

	return nil
}

// GetLatestLocation returns the most recent cached location for a trip.
// Falls back to the database if Redis doesn't have it.
func (s *LocationService) GetLatestLocation(ctx context.Context, tripID uuid.UUID) (*models.BusLocationUpdate, error) {
	// Try Redis first
	key := fmt.Sprintf(redisLocationKey, tripID.String())
	data, err := s.redis.Get(ctx, key).Bytes()
	if err == nil {
		var loc models.BusLocationUpdate
		if err := json.Unmarshal(data, &loc); err == nil {
			return &loc, nil
		}
	}

	// Fall back to DB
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

// GetLocationTrail returns the last N GPS points for a trip (for drawing the path).
func (s *LocationService) GetLocationTrail(ctx context.Context, tripID uuid.UUID, limit int) ([]*models.GPSLocation, error) {
	return s.gpsRepo.GetTrail(ctx, tripID, limit)
}

// cacheLocation stores the latest bus location in Redis with a TTL.
func (s *LocationService) cacheLocation(ctx context.Context, tripID uuid.UUID, loc *models.BusLocationUpdate) error {
	data, err := json.Marshal(loc)
	if err != nil {
		return err
	}
	key := fmt.Sprintf(redisLocationKey, tripID.String())
	return s.redis.Set(ctx, key, data, locationTTL).Err()
}