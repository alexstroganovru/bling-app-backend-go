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

// Login Authenticates a user and returns a JWT token
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("Failed to decode login request", zap.Error(err))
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

	response, statusCode, err := h.useCase.Login(r.Context(), req, ipAddress, userAgent, h.config)
	if err != nil {
		h.handleLoginError(w, statusCode, err)
		return
	}

	h.respondJSON(w, statusCode, response)
}

func (h *Handler) handleLoginError(w http.ResponseWriter, statusCode int, err error) {
	switch {
	case errors.Is(err, authservice.ErrInvalidCredentials):
		// 401 Unauthorized - generic error message (don't reveal if user exists or password is wrong)
		h.respondError(w, statusCode, "Invalid username or password", nil)
	case errors.Is(err, authservice.ErrAccountLocked):
		// 423 Locked - account temporarily locked due to too many failed attempts
		h.respondError(w, statusCode, "Account temporarily locked due to too many failed login attempts. Please try again later.", nil)
	default:
		h.logger.Error("Unexpected error during login", zap.Error(err))
		h.respondError(w, statusCode, "Internal server error", nil)
	}
}
