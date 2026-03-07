package handlers

import (
	"github.com/gofiber/fiber/v2"
	fiberws "github.com/gofiber/websocket/v2"
	"github.com/google/uuid"
	"github.com/yourusername/bus-tracking-platform/internal/models"
	"github.com/yourusername/bus-tracking-platform/internal/services"
	"github.com/yourusername/bus-tracking-platform/internal/websocket"
	"github.com/yourusername/bus-tracking-platform/pkg/auth"
)

type Handlers struct {
	services   *services.Services
	jwtManager *auth.JWTManager
	wsHub      *websocket.Hub
}

func NewHandlers(services *services.Services, jwtManager *auth.JWTManager, wsHub *websocket.Hub) *Handlers {
	return &Handlers{
		services:   services,
		jwtManager: jwtManager,
		wsHub:      wsHub,
	}
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

// operatorIDFromCtx extracts the authenticated user's operator_id.
// Returns an error response and false if the user is not linked to an operator.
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

// parseUUIDParam parses a named URL param as a UUID, returning an error response on failure.
func parseUUIDParam(c *fiber.Ctx, param string) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params(param))
	if err != nil {
		c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid " + param})
	}
	return id, err
}

// ─── Auth ─────────────────────────────────────────────────────────────────────

func (h *Handlers) Register(c *fiber.Ctx) error {
	var req struct {
		Email       string          `json:"email"`
		Password    string          `json:"password"`
		Name        string          `json:"name"`
		Phone       string          `json:"phone"`
		Role        models.UserRole `json:"role"`
		CompanyName string          `json:"company_name"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.Email == "" || req.Password == "" || req.Name == "" || req.Role == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Email, password, name, and role are required",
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
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Email and password are required"})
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
	return c.JSON(fiber.Map{"message": "Refresh token endpoint - to be implemented"})
}

// ─── Routes ───────────────────────────────────────────────────────────────────

func (h *Handlers) GetRoutes(c *fiber.Ctx) error {
	routes, err := h.services.Route.GetAllRoutes(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch routes"})
	}
	return c.JSON(fiber.Map{"routes": routes})
}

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

func (h *Handlers) GetStops(c *fiber.Ctx) error {
	stops, err := h.services.Route.GetAllStops(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch stops"})
	}
	return c.JSON(fiber.Map{"stops": stops})
}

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

// GetMyTrips returns all trips for the authenticated driver.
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

// StartTrip transitions a scheduled trip to in_progress. Driver only.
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

// EndTrip transitions an in_progress trip to completed. Driver only.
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

// CancelTrip cancels a trip. Operator only.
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

// ─── WebSocket ────────────────────────────────────────────────────────────────

func (h *Handlers) DriverWebSocket(c *fiberws.Conn) {
	defer c.Close()

	for {
		_, msg, err := c.ReadMessage()
		if err != nil {
			break
		}
		if err := c.WriteMessage(fiberws.TextMessage, msg); err != nil {
			break
		}
	}
}

func (h *Handlers) PassengerWebSocket(c *fiberws.Conn) {
	defer c.Close()

	for {
		_, msg, err := c.ReadMessage()
		if err != nil {
			break
		}
		if err := c.WriteMessage(fiberws.TextMessage, msg); err != nil {
			break
		}
	}
}