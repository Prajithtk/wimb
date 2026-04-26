package handlers

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gofiber/fiber/v2"
	fiberws "github.com/gofiber/websocket/v2"
	"github.com/google/uuid"
	"github.com/yourusername/bus-tracking-platform/internal/middleware"
	"github.com/yourusername/bus-tracking-platform/internal/models"
	"github.com/yourusername/bus-tracking-platform/internal/repository"
	"github.com/yourusername/bus-tracking-platform/internal/services"
	"github.com/yourusername/bus-tracking-platform/internal/websocket"
	"github.com/yourusername/bus-tracking-platform/pkg/auth"
)

type Handlers struct {
	services   *services.Services
	jwtManager *auth.JWTManager
	wsHub      *websocket.Hub
	repos      *repository.Repositories // ← NEW: needed for paginated list handlers
}

func NewHandlers(
	services *services.Services,
	jwtManager *auth.JWTManager,
	wsHub *websocket.Hub,
	repos *repository.Repositories, // ← NEW
) *Handlers {
	return &Handlers{
		services:   services,
		jwtManager: jwtManager,
		wsHub:      wsHub,
		repos:      repos,
	}
}

// ─── Request types ────────────────────────────────────────────────────────────

type RegisterRequest struct {
	Email       string          `json:"email"        validate:"required,email"`
	Password    string          `json:"password"     validate:"required,min=8,max=72"`
	Name        string          `json:"name"         validate:"required,min=2,max=100"`
	Phone       string          `json:"phone"        validate:"required"`
	Role        models.UserRole `json:"role"         validate:"required,oneof=operator driver passenger"`
	CompanyName string          `json:"company_name"`
}

type LoginRequest struct {
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

func (h *Handlers) operatorIDFromCtx(c *fiber.Ctx) (uuid.UUID, bool) {
	userID, ok := c.Locals("user_id").(uuid.UUID)
	if !ok {
		c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid user authentication"})
		return uuid.Nil, false
	}

	user, err := h.services.Auth.GetUserByID(c.Context(), userID)
	if err != nil {
		c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get user info"})
		return uuid.Nil, false
	}

	if user.OperatorID == nil {
		c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "User is not associated with an operator"})
		return uuid.Nil, false
	}

	return *user.OperatorID, true
}

// userFromCtx fetches the full User object for the authenticated user.
// Used when we need role information beyond what user_id alone provides.
func (h *Handlers) userFromCtx(c *fiber.Ctx) (*models.User, bool) {
	userID, ok := c.Locals("user_id").(uuid.UUID)
	if !ok {
		c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid user authentication"})
		return nil, false
	}
	user, err := h.services.Auth.GetUserByID(c.Context(), userID)
	if err != nil {
		c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get user info"})
		return nil, false
	}
	return user, true
}

// optionalUserFromCtx returns the authenticated user if a token was provided,
// or nil (no error) if the request is unauthenticated (public routes).
func (h *Handlers) optionalUserFromCtx(c *fiber.Ctx) *models.User {
    userID, ok := c.Locals("user_id").(uuid.UUID)
    if !ok {
        return nil
    }
    user, err := h.services.Auth.GetUserByID(c.Context(), userID)
    if err != nil {
        return nil
    }
    return user
}

func parseUUIDParam(c *fiber.Ctx, param string) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params(param))
	if err != nil {
		c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid " + param})
	}
	return id, err
}

// ─── Auth ─────────────────────────────────────────────────────────────────────

func (h *Handlers) Register(c *fiber.Ctx) error {
	var req RegisterRequest
	if err := middleware.ValidateBody(c, &req); err != nil {
		return err
	}

	if req.Role == models.RoleOperator && req.CompanyName == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "company_name is required for operator registration",
		})
	}

	user, err := h.services.Auth.Register(
		c.Context(), req.Email, req.Password, req.Name, req.Phone, req.Role, req.CompanyName,
	)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	tokens, err := h.jwtManager.GenerateTokenPair(user.ID, user.Email, user.Role)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to generate tokens"})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"user":          user,
		"access_token":  tokens.AccessToken,
		"refresh_token": tokens.RefreshToken,
	})
}

func (h *Handlers) Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := middleware.ValidateBody(c, &req); err != nil {
		return err
	}

	user, err := h.services.Auth.Login(c.Context(), req.Email, req.Password)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
	}

	tokens, err := h.jwtManager.GenerateTokenPair(user.ID, user.Email, user.Role)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to generate tokens"})
	}

	return c.JSON(fiber.Map{
		"user":          user,
		"access_token":  tokens.AccessToken,
		"refresh_token": tokens.RefreshToken,
	})
}

func (h *Handlers) RefreshToken(c *fiber.Ctx) error {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.RefreshToken == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "refresh_token is required"})
	}

	tokens, err := h.services.Auth.RefreshToken(c.Context(), req.RefreshToken, h.jwtManager)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"access_token":  tokens.AccessToken,
		"refresh_token": tokens.RefreshToken,
	})
}

// ─── Routes ───────────────────────────────────────────────────────────────────
// NOTE: GetRoutes is now in list_handlers.go (paginated version).

