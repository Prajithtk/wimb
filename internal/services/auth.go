package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/yourusername/bus-tracking-platform/internal/models"
	"github.com/yourusername/bus-tracking-platform/internal/repository"
	"github.com/yourusername/bus-tracking-platform/pkg/auth"
)

var (
	ErrEmailTaken      = errors.New("email already registered")
	ErrInvalidCreds    = errors.New("invalid email or password")
	ErrInvalidToken    = errors.New("invalid or expired token")
	ErrAccountInactive = errors.New("account is inactive")
)

// ─── Register ─────────────────────────────────────────────────────────────────

func (s *AuthService) Register(
	ctx context.Context,
	email, pwd, name, phone string,
	role models.UserRole,
	companyName string,
) (*models.User, error) {
	// Check if email already taken
	existing, err := s.userRepo.GetByEmail(ctx, email)
	if err == nil && existing != nil {
		return nil, ErrEmailTaken
	}
	// Any error other than "not found" is a real DB error
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("checking email: %w", err)
	}

	hash, err := auth.HashPassword(pwd)
	if err != nil {
		return nil, fmt.Errorf("hashing password: %w", err)
	}

	user := &models.User{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: hash,
		Name:         name,
		Phone:        phone,
		Role:         role,
		IsActive:     true,
	}

	// Operators get their own operator record
	if role == models.RoleOperator {
		operator := &models.Operator{
			ID:          uuid.New(),
			Name:        companyName,
			ContactInfo: email,
			IsActive:    true,
		}
		if err := s.operatorRepo.Create(ctx, operator); err != nil {
			return nil, fmt.Errorf("creating operator: %w", err)
		}
		user.OperatorID = &operator.ID
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("creating user: %w", err)
	}
	return user, nil
}

// ─── Login ────────────────────────────────────────────────────────────────────

func (s *AuthService) Login(ctx context.Context, email, pwd string) (*models.User, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		// Return generic error — don't reveal whether email exists
		return nil, ErrInvalidCreds
	}

	if !user.IsActive {
		return nil, ErrAccountInactive
	}

	if err := auth.VerifyPassword(user.PasswordHash, pwd); err != nil {
		return nil, ErrInvalidCreds
	}

	return user, nil
}

// ─── GetUserByID ──────────────────────────────────────────────────────────────

func (s *AuthService) GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("getting user: %w", err)
	}
	return user, nil
}

// ─── RefreshToken ─────────────────────────────────────────────────────────────

// RefreshToken validates a refresh token and issues a new token pair.
// The old refresh token is implicitly invalidated by issuing a new one
// (stateless rotation — for stateful blacklisting add a token store).
func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string, jwtManager *auth.JWTManager) (*auth.TokenPair, error) {
	// Validate the refresh token
	claims, err := jwtManager.ValidateToken(refreshToken)
	if err != nil {
		return nil, ErrInvalidToken
	}

	// Verify user still exists and is active
	user, err := s.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, ErrInvalidToken
	}

	if !user.IsActive {
		return nil, ErrAccountInactive
	}

	// Issue fresh token pair
	tokens, err := jwtManager.GenerateTokenPair(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, fmt.Errorf("generating tokens: %w", err)
	}

	return tokens, nil
}