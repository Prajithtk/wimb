package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/yourusername/bus-tracking-platform/internal/models"
)

var (
	ErrRouteNotFound = errors.New("route not found")
	ErrStopNotFound  = errors.New("stop not found")
)

// ─── Request types ────────────────────────────────────────────────────────────

type CreateRouteRequest struct {
	Name        string `json:"name"        validate:"required"`
	ShortCode   string `json:"short_code"  validate:"required"`
	Description string `json:"description"`
	Color       string `json:"color"`
}

type UpdateRouteRequest struct {
	Name        string `json:"name"`
	ShortCode   string `json:"short_code"`
	Description string `json:"description"`
	Color       string `json:"color"`
}

type CreateStopRequest struct {
	Name        string  `json:"name"        validate:"required"`
	Description string  `json:"description"`
	Latitude    float64 `json:"latitude"    validate:"required"`
	Longitude   float64 `json:"longitude"   validate:"required"`
}

type AddRouteStopRequest struct {
	StopID            uuid.UUID `json:"stop_id"             validate:"required"`
	StopSequence      int       `json:"stop_sequence"       validate:"required"`
	DistanceFromStart float64   `json:"distance_from_start"`
}

// ─── Route methods ────────────────────────────────────────────────────────────

func (s *RouteService) CreateRoute(ctx context.Context, operatorID uuid.UUID, req *CreateRouteRequest) (*models.Route, error) {
	if req.Name == "" || req.ShortCode == "" {
		return nil, errors.New("name and short_code are required")
	}

	route := &models.Route{
		ID:          uuid.New(),
		OperatorID:  operatorID,
		Name:        req.Name,
		ShortCode:   req.ShortCode,
		Description: req.Description,
		Color:       req.Color,
		IsActive:    true,
	}

	if err := s.routeRepo.Create(ctx, route); err != nil {
		return nil, fmt.Errorf("creating route: %w", err)
	}
	return route, nil
}

func (s *RouteService) GetAllRoutes(ctx context.Context) ([]*models.Route, error) {
	return s.routeRepo.GetAll(ctx)
}

func (s *RouteService) GetRouteByID(ctx context.Context, id uuid.UUID) (*models.Route, error) {
	route, err := s.routeRepo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrRouteNotFound
	}
	return route, nil
}

func (s *RouteService) UpdateRoute(ctx context.Context, id, operatorID uuid.UUID, req *UpdateRouteRequest) (*models.Route, error) {
	route, err := s.routeRepo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrRouteNotFound
	}
	if route.OperatorID != operatorID {
		return nil, ErrRouteNotOwned
	}

	if req.Name != "" {
		route.Name = req.Name
	}
	if req.ShortCode != "" {
		route.ShortCode = req.ShortCode
	}
	if req.Description != "" {
		route.Description = req.Description
	}
	if req.Color != "" {
		route.Color = req.Color
	}

	if err := s.routeRepo.Update(ctx, route); err != nil {
		return nil, fmt.Errorf("updating route: %w", err)
	}
	return route, nil
}

func (s *RouteService) DeleteRoute(ctx context.Context, id, operatorID uuid.UUID) error {
	route, err := s.routeRepo.GetByID(ctx, id)
	if err != nil {
		return ErrRouteNotFound
	}
	if route.OperatorID != operatorID {
		return ErrRouteNotOwned
	}
	return s.routeRepo.Delete(ctx, id)
}

// AddStopToRoute links an existing stop to a route at a given sequence position.
func (s *RouteService) AddStopToRoute(ctx context.Context, routeID, operatorID uuid.UUID, req *AddRouteStopRequest) (*models.RouteStop, error) {
	if req.StopID == uuid.Nil {
		return nil, errors.New("stop_id is required")
	}
	if req.StopSequence <= 0 {
		return nil, errors.New("stop_sequence must be greater than 0")
	}

	// Verify route exists and belongs to this operator
	route, err := s.routeRepo.GetByID(ctx, routeID)
	if err != nil {
		return nil, ErrRouteNotFound
	}
	if route.OperatorID != operatorID {
		return nil, ErrRouteNotOwned
	}

	// Verify stop exists
	if _, err := s.stopRepo.GetByID(ctx, req.StopID); err != nil {
		return nil, ErrStopNotFound
	}

	routeStop := &models.RouteStop{
		ID:                uuid.New(),
		RouteID:           routeID,
		StopID:            req.StopID,
		StopSequence:      req.StopSequence,
		DistanceFromStart: req.DistanceFromStart,
	}

	if err := s.routeRepo.CreateRouteStop(ctx, routeStop); err != nil {
		return nil, fmt.Errorf("adding stop to route: %w", err)
	}
	return routeStop, nil
}

// GetRouteStops returns all stops for a route in sequence order.
func (s *RouteService) GetRouteStops(ctx context.Context, routeID uuid.UUID) ([]*models.RouteStop, error) {
	if _, err := s.routeRepo.GetByID(ctx, routeID); err != nil {
		return nil, ErrRouteNotFound
	}
	return s.routeRepo.GetRouteStops(ctx, routeID)
}

// ─── Stop methods ─────────────────────────────────────────────────────────────

func (s *RouteService) GetAllStops(ctx context.Context) ([]*models.Stop, error) {
	return s.stopRepo.GetAll(ctx)
}

func (s *RouteService) GetStopByID(ctx context.Context, id uuid.UUID) (*models.Stop, error) {
	stop, err := s.stopRepo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrStopNotFound
	}
	return stop, nil
}

func (s *RouteService) CreateStop(ctx context.Context, req *CreateStopRequest) (*models.Stop, error) {
	if req.Name == "" {
		return nil, errors.New("name is required")
	}
	if req.Latitude == 0 || req.Longitude == 0 {
		return nil, errors.New("latitude and longitude are required")
	}

	stop := &models.Stop{
		ID:          uuid.New(),
		Name:        req.Name,
		Description: req.Description,
		Latitude:    req.Latitude,
		Longitude:   req.Longitude,
	}

	if err := s.stopRepo.Create(ctx, stop); err != nil {
		return nil, fmt.Errorf("creating stop: %w", err)
	}
	return stop, nil
}