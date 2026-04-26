package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	fiberWebsocket "github.com/gofiber/websocket/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/yourusername/bus-tracking-platform/internal/config"
	"github.com/yourusername/bus-tracking-platform/internal/handlers"
	"github.com/yourusername/bus-tracking-platform/internal/middleware"
	"github.com/yourusername/bus-tracking-platform/internal/repository"
	"github.com/yourusername/bus-tracking-platform/internal/services"
	"github.com/yourusername/bus-tracking-platform/internal/websocket"
	"github.com/yourusername/bus-tracking-platform/pkg/auth"
)

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	log.Info().Str("environment", cfg.Server.Environment).Msg("Starting Bus Tracker API")

	dbPool, err := initDatabase(cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer dbPool.Close()

	redisClient := initRedis(cfg)
	defer redisClient.Close()

	jwtManager := auth.NewJWTManager(
		cfg.JWT.Secret,
		cfg.JWT.AccessExpiry,
		cfg.JWT.RefreshExpiry,
	)

	repos := repository.NewRepositories(dbPool)

	wsHub := websocket.NewHub()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go wsHub.Run(ctx)

	svc := services.NewServices(repos, redisClient, wsHub, cfg)

	app := fiber.New(fiber.Config{
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		ErrorHandler: customErrorHandler,
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, DELETE, OPTIONS",
	}))

	h := handlers.NewHandlers(svc, jwtManager, wsHub, repos)

	setupRoutes(app, h, jwtManager)

	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan

		log.Info().Msg("Shutting down server...")
		cancel()

		if err := app.ShutdownWithTimeout(cfg.Server.ShutdownTimeout); err != nil {
			log.Fatal().Err(err).Msg("Server forced to shutdown")
		}
	}()

	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Info().Str("address", addr).Msg("Server starting")
	if err := app.Listen(addr); err != nil {
		log.Fatal().Err(err).Msg("Server failed to start")
	}
}

func initDatabase(cfg *config.Config) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	poolConfig, err := pgxpool.ParseConfig(cfg.GetDatabaseDSN())
	if err != nil {
		return nil, fmt.Errorf("unable to parse database config: %w", err)
	}

	poolConfig.MaxConns = int32(cfg.Database.MaxOpenConns)
	poolConfig.MinConns = int32(cfg.Database.MaxIdleConns)
	poolConfig.MaxConnLifetime = cfg.Database.ConnMaxLifetime

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	log.Info().Msg("Successfully connected to database")
	return pool, nil
}

func initRedis(cfg *config.Config) *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to Redis")
	}

	log.Info().Msg("Successfully connected to Redis")
	return client
}

