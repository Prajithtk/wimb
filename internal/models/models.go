package models

import (
	"time"
	"github.com/google/uuid"
)

type UserRole string

const (
	RoleDriver    UserRole = "driver"
	RolePassenger UserRole = "passenger"
	RoleOperator  UserRole = "operator"
	RoleAdmin     UserRole = "admin"
)

type User struct {
	ID           uuid.UUID   `json:"id" db:"id"`
	Email        string      `json:"email" db:"email"`
	PasswordHash string      `json:"-" db:"password_hash"`
	Name         string      `json:"name" db:"name"`
	Phone        string      `json:"phone" db:"phone"`
	Role         UserRole    `json:"role" db:"role"`
	OperatorID   *uuid.UUID  `json:"operator_id,omitempty" db:"operator_id"`  // Add this line
	IsActive     bool        `json:"is_active" db:"is_active"`
	CreatedAt    time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at" db:"updated_at"`
}

type Operator struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	ContactInfo string    `json:"contact_info" db:"contact_info"`
	IsActive    bool      `json:"is_active" db:"is_active"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type Route struct {
	ID           uuid.UUID `json:"id" db:"id"`
	OperatorID   uuid.UUID `json:"operator_id" db:"operator_id"`
	Name         string    `json:"name" db:"name"`
	ShortCode    string    `json:"short_code" db:"short_code"`
	Description  string    `json:"description" db:"description"`
	LineGeometry string    `json:"line_geometry" db:"line_geometry"`
	IsActive     bool      `json:"is_active" db:"is_active"`
	Color        string    `json:"color" db:"color"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type Stop struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	Location    string    `json:"-" db:"location"`
	Latitude    float64   `json:"latitude" db:"latitude"`
	Longitude   float64   `json:"longitude" db:"longitude"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type RouteStop struct {
	ID                uuid.UUID `json:"id" db:"id"`
	RouteID           uuid.UUID `json:"route_id" db:"route_id"`
	StopID            uuid.UUID `json:"stop_id" db:"stop_id"`
	StopSequence      int       `json:"stop_sequence" db:"stop_sequence"`
	DistanceFromStart float64   `json:"distance_from_start" db:"distance_from_start"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
}

type Bus struct {
	ID             uuid.UUID  `json:"id" db:"id"`
	OperatorID     uuid.UUID  `json:"operator_id" db:"operator_id"`
	RegistrationNo string     `json:"registration_no" db:"registration_no"`
	Model          string     `json:"model" db:"model"`
	Capacity       int        `json:"capacity" db:"capacity"`
	IsActive       bool       `json:"is_active" db:"is_active"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at" db:"updated_at"`
}

type TripStatus string

const (
	TripScheduled  TripStatus = "scheduled"
	TripInProgress TripStatus = "in_progress"
	TripCompleted  TripStatus = "completed"
	TripCancelled  TripStatus = "cancelled"
)

type Trip struct {
	ID             uuid.UUID  `json:"id" db:"id"`
	RouteID        uuid.UUID  `json:"route_id" db:"route_id"`
	BusID          uuid.UUID  `json:"bus_id" db:"bus_id"`
	DriverID       uuid.UUID  `json:"driver_id" db:"driver_id"`
	ScheduledStart time.Time  `json:"scheduled_start" db:"scheduled_start"`
	ActualStart    *time.Time `json:"actual_start" db:"actual_start"`
	ScheduledEnd   time.Time  `json:"scheduled_end" db:"scheduled_end"`
	ActualEnd      *time.Time `json:"actual_end" db:"actual_end"`
	Status         TripStatus `json:"status" db:"status"`
	CurrentStopID  *uuid.UUID `json:"current_stop_id" db:"current_stop_id"`
	CurrentLat     *float64   `json:"current_lat" db:"current_lat"`
	CurrentLng     *float64   `json:"current_lng" db:"current_lng"`
	LastUpdated    time.Time  `json:"last_updated" db:"last_updated"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at" db:"updated_at"`
}

type GPSLocation struct {
	ID        uuid.UUID  `json:"id" db:"id"`
	TripID    uuid.UUID  `json:"trip_id" db:"trip_id"`
	BusID     uuid.UUID  `json:"bus_id" db:"bus_id"`
	Location  string     `json:"-" db:"location"`
	Latitude  float64    `json:"latitude" db:"latitude"`
	Longitude float64    `json:"longitude" db:"longitude"`
	Accuracy  float64    `json:"accuracy" db:"accuracy"`
	Speed     float64    `json:"speed" db:"speed"`
	Heading   float64    `json:"heading" db:"heading"`
	Timestamp time.Time  `json:"timestamp" db:"timestamp"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
}

type StopStatus string

const (
	StopPending     StopStatus = "pending"
	StopApproaching StopStatus = "approaching"
	StopArrived     StopStatus = "arrived"
	StopDeparted    StopStatus = "departed"
	StopSkipped     StopStatus = "skipped"
)

type TripStopStatus struct {
	ID               uuid.UUID  `json:"id" db:"id"`
	TripID           uuid.UUID  `json:"trip_id" db:"trip_id"`
	StopID           uuid.UUID  `json:"stop_id" db:"stop_id"`
	StopSequence     int        `json:"stop_sequence" db:"stop_sequence"`
	ScheduledArrival time.Time  `json:"scheduled_arrival" db:"scheduled_arrival"`
	EstimatedArrival *time.Time `json:"estimated_arrival" db:"estimated_arrival"`
	ActualArrival    *time.Time `json:"actual_arrival" db:"actual_arrival"`
	ActualDeparture  *time.Time `json:"actual_departure" db:"actual_departure"`
	Status           StopStatus `json:"status" db:"status"`
	CreatedAt        time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at" db:"updated_at"`
}

type WSMessageType string

const (
	WSTypeGPSUpdate  WSMessageType = "gps_update"
	WSTypeTripUpdate WSMessageType = "trip_update"
	WSTypeETAUpdate  WSMessageType = "eta_update"
	WSTypeStopUpdate WSMessageType = "stop_update"
	WSTypeError      WSMessageType = "error"
	WSTypePing       WSMessageType = "ping"
	WSTypePong       WSMessageType = "pong"
)

type WSMessage struct {
	Type      WSMessageType `json:"type"`
	Data      interface{}   `json:"data"`
	Timestamp time.Time     `json:"timestamp"`
}

type GPSUpdate struct {
	TripID    uuid.UUID `json:"trip_id" validate:"required"`
	Latitude  float64   `json:"latitude" validate:"required,latitude"`
	Longitude float64   `json:"longitude" validate:"required,longitude"`
	Accuracy  float64   `json:"accuracy"`
	Speed     float64   `json:"speed"`
	Heading   float64   `json:"heading"`
	Timestamp time.Time `json:"timestamp"`
}

type BusLocationUpdate struct {
	TripID        uuid.UUID  `json:"trip_id"`
	BusID         uuid.UUID  `json:"bus_id"`
	RouteID       uuid.UUID  `json:"route_id"`
	Latitude      float64    `json:"latitude"`
	Longitude     float64    `json:"longitude"`
	Speed         float64    `json:"speed"`
	Heading       float64    `json:"heading"`
	CurrentStopID *uuid.UUID `json:"current_stop_id"`
	NextStopID    *uuid.UUID `json:"next_stop_id"`
	NextStopETA   *int       `json:"next_stop_eta"`
	Timestamp     time.Time  `json:"timestamp"`
}
