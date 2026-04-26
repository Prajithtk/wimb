package models

import (
	"time"

	"github.com/google/uuid"
)

// PassengerFavorite represents a route that a passenger has saved.
type PassengerFavorite struct {
	ID          uuid.UUID `json:"id"`
	PassengerID uuid.UUID `json:"passenger_id"`
	RouteID     uuid.UUID `json:"route_id"`
	CreatedAt   time.Time `json:"created_at"`

	// Populated on JOIN queries
	Route *Route `json:"route,omitempty"`
}

// PassengerStopAlert represents a stop + route combination a passenger
// wants a notification for when the bus is approaching.
type PassengerStopAlert struct {
	ID          uuid.UUID `json:"id"`
	PassengerID uuid.UUID `json:"passenger_id"`
	StopID      uuid.UUID `json:"stop_id"`
	RouteID     uuid.UUID `json:"route_id"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`

	// Populated on JOIN queries
	Stop  *Stop  `json:"stop,omitempty"`
	Route *Route `json:"route,omitempty"`
}

// PassengerProfile is the public-facing view of a passenger user.
// Omits sensitive fields like password_hash.
type PassengerProfile struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ToPassengerProfile converts a User to a PassengerProfile (safe to return to client).
func (u *User) ToPassengerProfile() *PassengerProfile {
	return &PassengerProfile{
		ID:        u.ID,
		Email:     u.Email,
		Name:      u.Name,
		Phone:     u.Phone,
		IsActive:  u.IsActive,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

// NearbyStop is a stop with its distance from a given point, returned by
// the nearby-stops endpoint.
type NearbyStop struct {
	Stop
	DistanceMeters float64 `json:"distance_meters"`
}