func (h *Handlers) GetRoute(c *fiber.Ctx) error {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil
	}
	route, err := h.services.Route.GetRouteByID(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Route not found"})
	}
	return c.JSON(route)
}

func (h *Handlers) CreateRoute(c *fiber.Ctx) error {
	var req services.CreateRouteRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	operatorID, ok := h.operatorIDFromCtx(c)
	if !ok {
		return nil
	}

	route, err := h.services.Route.CreateRoute(c.Context(), operatorID, &req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(route)
}

func (h *Handlers) UpdateRoute(c *fiber.Ctx) error {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil
	}

	operatorID, ok := h.operatorIDFromCtx(c)
	if !ok {
		return nil
	}

	var req services.UpdateRouteRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	route, err := h.services.Route.UpdateRoute(c.Context(), id, operatorID, &req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(route)
}

func (h *Handlers) DeleteRoute(c *fiber.Ctx) error {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil
	}

	operatorID, ok := h.operatorIDFromCtx(c)
	if !ok {
		return nil
	}

	if err := h.services.Route.DeleteRoute(c.Context(), id, operatorID); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// ─── Stops ────────────────────────────────────────────────────────────────────
// NOTE: GetStops is now in list_handlers.go (paginated version).

func (h *Handlers) GetStop(c *fiber.Ctx) error {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil
	}
	stop, err := h.services.Route.GetStopByID(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Stop not found"})
	}
	return c.JSON(stop)
}

func (h *Handlers) CreateStop(c *fiber.Ctx) error {
	var req services.CreateStopRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	stop, err := h.services.Route.CreateStop(c.Context(), &req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(stop)
}

func (h *Handlers) GetStopStatuses(c *fiber.Ctx) error {
	tripID, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil
	}
	statuses, err := h.services.Location.GetStopStatuses(c.Context(), tripID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch stop statuses"})
	}
	return c.JSON(fiber.Map{"stops": statuses})
}

// ─── Buses ────────────────────────────────────────────────────────────────────

func (h *Handlers) GetBuses(c *fiber.Ctx) error {
	operatorID, ok := h.operatorIDFromCtx(c)
	if !ok {
		return nil
	}
	buses, err := h.services.Bus.GetBusesByOperator(c.Context(), operatorID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch buses"})
	}
	return c.JSON(fiber.Map{"buses": buses})
}

func (h *Handlers) GetBus(c *fiber.Ctx) error {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil
	}
	bus, err := h.services.Bus.GetBusByID(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Bus not found"})
	}
	return c.JSON(bus)
}

func (h *Handlers) CreateBus(c *fiber.Ctx) error {
	operatorID, ok := h.operatorIDFromCtx(c)
	if !ok {
		return nil
	}

	var req services.CreateBusRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	bus, err := h.services.Bus.CreateBus(c.Context(), operatorID, &req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(bus)
}

func (h *Handlers) UpdateBus(c *fiber.Ctx) error {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil
	}

	operatorID, ok := h.operatorIDFromCtx(c)
	if !ok {
		return nil
	}

	var req services.UpdateBusRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	bus, err := h.services.Bus.UpdateBus(c.Context(), id, operatorID, &req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(bus)
}

func (h *Handlers) DeleteBus(c *fiber.Ctx) error {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil
	}

	operatorID, ok := h.operatorIDFromCtx(c)
	if !ok {
		return nil
	}

	if err := h.services.Bus.DeleteBus(c.Context(), id, operatorID); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// ─── Trips ────────────────────────────────────────────────────────────────────
// NOTE: GetTrips (paginated+filtered) is now in list_handlers.go.

func (h *Handlers) GetActiveTrips(c *fiber.Ctx) error {
	trips, err := h.services.Trip.GetActiveTrips(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch active trips"})
	}
	return c.JSON(fiber.Map{"trips": trips})
}

func (h *Handlers) GetTrip(c *fiber.Ctx) error {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil
	}
	trip, err := h.services.Trip.GetTrip(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Trip not found"})
	}
	return c.JSON(trip)
}

func (h *Handlers) CreateTrip(c *fiber.Ctx) error {
	operatorID, ok := h.operatorIDFromCtx(c)
	if !ok {
		return nil
	}

	var req services.CreateTripRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.RouteID == uuid.Nil || req.BusID == uuid.Nil || req.DriverID == uuid.Nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "route_id, bus_id, and driver_id are required",
		})
	}

	trip, err := h.services.Trip.CreateTrip(c.Context(), operatorID, req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(trip)
}

func (h *Handlers) GetMyTrips(c *fiber.Ctx) error {
	driverID, ok := c.Locals("user_id").(uuid.UUID)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid user authentication"})
	}
	trips, err := h.services.Trip.GetMyTrips(c.Context(), driverID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch trips"})
	}
	return c.JSON(fiber.Map{"trips": trips})
}

func (h *Handlers) StartTrip(c *fiber.Ctx) error {
	tripID, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil
	}

	driverID, ok := c.Locals("user_id").(uuid.UUID)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid user authentication"})
	}

	trip, err := h.services.Trip.StartTrip(c.Context(), tripID, driverID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(trip)
}

