package auth

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"blink-backend/pkg/httputil"

	"blink-backend/internal/config"

	"blink-backend/internal/service"
	"blink-backend/internal/usecase/useauth"

	"blink-backend/internal/handler/http/api/v1/models"
)

// Login Authenticates a user and returns a JWT token
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	request, err := validateLoginRequest(r)
	if err != nil {
		h.logger.Warn("Failed to decode login request", zap.Error(err))
		_ = httputil.RespondError(w, http.StatusBadRequest, err)
		return
	}

	input := NewLoginInput(request, httputil.ExtractClientIP(r), r.UserAgent())

	response, err := h.useCase.Login(r.Context(), input, NewLoginConfig(h.config))
	if err != nil {
		h.handleLoginError(w, input, err)
		return
	}

	// Set JWT token as httpOnly cookie for cross-domain authentication
	httputil.SetCookie(w, response.Token, int(time.Until(response.ExpiresAt).Seconds()), httputil.CookieConfig{
		Domain:   h.config.Cookie.Domain,
		Secure:   h.config.Cookie.Secure,
		SameSite: h.config.Cookie.SameSite,
	})

	if err := httputil.RespondJSON(w, http.StatusOK, NewLoginResponse(response)); err != nil {
		h.logger.Error("Failed to encode JSON response", zap.Error(err))
	}
}

func validateLoginRequest(r *http.Request) (*models.LoginRequest, error) {
	var req models.LoginRequest

	if err := httputil.DecodeJSON(r, &req); err != nil {
		return nil, err
	}

	req.Username = strings.TrimSpace(req.Username)
	req.Password = strings.TrimSpace(req.Password)

	if req.Username == "" {
		return nil, ErrValidateUsernameRequired
	}
	if req.Password == "" {
		return nil, ErrValidatePasswordRequired
	}

	return &req, nil
}

func (h *Handler) handleLoginError(w http.ResponseWriter, request useauth.LoginInput, err error) {
	switch {
	case errors.Is(err, useauth.ErrInvalidCredentials):
		// 401 Unauthorized - generic error (username doesn't exist OR wrong password)
		_ = httputil.RespondError(w, http.StatusUnauthorized, ErrInvalidCredentials)
	case errors.Is(err, useauth.ErrAccountDisabled):
		// 401 Unauthorized - treat disabled as invalid credentials (generic error)
		_ = httputil.RespondError(w, http.StatusUnauthorized, ErrAccountDisabled)
	case errors.Is(err, useauth.ErrAccountLocked):
		// 423 Locked - account locked due to too many failed attempts
		_ = httputil.RespondError(w, http.StatusLocked, ErrAccountLocked)
	default:
		// 500 Internal Server Error - unexpected error
		h.logger.Error("Unexpected error during login",
			zap.String("username", request.Username),
			zap.Error(err),
		)
		_ = httputil.RespondError(w, http.StatusInternalServerError, service.ErrInternalServer)
	}
}

func NewLoginInput(request *models.LoginRequest, ipAddress string, userAgent string) useauth.LoginInput {
	return useauth.LoginInput{
		Username:  request.Username,
		Password:  request.Password,
		IPAddress: ipAddress,
		UserAgent: userAgent,
	}
}

func NewLoginConfig(config config.Config) useauth.LoginConfig {
	return useauth.LoginConfig{
		JwtSecret:      config.JWT.Secret,
		JwtExpireHours: config.JWT.ExpireHours,
		MaxAttempts:    config.RateLimit.MaxAttempts,
		LockoutMinutes: config.RateLimit.LockoutMinutes,
	}
}

func NewLoginResponse(output *useauth.LoginOutput) *models.AuthResponse {
	return &models.AuthResponse{
		UserId:    uuid.UUID(output.UserID),
		Token:     output.Token,
		ExpiresAt: output.ExpiresAt,
	}
}
