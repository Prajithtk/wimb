package services

import (
	"github.com/redis/go-redis/v9"
	"github.com/yourusername/bus-tracking-platform/internal/config"
	"github.com/yourusername/bus-tracking-platform/internal/repository"
	"github.com/yourusername/bus-tracking-platform/internal/websocket"
)

type Services struct {
	Auth     *AuthService
	Route    *RouteService
	Trip     *TripService
	Location *LocationService
}

func NewServices(repos *repository.Repositories, redis *redis.Client, hub *websocket.Hub, cfg *config.Config) *Services {
	return &Services{
		Auth:     NewAuthService(repos.User, repos.Operator),  // Add repos.Operator
		Route:    NewRouteService(repos.Route, repos.Stop),
		Trip:     NewTripService(repos.Trip),
		Location: NewLocationService(repos.GPS, redis, hub, cfg),
	}
}

type AuthService struct {
	userRepo     repository.UserRepository
	operatorRepo repository.OperatorRepository  // Add this
}

func NewAuthService(userRepo repository.UserRepository, operatorRepo repository.OperatorRepository) *AuthService {
	return &AuthService{
		userRepo:     userRepo,
		operatorRepo: operatorRepo,  // Add this
	}
}

type RouteService struct {
	routeRepo repository.RouteRepository
	stopRepo  repository.StopRepository
}

func NewRouteService(routeRepo repository.RouteRepository, stopRepo repository.StopRepository) *RouteService {
	return &RouteService{
		routeRepo: routeRepo,
		stopRepo:  stopRepo,
	}
}

type TripService struct {
	tripRepo repository.TripRepository
}

func NewTripService(tripRepo repository.TripRepository) *TripService {
	return &TripService{tripRepo: tripRepo}
}

type LocationService struct {
	gpsRepo repository.GPSRepository
	redis   *redis.Client
	hub     *websocket.Hub
	cfg     *config.Config
}

func NewLocationService(gpsRepo repository.GPSRepository, redis *redis.Client, hub *websocket.Hub, cfg *config.Config) *LocationService {
	return &LocationService{
		gpsRepo: gpsRepo,
		redis:   redis,
		hub:     hub,
		cfg:     cfg,
	}
}
