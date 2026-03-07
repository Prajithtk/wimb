package services

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/yourusername/bus-tracking-platform/internal/models"
	"github.com/yourusername/bus-tracking-platform/pkg/auth"
)

func (s *AuthService) Register(ctx context.Context, email, password, name, phone string, role models.UserRole, companyName string) (*models.User, error) {
	// Check if user exists
	existing, _ := s.userRepo.GetByEmail(ctx, email)
	if existing != nil {
		return nil, errors.New("email already registered")
	}

	// Hash password
	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}

	var operatorID *uuid.UUID

	// If registering as operator, create their company
	if role == models.RoleOperator {
		// Use provided company name or default
		if companyName == "" {
			companyName = name + "'s Company"
		}

		operator := &models.Operator{
			ID:          uuid.New(),
			Name:        companyName,
			ContactInfo: email,
			IsActive:    true,
		}

		if err := s.operatorRepo.Create(ctx, operator); err != nil {
			return nil, err
		}

		operatorID = &operator.ID
	}

	// Create user
	user := &models.User{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: passwordHash,
		Name:         name,
		Phone:        phone,
		Role:         role,
		OperatorID:   operatorID,
		IsActive:     true,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*models.User, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if !user.IsActive {
		return nil, errors.New("account is inactive")
	}

	if err := auth.VerifyPassword(user.PasswordHash, password); err != nil {
		return nil, errors.New("invalid credentials")
	}

	return user, nil
}

func (s *AuthService) GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return s.userRepo.GetByID(ctx, id)
}