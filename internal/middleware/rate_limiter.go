package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

// ─── Rate Limiters ────────────────────────────────────────────────────────────
//
// Three tiers of rate limiting:
//
//   AuthLimiter    — strict: 10 requests / minute per IP (login, register)
//   APILimiter     — moderate: 120 requests / minute per IP (general REST)
//   GPSLimiter     — permissive: 60 requests / minute per IP (GPS/status polling)
//
// Usage in main.go:
//
//   auth := api.Group("/auth")
//   auth.Use(middleware.AuthLimiter())
//   auth.Post("/register", h.Register)
//   auth.Post("/login",    h.Login)
//   auth.Post("/refresh",  h.RefreshToken)
//
//   api.Use(middleware.APILimiter())  // apply to all other routes
//
//   // GPS polling endpoints — placed BEFORE APILimiter group if you want a
//   // separate limit, or just let them fall under APILimiter.

// AuthLimiter returns a strict rate limiter for auth endpoints.
// Allows 10 requests per minute per IP — enough for legitimate use,
// tight enough to block brute-force attacks.
func AuthLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        10,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error":       "too many requests",
				"retry_after": "60s",
			})
		},
	})
}

// APILimiter returns a moderate rate limiter for general API endpoints.
// Allows 120 requests per minute per IP (2 req/sec sustained).
func APILimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        120,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error":       "too many requests",
				"retry_after": "60s",
			})
		},
	})
}

// GPSLimiter returns a rate limiter for GPS status polling endpoints.
// Allows 60 requests per minute per IP — one per second, suitable for
// live map refresh from passenger clients.
func GPSLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        60,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error":       "polling too fast",
				"retry_after": "1s",
			})
		},
	})
}
