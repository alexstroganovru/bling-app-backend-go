package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"blink-backend/internal/config"
	"blink-backend/internal/handler/http/api/v1/models"
)

type UseCase interface {
	Register(ctx context.Context, req models.RegisterRequest, ipAddress, userAgent string, cfg config.Config) (*models.AuthResponse, int, error)
	Login(ctx context.Context, req models.LoginRequest, ipAddress, userAgent string, cfg config.Config) (*models.AuthResponse, int, error)
	ValidateToken(ctx context.Context, userID uuid.UUID) (*models.ValidationResponse, int, error)
	Logout(ctx context.Context, userID uuid.UUID, ipAddress, userAgent string) (*models.LogoutResponse, int, error)
}

type Handler struct {
	useCase UseCase
	config  config.Config
	logger  *zap.Logger
}

func NewAuthHandler(useCase UseCase, cfg config.Config, logger *zap.Logger) *Handler {
	return &Handler{
		useCase: useCase,
		config:  cfg,
		logger:  logger,
	}
}

// extractIPAddress extracts the client IP address from the request
// Checks X-Forwarded-For and X-Real-IP headers first (for proxy/load balancer)
// Returns the first IP from X-Forwarded-For if present (original client IP)
func (h *Handler) extractIPAddress(r *http.Request) string {
	// Check X-Forwarded-For header (comma-separated list, first is original client)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// Extract first IP from comma-separated list
		if idx := strings.Index(xff, ","); idx != -1 {
			return strings.TrimSpace(xff[:idx])
		}
		return strings.TrimSpace(xff)
	}

	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return strings.TrimSpace(xri)
	}

	return r.RemoteAddr
}

// respondJSON sends a JSON response with the given status code
func (h *Handler) respondJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.logger.Error("Failed to encode JSON response", zap.Error(err))
	}
}

// respondError sends an error response with the given status code
func (h *Handler) respondError(w http.ResponseWriter, statusCode int, message string, details map[string]interface{}) {
	errorResp := models.ErrorResponse{
		Error:   message,
		Details: &details,
	}
	h.respondJSON(w, statusCode, errorResp)
}
