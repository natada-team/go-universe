package fibermiddleware

import (
	"net"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// HeaderMetadata contains generic HTTP header information
type HeaderMetadata struct {
	UserIP        net.IP
	UserAgent     string
	Language      string
	Referer       string
	XForwardedFor string
}

// parseUserIP extracts the real user IP from various headers and connection info.
// This function handles common proxy headers in order of preference:
// 1. X-Forwarded-For (most common for proxies)
// 2. X-Real-IP
// 3. X-Forwarded
// 4. Connection remote address (fallback)
func parseUserIP(c *fiber.Ctx) net.IP {
	// Check X-Forwarded-For header first (most common for proxies)
	if xff := c.Get("X-Forwarded-For"); xff != "" {
		// X-Forwarded-For can contain multiple IPs, take the first one
		ips := strings.Split(xff, ",")
		if len(ips) > 0 {
			ip := strings.TrimSpace(ips[0])
			if parsedIP := net.ParseIP(ip); parsedIP != nil {
				return parsedIP
			}
		}
	}

	// Check X-Real-IP header
	if xri := c.Get("X-Real-IP"); xri != "" {
		if parsedIP := net.ParseIP(xri); parsedIP != nil {
			return parsedIP
		}
	}

	// Check X-Forwarded header
	if xf := c.Get("X-Forwarded"); xf != "" {
		// X-Forwarded format: for=192.0.2.60;proto=http;by=203.0.113.43
		parts := strings.Split(xf, ";")
		for _, part := range parts {
			if strings.HasPrefix(strings.TrimSpace(part), "for=") {
				ip := strings.TrimPrefix(strings.TrimSpace(part), "for=")
				if parsedIP := net.ParseIP(ip); parsedIP != nil {
					return parsedIP
				}
			}
		}
	}

	// Fallback to connection remote address
	if remoteAddr := c.Context().RemoteAddr().String(); remoteAddr != "" {
		// Remove port if present
		host, _, err := net.SplitHostPort(remoteAddr)
		if err != nil {
			// If SplitHostPort fails, try parsing the whole string as IP
			host = remoteAddr
		}
		if parsedIP := net.ParseIP(host); parsedIP != nil {
			return parsedIP
		}
	}

	return nil
}

// ParseHeaderMetadata extracts common HTTP headers from the request
func ParseHeaderMetadata(c *fiber.Ctx) HeaderMetadata {
	return HeaderMetadata{
		UserIP:        parseUserIP(c),
		UserAgent:     c.Get("User-Agent"),
		Language:      c.Get("Accept-Language"),
		Referer:       c.Get("Referer"),
		XForwardedFor: c.Get("X-Forwarded-For"),
	}
}
