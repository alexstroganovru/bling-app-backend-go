package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

// contextKey is a type for context keys to avoid collisions
type contextKey string

const (
	// CorrelationIDKey is the key for storing correlation ID in request context
	CorrelationIDKey contextKey = "correlation_id"
	// CorrelationIDHeader is the HTTP header name for correlation ID
	CorrelationIDHeader = "X-Correlation-ID"
)

// CorrelationIDMiddleware adds a correlation ID to each request
// If the request already has an X-Correlation-ID header, it uses that value
// Otherwise, it generates a new UUID as the correlation ID
// The correlation ID is added to both the request context and response headers
func CorrelationIDMiddleware() func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Check if correlation ID already exists in request header
			correlationID := r.Header.Get(CorrelationIDHeader)

			// Generate new UUID if not present
			if correlationID == "" {
				correlationID = uuid.New().String()
			}

			// Add correlation ID to request context
			ctx := context.WithValue(r.Context(), CorrelationIDKey, correlationID)

			// Add correlation ID to response headers
			w.Header().Set(CorrelationIDHeader, correlationID)

			// Call next handler with updated context
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetCorrelationID extracts the correlation ID from the request context
// Returns empty string if not found
func GetCorrelationID(ctx context.Context) string {
	if correlationID, ok := ctx.Value(CorrelationIDKey).(string); ok {
		return correlationID
	}
	return ""
}
