package fibermiddleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
)

// GetRequestMiddleware returns a Fiber middleware that tracks request start time
// This middleware stores the request start time in context locals for response time calculation
func GetRequestMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		startTime := time.Now()

		c.Locals("req_start_time", startTime)

		return c.Next()
	}
}
