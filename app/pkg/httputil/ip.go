package httputil

import (
	"net/http"
	"strings"
)

// ExtractClientIP extracts the client IP address from the HTTP request.
// It checks X-Forwarded-For and X-Real-IP headers first (for proxy/load balancer scenarios).
// Returns the first IP from X-Forwarded-For if present (original client IP),
// falls back to X-Real-IP, and finally to RemoteAddr.
func ExtractClientIP(r *http.Request) string {
	// Check X-Forwarded-For header (comma-separated list, first is original client)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// Extract first IP from comma-separated list
		if idx := strings.Index(xff, ","); idx != -1 {
			return strings.TrimSpace(xff[:idx])
		}
		return strings.TrimSpace(xff)
	}

	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return strings.TrimSpace(xri)
	}

	// Fallback to RemoteAddr
	return r.RemoteAddr
}
