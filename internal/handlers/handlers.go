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

func (h *Handlers) Register(c *fiber.Ctx) error {
	var req struct {
		Email       string          `json:"email"`
		Password    string          `json:"password"`
		Name        string          `json:"name"`
		Phone       string          `json:"phone"`
		Role        models.UserRole `json:"role"`
		CompanyName string          `json:"company_name"` // Add this
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate
	if req.Email == "" || req.Password == "" || req.Name == "" || req.Role == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Email, password, name, and role are required",
		})
	}

	// Register user (pass company_name for operators)
	user, err := h.services.Auth.Register(
		c.Context(), req.Email, req.Password, req.Name, req.Phone, req.Role, req.CompanyName,
	)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Generate tokens
	tokens, err := h.jwtManager.GenerateTokenPair(user.ID, user.Email, user.Role)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to generate tokens",
		})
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
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Email and password are required",
		})
	}

	// Login
	user, err := h.services.Auth.Login(c.Context(), req.Email, req.Password)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Generate tokens
	tokens, err := h.jwtManager.GenerateTokenPair(user.ID, user.Email, user.Role)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to generate tokens",
		})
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

func (h *Handlers) GetRoutes(c *fiber.Ctx) error {
	routes, err := h.services.Route.GetAllRoutes(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch routes",
		})
	}

	return c.JSON(fiber.Map{"routes": routes})
}

func (h *Handlers) GetRoute(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid route ID",
		})
	}

	route, err := h.services.Route.GetRouteByID(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Route not found",
		})
	}

	return c.JSON(route)
}

func (h *Handlers) CreateRoute(c *fiber.Ctx) error {
	var req services.CreateRouteRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Get authenticated user ID from JWT
	userID, ok := c.Locals("user_id").(uuid.UUID)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid user authentication",
		})
	}

	// Fetch user to get their operator_id
	user, err := h.services.Auth.GetUserByID(c.Context(), userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get user info",
		})
	}

	// Check if user has an operator
	if user.OperatorID == nil {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "User is not associated with an operator company",
		})
	}

	// Create route for user's operator
	route, err := h.services.Route.CreateRoute(c.Context(), *user.OperatorID, &req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(route)
}

func (h *Handlers) UpdateRoute(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"message": "Update route endpoint - to be implemented"})
}

func (h *Handlers) DeleteRoute(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"message": "Delete route endpoint - to be implemented"})
}

func (h *Handlers) GetStops(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"stops": []interface{}{}})
}

func (h *Handlers) GetStop(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"message": "Get stop endpoint - to be implemented"})
}

func (h *Handlers) CreateStop(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"message": "Create stop endpoint - to be implemented"})
}

func (h *Handlers) GetActiveTrips(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"trips": []interface{}{}})
}

func (h *Handlers) GetTrip(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"message": "Get trip endpoint - to be implemented"})
}

func (h *Handlers) CreateTrip(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"message": "Create trip endpoint - to be implemented"})
}

func (h *Handlers) StartTrip(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"message": "Start trip endpoint - to be implemented"})
}

func (h *Handlers) EndTrip(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"message": "End trip endpoint - to be implemented"})
}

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
