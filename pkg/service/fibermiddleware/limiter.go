package fibermiddleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

// GetLimiterMiddleware returns a Fiber middleware that limits requests
// Default configuration: 20 requests per minute
func GetLimiterMiddleware() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        20,
		Expiration: 1 * time.Minute,
	})
}

// GetLimiterMiddlewareWithConfig returns a Fiber middleware with custom limiter configuration
func GetLimiterMiddlewareWithConfig(max int, expiration time.Duration) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        max,
		Expiration: expiration,
	})
}