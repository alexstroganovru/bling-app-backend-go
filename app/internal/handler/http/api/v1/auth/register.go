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
	"blink-backend/internal/service/userservice"
	"blink-backend/internal/usecase/useauth"

	"blink-backend/internal/handler/http/api/v1/models"
)

// Register Creates a new user account and returns a JWT token
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	request, err := validateRegisterRequest(r)
	if err != nil {
		h.logger.Warn("Failed to decode registration request", zap.Error(err))
		_ = httputil.RespondError(w, http.StatusBadRequest, err)
		return
	}

	input := NewRegisterInput(request, httputil.ExtractClientIP(r), r.UserAgent())

	response, err := h.useCase.Register(r.Context(), input, NewRegisterConfig(h.config))
	if err != nil {
		h.handleRegisterError(w, input, err)
		return
	}

	// Set JWT token as httpOnly cookie for cross-domain authentication
	httputil.SetCookie(w, response.Token, int(time.Until(response.ExpiresAt).Seconds()), httputil.CookieConfig{
		Domain:   h.config.Cookie.Domain,
		Secure:   h.config.Cookie.Secure,
		SameSite: h.config.Cookie.SameSite,
	})

	if err := httputil.RespondJSON(w, http.StatusCreated, NewRegisterResponse(response)); err != nil {
		h.logger.Error("Failed to encode JSON response", zap.Error(err))
	}
}

func validateRegisterRequest(r *http.Request) (*models.RegisterRequest, error) {
	var req models.RegisterRequest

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

func (h *Handler) handleRegisterError(w http.ResponseWriter, request useauth.RegisterInput, err error) {
	switch {
	case errors.Is(err, userservice.ErrUsernameValidation):
		_ = httputil.RespondError(w, http.StatusBadRequest, err)
	case errors.Is(err, userservice.ErrPasswordValidation):
		_ = httputil.RespondError(w, http.StatusBadRequest, ErrValidatePassword)
	case errors.Is(err, userservice.ErrUsernameAlreadyExists), errors.Is(err, userservice.ErrUserAlreadyExists):
		_ = httputil.RespondError(w, http.StatusConflict, ErrValidateUsernameAlreadyExists)
	default:
		h.logger.Error("Unexpected error during registration",
			zap.String("username", request.Username),
			zap.Error(err),
		)
		_ = httputil.RespondError(w, http.StatusInternalServerError, service.ErrInternalServer)
	}
}

func NewRegisterInput(request *models.RegisterRequest, ipAddress string, userAgent string) useauth.RegisterInput {
	return useauth.RegisterInput{
		Username:  request.Username,
		Password:  request.Password,
		IPAddress: ipAddress,
		UserAgent: userAgent,
	}
}

func NewRegisterConfig(config config.Config) useauth.RegisterConfig {
	return useauth.RegisterConfig{
		JwtSecret:      config.JWT.Secret,
		JwtExpireHours: config.JWT.ExpireHours,
		BcryptCost:     config.Password.BcryptCost,
	}
}

func NewRegisterResponse(output *useauth.RegisterOutput) *models.AuthResponse {
	return &models.AuthResponse{
		UserId:    uuid.UUID(output.UserID),
		Token:     output.Token,
		ExpiresAt: output.ExpiresAt,
	}
}