func (h *Handlers) EndTrip(c *fiber.Ctx) error {
	tripID, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil
	}

	driverID, ok := c.Locals("user_id").(uuid.UUID)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid user authentication"})
	}

	trip, err := h.services.Trip.EndTrip(c.Context(), tripID, driverID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(trip)
}

func (h *Handlers) CancelTrip(c *fiber.Ctx) error {
	tripID, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil
	}

	operatorID, ok := h.operatorIDFromCtx(c)
	if !ok {
		return nil
	}

	if err := h.services.Trip.CancelTrip(c.Context(), tripID, operatorID); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// ─── GPS (REST) ───────────────────────────────────────────────────────────────

func (h *Handlers) GetLatestLocation(c *fiber.Ctx) error {
	tripID, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil
	}
	loc, err := h.services.Location.GetLatestLocation(c.Context(), tripID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "No location data found"})
	}
	return c.JSON(loc)
}

func (h *Handlers) GetLocationTrail(c *fiber.Ctx) error {
	tripID, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil
	}
	locations, err := h.services.Location.GetLocationTrail(c.Context(), tripID, 100)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch trail"})
	}
	return c.JSON(fiber.Map{"locations": locations})
}

func (h *Handlers) GetRouteStops(c *fiber.Ctx) error {
	routeID, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil
	}
	stops, err := h.services.Route.GetRouteStops(c.Context(), routeID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Route not found"})
	}
	return c.JSON(fiber.Map{"stops": stops})
}

func (h *Handlers) AddRouteStop(c *fiber.Ctx) error {
	routeID, err := parseUUIDParam(c, "id")
	if err != nil {
		return nil
	}

	operatorID, ok := h.operatorIDFromCtx(c)
	if !ok {
		return nil
	}

	var req services.AddRouteStopRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	routeStop, err := h.services.Route.AddStopToRoute(c.Context(), routeID, operatorID, &req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(routeStop)
}

// ─── WebSocket ────────────────────────────────────────────────────────────────

func (h *Handlers) DriverWebSocket(c *fiberws.Conn) {
	defer c.Close()

	tripID, err := uuid.Parse(c.Params("trip_id"))
	if err != nil {
		writeWSError(c, "Invalid trip_id")
		return
	}

	token := c.Query("token")
	if token == "" {
		writeWSError(c, "Missing token")
		return
	}

	claims, err := h.jwtManager.ValidateToken(token)
	if err != nil {
		writeWSError(c, "Invalid token")
		return
	}

	if claims.Role != models.RoleDriver {
		writeWSError(c, "Only drivers can connect to this endpoint")
		return
	}

	client := &websocket.Client{
		ID:     uuid.New(),
		UserID: claims.UserID,
		Role:   claims.Role,
		TripID: &tripID,
		Conn:   websocket.NewConnection(c),
		Send:   make(chan []byte, 256),
		Hub:    h.wsHub,
	}

	h.wsHub.RegisterClient(client)
	defer h.wsHub.UnregisterClient(client)

	go client.WritePump()

	ctx := context.Background()

	for {
		var update models.GPSUpdate
		if err := c.ReadJSON(&update); err != nil {
			break
		}

		update.TripID = tripID
		if update.Timestamp.IsZero() {
			update.Timestamp = time.Now()
		}

		if err := h.services.Location.ProcessGPSUpdate(ctx, tripID, &update); err != nil {
			writeWSError(c, err.Error())
		}
	}
}

func (h *Handlers) PassengerWebSocket(c *fiberws.Conn) {
	defer c.Close()

	routeID, err := uuid.Parse(c.Params("route_id"))
	if err != nil {
		writeWSError(c, "Invalid route_id")
		return
	}

	token := c.Query("token")
	if token == "" {
		writeWSError(c, "Missing token")
		return
	}

	if _, err := h.jwtManager.ValidateToken(token); err != nil {
		writeWSError(c, "Invalid token")
		return
	}

	client := &websocket.Client{
		ID:       uuid.New(),
		Role:     models.RolePassenger,
		RouteIDs: []uuid.UUID{routeID},
		Conn:     websocket.NewConnection(c),
		Send:     make(chan []byte, 256),
		Hub:      h.wsHub,
	}

	h.wsHub.RegisterClient(client)
	defer h.wsHub.UnregisterClient(client)

	welcomeMsg, _ := json.Marshal(models.WSMessage{
		Type:      models.WSTypeTripUpdate,
		Data:      fiber.Map{"subscribed": true, "route_id": routeID},
		Timestamp: time.Now(),
	})
	c.WriteMessage(fiberws.TextMessage, welcomeMsg)

	client.WritePump()
}

func writeWSError(c *fiberws.Conn, message string) {
	msg, _ := json.Marshal(models.WSMessage{
		Type:      models.WSTypeError,
		Data:      fiber.Map{"error": message},
		Timestamp: time.Now(),
	})
	c.WriteMessage(fiberws.TextMessage, msg)
}
