package handlers

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/yourusername/bus-tracking-platform/internal/models"
	"github.com/yourusername/bus-tracking-platform/internal/repository"
)

// parsePagination reads ?page= and ?limit= from query params with safe defaults.
func parsePagination(c *fiber.Ctx) repository.PaginationParams {
	page := c.QueryInt("page", 1)
	limit := c.QueryInt("limit", 20)
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return repository.PaginationParams{Page: page, Limit: limit}
}

// parseDate parses a YYYY-MM-DD string.
func parseDate(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}

// ─── GET /api/v1/routes ───────────────────────────────────────────────────────
// Paginated. Operators see only their own routes; all other roles see everything.
// Query params: page (default 1), limit (default 20, max 100)

func (h *Handlers) GetRoutes(c *fiber.Ctx) error {
    p := parsePagination(c)

    // Works for both public (no auth) and authenticated requests.
    // Operators are scoped to their own routes; everyone else sees all routes.
    user := h.optionalUserFromCtx(c)

    var (
        routes []*models.Route
        total  int
        err    error
    )

    if user != nil && user.Role == models.RoleOperator && user.OperatorID != nil {
        routes, total, err = h.repos.Route.GetByOperatorIDPaginated(c.Context(), *user.OperatorID, p)
    } else {
        routes, total, err = h.repos.Route.GetAllPaginated(c.Context(), p)
    }

    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch routes"})
    }
    if routes == nil {
        routes = []*models.Route{}
    }
    return c.JSON(repository.NewPagedResult(routes, total, p.Page, p.SafeLimit()))
}

// ─── GET /api/v1/stops ────────────────────────────────────────────────────────
// Paginated. All authenticated users can list stops.
// Query params: page (default 1), limit (default 20, max 100)

func (h *Handlers) GetStops(c *fiber.Ctx) error {
	p := parsePagination(c)

	stops, total, err := h.repos.Stop.GetAllPaginated(c.Context(), p)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch stops"})
	}
	if stops == nil {
		stops = []*models.Stop{}
	}
	return c.JSON(repository.NewPagedResult(stops, total, p.Page, p.SafeLimit()))
}

// ─── GET /api/v1/trips ───────────────────────────────────────────────────────
// Paginated + filterable. New endpoint for operators to list and filter their trips.
// Query params:
//   page      (default 1)
//   limit     (default 20, max 100)
//   status    (scheduled | in_progress | completed | cancelled)
//   route_id  (UUID)
//   driver_id (UUID)
//   date      (YYYY-MM-DD — matches trips whose scheduled_start falls on this day)
//
// Operators are automatically scoped to their own routes.

func (h *Handlers) GetTrips(c *fiber.Ctx) error {
	user, ok := h.userFromCtx(c)
	if !ok {
		return nil
	}

	filter := repository.TripFilter{Pagination: parsePagination(c)}

	// Scope operators to only see trips on their own routes
	if user.Role == models.RoleOperator && user.OperatorID != nil {
		filter.OperatorID = user.OperatorID
	}

	if s := c.Query("route_id"); s != "" {
		id, err := uuid.Parse(s)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid route_id"})
		}
		filter.RouteID = &id
	}

	if s := c.Query("driver_id"); s != "" {
		id, err := uuid.Parse(s)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid driver_id"})
		}
		filter.DriverID = &id
	}

	if s := c.Query("status"); s != "" {
		status := models.TripStatus(s)
		switch status {
		case models.TripScheduled, models.TripInProgress, models.TripCompleted, models.TripCancelled:
			filter.Status = &status
		default:
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "status must be: scheduled, in_progress, completed, or cancelled",
			})
		}
	}

	if s := c.Query("date"); s != "" {
		t, err := parseDate(s)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "date must be YYYY-MM-DD"})
		}
		filter.Date = &t
	}

	trips, total, err := h.repos.Trip.GetFiltered(c.Context(), filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch trips"})
	}
	if trips == nil {
		trips = []*models.Trip{}
	}

	p := filter.Pagination
	return c.JSON(repository.NewPagedResult(trips, total, p.Page, p.SafeLimit()))
}

// ─── GET /api/v1/public/routes/:id/trips ─────────────────────────────────────
// Returns all trips for a route. No auth required.
// Query params: status (optional filter)

func (h *Handlers) GetTripsByRoute(c *fiber.Ctx) error {
	routeID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid route ID"})
	}

	trips, err := h.repos.Trip.GetByRouteID(c.Context(), routeID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch trips"})
	}
	if trips == nil {
		trips = []*models.Trip{}
	}

	// Optional status filter
	if status := c.Query("status"); status != "" {
		filtered := trips[:0]
		for _, t := range trips {
			if string(t.Status) == status {
				filtered = append(filtered, t)
			}
		}
		trips = filtered
	}

	return c.JSON(fiber.Map{
		"trips": trips,
		"count": len(trips),
	})
}