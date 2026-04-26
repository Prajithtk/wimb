package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/yourusername/bus-tracking-platform/internal/models"
	"github.com/yourusername/bus-tracking-platform/internal/repository"
)

// ─── Errors ───────────────────────────────────────────────────────────────────

var (
	ErrNotPassenger  = errors.New("user is not a passenger")
	ErrAlreadySaved  = errors.New("route already in favorites")
	ErrFavoriteLimit = errors.New("favorites limit reached (max 50)")
)

// ─── Service ──────────────────────────────────────────────────────────────────

type PassengerService struct {
	userRepo      repository.UserRepository
	passengerRepo repository.PassengerRepository
	routeRepo     repository.RouteRepository
}

func NewPassengerService(
	userRepo repository.UserRepository,
	passengerRepo repository.PassengerRepository,
	routeRepo repository.RouteRepository,
) *PassengerService {
	return &PassengerService{
		userRepo:      userRepo,
		passengerRepo: passengerRepo,
		routeRepo:     routeRepo,
	}
}

// ─── Profile ──────────────────────────────────────────────────────────────────

// GetProfile returns the passenger's profile.
func (s *PassengerService) GetProfile(ctx context.Context, userID uuid.UUID) (*models.PassengerProfile, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("getting profile: %w", err)
	}
	if user.Role != models.RolePassenger {
		return nil, ErrNotPassenger
	}
	return user.ToPassengerProfile(), nil
}

// UpdateProfile updates a passenger's name and/or phone number.
func (s *PassengerService) UpdateProfile(ctx context.Context, userID uuid.UUID, name, phone string) (*models.PassengerProfile, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("getting user: %w", err)
	}
	if user.Role != models.RolePassenger {
		return nil, ErrNotPassenger
	}

	if name != "" {
		user.Name = name
	}
	if phone != "" {
		user.Phone = phone
	}

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("updating profile: %w", err)
	}
	return user.ToPassengerProfile(), nil
}

// ─── Favorites ────────────────────────────────────────────────────────────────

// AddFavoriteRoute adds a route to the passenger's favorites.
func (s *PassengerService) AddFavoriteRoute(ctx context.Context, passengerID, routeID uuid.UUID) error {
	// Verify route exists
	if _, err := s.routeRepo.GetByID(ctx, routeID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return repository.ErrNotFound
		}
		return fmt.Errorf("verifying route: %w", err)
	}

	// Check existing favorites count (soft limit)
	existing, err := s.passengerRepo.GetFavorites(ctx, passengerID)
	if err != nil {
		return fmt.Errorf("checking favorites: %w", err)
	}
	if len(existing) >= 50 {
		return ErrFavoriteLimit
	}

	if err := s.passengerRepo.AddFavorite(ctx, passengerID, routeID); err != nil {
		return fmt.Errorf("saving favorite: %w", err)
	}
	return nil
}

// RemoveFavoriteRoute removes a route from the passenger's favorites.
func (s *PassengerService) RemoveFavoriteRoute(ctx context.Context, passengerID, routeID uuid.UUID) error {
	if err := s.passengerRepo.RemoveFavorite(ctx, passengerID, routeID); err != nil {
		return fmt.Errorf("removing favorite: %w", err)
	}
	return nil
}

// GetFavoriteRoutes lists all of a passenger's favorite routes.
func (s *PassengerService) GetFavoriteRoutes(ctx context.Context, passengerID uuid.UUID) ([]*models.PassengerFavorite, error) {
	favorites, err := s.passengerRepo.GetFavorites(ctx, passengerID)
	if err != nil {
		return nil, fmt.Errorf("getting favorites: %w", err)
	}
	return favorites, nil
}

// ─── Discovery ────────────────────────────────────────────────────────────────

// GetNearbyStops finds stops within radiusMeters of the given coordinates.
// Maximum radius is capped at 5000m (5km) to prevent abuse.
func (s *PassengerService) GetNearbyStops(ctx context.Context, lat, lng, radiusMeters float64) ([]*models.NearbyStop, error) {
	const maxRadius = 5000.0
	if radiusMeters <= 0 {
		radiusMeters = 500 // default 500m
	}
	if radiusMeters > maxRadius {
		radiusMeters = maxRadius
	}

	stops, err := s.passengerRepo.GetNearbyStops(ctx, lat, lng, radiusMeters)
	if err != nil {
		return nil, fmt.Errorf("finding nearby stops: %w", err)
	}
	return stops, nil
}