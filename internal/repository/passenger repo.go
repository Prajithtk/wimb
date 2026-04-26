package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/bus-tracking-platform/internal/models"
)

// ─── Interface ────────────────────────────────────────────────────────────────

type PassengerRepository interface {
	// Favorites
	AddFavorite(ctx context.Context, passengerID, routeID uuid.UUID) error
	RemoveFavorite(ctx context.Context, passengerID, routeID uuid.UUID) error
	GetFavorites(ctx context.Context, passengerID uuid.UUID) ([]*models.PassengerFavorite, error)
	IsFavorite(ctx context.Context, passengerID, routeID uuid.UUID) (bool, error)

	// Nearby stops (requires PostGIS)
	GetNearbyStops(ctx context.Context, lat, lng float64, radiusMeters float64) ([]*models.NearbyStop, error)
}

// ─── Implementation ───────────────────────────────────────────────────────────

type passengerRepository struct{ db *pgxpool.Pool }

func NewPassengerRepository(db *pgxpool.Pool) PassengerRepository {
	return &passengerRepository{db: db}
}

// AddFavorite saves a route to a passenger's favorites.
// Returns ErrConflict if already saved.
func (r *passengerRepository) AddFavorite(ctx context.Context, passengerID, routeID uuid.UUID) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO passenger_favorites (passenger_id, route_id)
		 VALUES ($1, $2)
		 ON CONFLICT ON CONSTRAINT passenger_favorites_unique DO NOTHING`,
		passengerID, routeID)
	if err != nil {
		return fmt.Errorf("add favorite: %w", err)
	}
	return nil
}

// RemoveFavorite removes a route from a passenger's favorites.
func (r *passengerRepository) RemoveFavorite(ctx context.Context, passengerID, routeID uuid.UUID) error {
	result, err := r.db.Exec(ctx,
		`DELETE FROM passenger_favorites WHERE passenger_id = $1 AND route_id = $2`,
		passengerID, routeID)
	if err != nil {
		return fmt.Errorf("remove favorite: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// GetFavorites returns all favorite routes for a passenger, with route details joined.
func (r *passengerRepository) GetFavorites(ctx context.Context, passengerID uuid.UUID) ([]*models.PassengerFavorite, error) {
	rows, err := r.db.Query(ctx,
		`SELECT pf.id, pf.passenger_id, pf.route_id, pf.created_at,
		        r.id, r.name, r.description, r.operator_id, r.is_active
		 FROM passenger_favorites pf
		 JOIN routes r ON r.id = pf.route_id
		 WHERE pf.passenger_id = $1
		 ORDER BY pf.created_at DESC`,
		passengerID)
	if err != nil {
		return nil, fmt.Errorf("get favorites: %w", err)
	}
	defer rows.Close()

	var favorites []*models.PassengerFavorite
	for rows.Next() {
		fav := &models.PassengerFavorite{Route: &models.Route{}}
		if err := rows.Scan(
			&fav.ID, &fav.PassengerID, &fav.RouteID, &fav.CreatedAt,
			&fav.Route.ID, &fav.Route.Name, &fav.Route.Description,
			&fav.Route.OperatorID, &fav.Route.IsActive,
		); err != nil {
			return nil, fmt.Errorf("scan favorite: %w", err)
		}
		favorites = append(favorites, fav)
	}
	return favorites, rows.Err()
}

// IsFavorite checks whether a route is already in a passenger's favorites.
func (r *passengerRepository) IsFavorite(ctx context.Context, passengerID, routeID uuid.UUID) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx,
		`SELECT EXISTS(
		     SELECT 1 FROM passenger_favorites
		     WHERE passenger_id = $1 AND route_id = $2
		 )`, passengerID, routeID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check favorite: %w", err)
	}
	return exists, nil
}

// GetNearbyStops returns stops within radiusMeters of (lat, lng), ordered by distance.
// Uses PostGIS ST_DWithin + ST_Distance for accuracy.
func (r *passengerRepository) GetNearbyStops(ctx context.Context, lat, lng, radiusMeters float64) ([]*models.NearbyStop, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, name, description, latitude, longitude,
        ST_Distance(
            location::geography,
            ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography
        ) AS distance_meters
 FROM stops
 WHERE ST_DWithin(
           location::geography,
           ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography,
           $3
       )
 ORDER BY distance_meters ASC
 LIMIT 50`,
		lng, lat, radiusMeters) // ST_MakePoint takes (lng, lat)
	if err != nil {
		return nil, fmt.Errorf("get nearby stops: %w", err)
	}
	defer rows.Close()

	var stops []*models.NearbyStop
	for rows.Next() {
		s := &models.NearbyStop{}
		if err := rows.Scan(
			&s.ID, &s.Name, &s.Description, &s.Latitude, &s.Longitude,
			&s.DistanceMeters,
		); err != nil {
			return nil, fmt.Errorf("scan nearby stop: %w", err)
		}
		stops = append(stops, s)
	}
	return stops, rows.Err()
}