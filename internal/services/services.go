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
	Bus      *BusService
	Trip     *TripService
	Location *LocationService
}

func NewServices(
	repos *repository.Repositories,
	redisClient *redis.Client,
	hub *websocket.Hub,
	cfg *config.Config,
) *Services {
	return &Services{
		Auth:     NewAuthService(repos.User, repos.Operator),
		Route:    NewRouteService(repos.Route, repos.Stop),
		Bus:      NewBusService(repos.Bus),
		Trip:     NewTripService(repos.Trip, repos.Bus, repos.Route),
		Location: NewLocationService(repos.GPS, repos.Trip, redisClient, hub, cfg),
	}
}

type AuthService struct {
	userRepo     repository.UserRepository
	operatorRepo repository.OperatorRepository
}

func NewAuthService(
	userRepo repository.UserRepository,
	operatorRepo repository.OperatorRepository,
) *AuthService {
	return &AuthService{
		userRepo:     userRepo,
		operatorRepo: operatorRepo,
	}
}

type RouteService struct {
	routeRepo repository.RouteRepository
	stopRepo  repository.StopRepository
}

func NewRouteService(
	routeRepo repository.RouteRepository,
	stopRepo repository.StopRepository,
) *RouteService {
	return &RouteService{
		routeRepo: routeRepo,
		stopRepo:  stopRepo,
	}
}

type BusService struct {
	busRepo repository.BusRepository
}

func NewBusService(busRepo repository.BusRepository) *BusService {
	return &BusService{busRepo: busRepo}
}

type TripService struct {
	tripRepo  repository.TripRepository
	busRepo   repository.BusRepository
	routeRepo repository.RouteRepository
}

func NewTripService(
	tripRepo repository.TripRepository,
	busRepo repository.BusRepository,
	routeRepo repository.RouteRepository,
) *TripService {
	return &TripService{
		tripRepo:  tripRepo,
		busRepo:   busRepo,
		routeRepo: routeRepo,
	}
}

type LocationService struct {
	gpsRepo  repository.GPSRepository
	tripRepo repository.TripRepository
	redis    *redis.Client
	hub      *websocket.Hub
	cfg      *config.Config
}

func NewLocationService(
	gpsRepo repository.GPSRepository,
	tripRepo repository.TripRepository,
	redisClient *redis.Client,
	hub *websocket.Hub,
	cfg *config.Config,
) *LocationService {
	return &LocationService{
		gpsRepo:  gpsRepo,
		tripRepo: tripRepo,
		redis:    redisClient,
		hub:      hub,
		cfg:      cfg,
	}
}