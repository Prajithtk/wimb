package services

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/yourusername/bus-tracking-platform/internal/models"
)

type CreateRouteRequest struct {
	Name        string      `json:"name"`
	ShortCode   string      `json:"short_code"`
	Description string      `json:"description"`
	Color       string      `json:"color"`
	Stops       []StopInput `json:"stops"`
}

type StopInput struct {
	Name      string  `json:"name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func (s *RouteService) CreateRoute(ctx context.Context, operatorID uuid.UUID, req *CreateRouteRequest) (*models.Route, error) {
	// Validate
	if req.Name == "" || req.ShortCode == "" {
		return nil, errors.New("name and short_code are required")
	}

	if len(req.Stops) < 2 {
		return nil, errors.New("route must have at least 2 stops")
	}

	// Create route
	route := &models.Route{
		ID:          uuid.New(),
		OperatorID:  operatorID,
		Name:        req.Name,
		ShortCode:   req.ShortCode,
		Description: req.Description,
		Color:       req.Color,
		IsActive:    true,
	}

	if route.Color == "" {
		route.Color = "#0066FF" // Default blue
	}

	if err := s.routeRepo.Create(ctx, route); err != nil {
		return nil, err
	}

	// Create stops and link to route
	for i, stopInput := range req.Stops {
		stop := &models.Stop{
			ID:        uuid.New(),
			Name:      stopInput.Name,
			Latitude:  stopInput.Latitude,
			Longitude: stopInput.Longitude,
		}

		if err := s.stopRepo.Create(ctx, stop); err != nil {
			return nil, err
		}

		// Link stop to route
		routeStop := &models.RouteStop{
			ID:           uuid.New(),
			RouteID:      route.ID,
			StopID:       stop.ID,
			StopSequence: i + 1,
		}

		// Insert route_stop (we'll add this method)
		if err := s.createRouteStop(ctx, routeStop); err != nil {
			return nil, err
		}
	}

	return route, nil
}

func (s *RouteService) createRouteStop(ctx context.Context, routeStop *models.RouteStop) error {
	return s.routeRepo.CreateRouteStop(ctx, routeStop)
}

func (s *RouteService) GetAllRoutes(ctx context.Context) ([]*models.Route, error) {
	return s.routeRepo.GetAll(ctx)
}

func (s *RouteService) GetRouteByID(ctx context.Context, id uuid.UUID) (*models.Route, error) {
	return s.routeRepo.GetByID(ctx, id)
}
