package fibermiddleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
)

// MeasureResponseTimeMs calculates the response time in milliseconds
// This function requires GetRequestMiddleware to be used first to set the start time
func MeasureResponseTimeMs(fc *fiber.Ctx) int64 {
	var (
		responseTimeMs int64 = 0
	)
	// validate request time from context if exist calculate the latency
	if startTime, ok := fc.Locals("req_start_time").(time.Time); ok {
		// measures the time elapsed from startTime to the present.
		responseTimeMs = time.Since(startTime).Milliseconds()
	}
	return responseTimeMs
}