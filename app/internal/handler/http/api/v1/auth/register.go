package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"blink-backend/internal/handler/http/api/v1/models"
	"blink-backend/internal/service/authservice"
)

// Register Creates a new user account and returns a JWT token
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("Failed to decode registration request", zap.Error(err))
		h.respondError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	req.Username = strings.TrimSpace(req.Username)
	req.Password = strings.TrimSpace(req.Password)

	if req.Username == "" {
		h.respondError(w, http.StatusBadRequest, "Username is required", nil)
		return
	}
	if req.Password == "" {
		h.respondError(w, http.StatusBadRequest, "Password is required", nil)
		return
	}

	ipAddress := h.extractIPAddress(r)
	userAgent := r.UserAgent()

	response, statusCode, err := h.useCase.Register(r.Context(), req, ipAddress, userAgent, h.config)
	if err != nil {
		h.handleRegisterError(w, statusCode, err)
		return
	}

	h.respondJSON(w, statusCode, response)
}

func (h *Handler) handleRegisterError(w http.ResponseWriter, statusCode int, err error) {
	switch {
	case errors.Is(err, authservice.ErrPasswordValidation):
		h.respondError(w, statusCode, "Password must be at least 8 characters and contain uppercase, lowercase, and numbers", nil)
	case errors.Is(err, authservice.ErrUsernameAlreadyExists):
		h.respondError(w, statusCode, "Username already exists", nil)
	default:
		h.logger.Error("Unexpected error during registration", zap.Error(err))
		h.respondError(w, statusCode, "Internal server error", nil)
	}
}
