package handlers

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/yourusername/bus-tracking-platform/internal/middleware"
	"github.com/yourusername/bus-tracking-platform/internal/models"
	"github.com/yourusername/bus-tracking-platform/internal/repository"
	"github.com/yourusername/bus-tracking-platform/internal/services"
)

// passengerUserID extracts the authenticated user's ID from locals.
// Uses the same "user_id" key that the auth middleware sets.
func passengerUserID(c *fiber.Ctx) (uuid.UUID, error) {
	userID, ok := c.Locals("user_id").(uuid.UUID)
	if !ok || userID == uuid.Nil {
		return uuid.Nil, errors.New("missing user_id")
	}
	return userID, nil
}

// ─── Request structs ──────────────────────────────────────────────────────────

type UpdateProfileRequest struct {
	Name  string `json:"name"  validate:"omitempty,min=2,max=100"`
	Phone string `json:"phone" validate:"omitempty,min=5,max=20"`
}

type AddFavoriteRequest struct {
	RouteID string `json:"route_id" validate:"required,uuid"`
}

// ─── GET /api/v1/passengers/me ────────────────────────────────────────────────

func (h *Handlers) GetPassengerProfile(c *fiber.Ctx) error {
	userID, err := passengerUserID(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	profile, err := h.services.Passenger.GetProfile(c.Context(), userID)
	if err != nil {
		if errors.Is(err, services.ErrNotPassenger) {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "not a passenger account"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to get profile"})
	}

	return c.JSON(profile)
}

// ─── PUT /api/v1/passengers/me ────────────────────────────────────────────────

func (h *Handlers) UpdatePassengerProfile(c *fiber.Ctx) error {
	userID, err := passengerUserID(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	var req UpdateProfileRequest
	if err := middleware.ValidateBody(c, &req); err != nil {
		return err
	}

	if req.Name == "" && req.Phone == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "at least one of name or phone must be provided",
		})
	}

	profile, err := h.services.Passenger.UpdateProfile(c.Context(), userID, req.Name, req.Phone)
	if err != nil {
		if errors.Is(err, services.ErrNotPassenger) {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "not a passenger account"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update profile"})
	}

	return c.JSON(profile)
}

// ─── GET /api/v1/passengers/favorites ────────────────────────────────────────

func (h *Handlers) GetFavoriteRoutes(c *fiber.Ctx) error {
	userID, err := passengerUserID(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	favorites, err := h.services.Passenger.GetFavoriteRoutes(c.Context(), userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to get favorites"})
	}

	if favorites == nil {
		favorites = []*models.PassengerFavorite{}
	}

	return c.JSON(fiber.Map{
		"favorites": favorites,
		"count":     len(favorites),
	})
}

// ─── POST /api/v1/passengers/favorites ───────────────────────────────────────

func (h *Handlers) AddFavoriteRoute(c *fiber.Ctx) error {
	userID, err := passengerUserID(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	var req AddFavoriteRequest
	if err := middleware.ValidateBody(c, &req); err != nil {
		return err
	}

	routeID, err := uuid.Parse(req.RouteID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid route_id"})
	}

	if err := h.services.Passenger.AddFavoriteRoute(c.Context(), userID, routeID); err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "route not found"})
		case errors.Is(err, services.ErrFavoriteLimit):
			return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": err.Error()})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to save favorite"})
		}
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "route added to favorites"})
}

// ─── DELETE /api/v1/passengers/favorites/:route_id ───────────────────────────

func (h *Handlers) RemoveFavoriteRoute(c *fiber.Ctx) error {
	userID, err := passengerUserID(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	routeID, err := uuid.Parse(c.Params("route_id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid route_id"})
	}

	if err := h.services.Passenger.RemoveFavoriteRoute(c.Context(), userID, routeID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "favorite not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to remove favorite"})
	}

	return c.JSON(fiber.Map{"message": "route removed from favorites"})
}

// ─── GET /api/v1/passengers/nearby-stops ─────────────────────────────────────
// Query params: lat, lng, radius (meters, optional, default 500, max 5000)

func (h *Handlers) GetNearbyStops(c *fiber.Ctx) error {
	lat := c.QueryFloat("lat", 0)
	lng := c.QueryFloat("lng", 0)
	radius := c.QueryFloat("radius", 500)

	if lat == 0 || lng == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "lat and lng query parameters are required",
		})
	}

	if lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "lat must be -90..90, lng must be -180..180",
		})
	}

	stops, err := h.services.Passenger.GetNearbyStops(c.Context(), lat, lng, radius)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to find nearby stops"})
	}

	if stops == nil {
		stops = []*models.NearbyStop{}
	}

	return c.JSON(fiber.Map{
		"stops":         stops,
		"count":         len(stops),
		"search_radius": radius,
		"center_lat":    lat,
		"center_lng":    lng,
	})
}