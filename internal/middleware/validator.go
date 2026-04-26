package middleware

import (
	"reflect"
	"strings"
	"sync"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

// ─── Validator singleton ──────────────────────────────────────────────────────

var (
	validate *validator.Validate
	once     sync.Once
)

func getValidator() *validator.Validate {
	once.Do(func() {
		validate = validator.New()

		// Use JSON field names in error messages instead of struct field names
		validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return ""
			}
			return name
		})
	})
	return validate
}

// ─── ValidateBody parses and validates the request body ──────────────────────

// ValidateBody parses JSON body into dst and validates it.
// Returns 400 with field-level errors on failure.
// Usage: if err := middleware.ValidateBody(c, &req); err != nil { return err }
func ValidateBody(c *fiber.Ctx, dst interface{}) error {
	if err := c.BodyParser(dst); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := getValidator().Struct(dst); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":  "Validation failed",
			"fields": formatValidationErrors(err),
		})
	}

	return nil
}

func formatValidationErrors(err error) map[string]string {
	errs := make(map[string]string)
	if ve, ok := err.(validator.ValidationErrors); ok {
		for _, e := range ve {
			field := e.Field()
			switch e.Tag() {
			case "required":
				errs[field] = field + " is required"
			case "email":
				errs[field] = field + " must be a valid email address"
			case "min":
				errs[field] = field + " must be at least " + e.Param() + " characters"
			case "max":
				errs[field] = field + " must be at most " + e.Param() + " characters"
			case "oneof":
				errs[field] = field + " must be one of: " + e.Param()
			case "latitude":
				errs[field] = field + " must be a valid latitude (-90 to 90)"
			case "longitude":
				errs[field] = field + " must be a valid longitude (-180 to 180)"
			case "uuid4":
				errs[field] = field + " must be a valid UUID"
			case "gt":
				errs[field] = field + " must be greater than " + e.Param()
			case "gte":
				errs[field] = field + " must be greater than or equal to " + e.Param()
			default:
				errs[field] = field + " is invalid"
			}
		}
	}
	return errs
}