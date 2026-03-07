package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/yourusername/bus-tracking-platform/internal/models"
)

var ErrBusNotFound = errors.New("bus not found")

type CreateBusRequest struct {
	RegistrationNo string `json:"registration_no" validate:"required"`
	Model          string `json:"model"`
	Capacity       int    `json:"capacity"`
}

type UpdateBusRequest struct {
	RegistrationNo string `json:"registration_no"`
	Model          string `json:"model"`
	Capacity       int    `json:"capacity"`
}

func (s *BusService) CreateBus(ctx context.Context, operatorID uuid.UUID, req *CreateBusRequest) (*models.Bus, error) {
	if req.RegistrationNo == "" {
		return nil, errors.New("registration_no is required")
	}
	if req.Capacity <= 0 {
		req.Capacity = 40 // sensible default
	}

	bus := &models.Bus{
		ID:             uuid.New(),
		OperatorID:     operatorID,
		RegistrationNo: req.RegistrationNo,
		Model:          req.Model,
		Capacity:       req.Capacity,
		IsActive:       true,
	}

	if err := s.busRepo.Create(ctx, bus); err != nil {
		return nil, fmt.Errorf("creating bus: %w", err)
	}
	return bus, nil
}

func (s *BusService) GetBusByID(ctx context.Context, id uuid.UUID) (*models.Bus, error) {
	bus, err := s.busRepo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrBusNotFound
	}
	return bus, nil
}

func (s *BusService) GetBusesByOperator(ctx context.Context, operatorID uuid.UUID) ([]*models.Bus, error) {
	return s.busRepo.GetByOperatorID(ctx, operatorID)
}

func (s *BusService) UpdateBus(ctx context.Context, id, operatorID uuid.UUID, req *UpdateBusRequest) (*models.Bus, error) {
	bus, err := s.busRepo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrBusNotFound
	}
	if bus.OperatorID != operatorID {
		return nil, ErrBusNotOwned
	}

	if req.RegistrationNo != "" {
		bus.RegistrationNo = req.RegistrationNo
	}
	if req.Model != "" {
		bus.Model = req.Model
	}
	if req.Capacity > 0 {
		bus.Capacity = req.Capacity
	}

	if err := s.busRepo.Update(ctx, bus); err != nil {
		return nil, fmt.Errorf("updating bus: %w", err)
	}
	return bus, nil
}

func (s *BusService) DeleteBus(ctx context.Context, id, operatorID uuid.UUID) error {
	bus, err := s.busRepo.GetByID(ctx, id)
	if err != nil {
		return ErrBusNotFound
	}
	if bus.OperatorID != operatorID {
		return ErrBusNotOwned
	}
	return s.busRepo.Delete(ctx, id)
}