func setupRoutes(app *fiber.App, h *handlers.Handlers, jwtManager *auth.JWTManager) {
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"time":   time.Now(),
		})
	})

	api := app.Group("/api/v1")

	// ── Auth (public) ──────────────────────────────────────────────────────────
	authGroup := api.Group("/auth")
	authGroup.Post("/register", h.Register)
	authGroup.Post("/login", h.Login)
	authGroup.Post("/refresh", h.RefreshToken)

	authMiddleware := middleware.NewAuthMiddleware(jwtManager)

	// ── Routes ─────────────────────────────────────────────────────────────────
	routes := api.Group("/routes", authMiddleware.Protected())
	routes.Get("/", h.GetRoutes)
	routes.Get("/:id", h.GetRoute)
	routes.Get("/:id/stops", h.GetRouteStops)
	routes.Post("/:id/stops", authMiddleware.RequireRole("operator", "admin"), h.AddRouteStop)
	routes.Post("/", authMiddleware.RequireRole("operator", "admin"), h.CreateRoute)
	routes.Put("/:id", authMiddleware.RequireRole("operator", "admin"), h.UpdateRoute)
	routes.Delete("/:id", authMiddleware.RequireRole("operator", "admin"), h.DeleteRoute)

	// ── Stops ──────────────────────────────────────────────────────────────────
	stops := api.Group("/stops", authMiddleware.Protected())
	stops.Get("/", h.GetStops)
	stops.Get("/:id", h.GetStop)
	stops.Post("/", authMiddleware.RequireRole("operator", "admin"), h.CreateStop)

	// ── Buses ──────────────────────────────────────────────────────────────────
	buses := api.Group("/buses", authMiddleware.Protected())
	buses.Get("/", authMiddleware.RequireRole("operator", "admin"), h.GetBuses)
	buses.Get("/:id", authMiddleware.RequireRole("operator", "admin"), h.GetBus)
	buses.Post("/", authMiddleware.RequireRole("operator", "admin"), h.CreateBus)
	buses.Put("/:id", authMiddleware.RequireRole("operator", "admin"), h.UpdateBus)
	buses.Delete("/:id", authMiddleware.RequireRole("operator", "admin"), h.DeleteBus)

	// ── Trips ──────────────────────────────────────────────────────────────────
	trips := api.Group("/trips", authMiddleware.Protected())
	trips.Get("/", authMiddleware.RequireRole("operator", "admin"), h.GetTrips)
	trips.Get("/active", h.GetActiveTrips)                               // all roles🚀
	trips.Get("/my", authMiddleware.RequireRole("driver"), h.GetMyTrips) // driver: my assigned trips
	trips.Get("/:id", h.GetTrip)                                         // all roles🚀
	trips.Get("/:id/location", h.GetLatestLocation)
	trips.Get("/:id/trail", h.GetLocationTrail)
	trips.Get("/:id/stops", h.GetStopStatuses)
	trips.Post("/", authMiddleware.RequireRole("operator", "admin"), h.CreateTrip)      // operator schedules trip🚀
	trips.Put("/:id/start", authMiddleware.RequireRole("driver"), h.StartTrip)          // driver starts trip
	trips.Put("/:id/end", authMiddleware.RequireRole("driver"), h.EndTrip)              // driver ends trip
	trips.Delete("/:id", authMiddleware.RequireRole("operator", "admin"), h.CancelTrip) // operator cancels trip

	// ── Passenger routes (JWT required, passenger role) ───────────────────────────
	passengers := api.Group("/passengers", authMiddleware.Protected())
	passengers.Get("/me", h.GetPassengerProfile)
	passengers.Put("/me", h.UpdatePassengerProfile)
	passengers.Get("/favorites", h.GetFavoriteRoutes)
	passengers.Post("/favorites", h.AddFavoriteRoute)
	passengers.Delete("/favorites/:route_id", h.RemoveFavoriteRoute)
	passengers.Get("/nearby-stops", h.GetNearbyStops)

	// ── Public routes (no auth required) ─────────────────────────────────────────
	// Passengers and anonymous users can browse routes, stops, and live locations
	// without creating an account. These reuse the exact same handler functions —
	// just no auth middleware is applied.
	public := api.Group("/public")
	public.Get("/routes", h.GetRoutes)
	public.Get("/routes/:id", h.GetRoute)
	public.Get("/routes/:id/stops", h.GetRouteStops)
	public.Get("/stops", h.GetStops)
	public.Get("/stops/:id", h.GetStop)
	public.Get("/trips/active", h.GetActiveTrips)
	public.Get("/trips/:id/location", h.GetLatestLocation)
	public.Get("/routes/:id/trips", h.GetTripsByRoute)

	// ── WebSockets ─────────────────────────────────────────────────────────────
	api.Get("/ws/driver/:trip_id", fiberWebsocket.New(h.DriverWebSocket))
	api.Get("/ws/passenger/:route_id", fiberWebsocket.New(h.PassengerWebSocket))
}

func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal Server Error"

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	log.Error().Err(err).Int("status", code).Str("path", c.Path()).Msg("Request error")

	return c.Status(code).JSON(fiber.Map{
		"error": message,
	})
}
