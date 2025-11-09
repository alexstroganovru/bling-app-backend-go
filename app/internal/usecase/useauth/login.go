package useauth

import (
	"context"
	"errors"
	"net/http"

	"go.uber.org/zap"

	"blink-backend/internal/config"
	"blink-backend/internal/handler/http/api/v1/models"
	"blink-backend/internal/service/authservice"
)

// Login orchestrates the user login process
// Input: models.LoginRequest with additional context (IP, User-Agent)
// Output: models.AuthResponse with HTTP status code
func (uc *UseCase) Login(ctx context.Context, req models.LoginRequest, ipAddress, userAgent string, cfg config.Config) (*models.AuthResponse, int, error) {
	serviceReq := authservice.LoginRequest{
		Username:  req.Username,
		Password:  req.Password,
		IPAddress: ipAddress,
		UserAgent: userAgent,
	}

	serviceResp, err := uc.authService.Login(
		ctx,
		serviceReq,
		cfg.JWT.Secret,
		cfg.JWT.ExpireHours,
		cfg.RateLimit.MaxAttempts,
		cfg.RateLimit.LockoutMinutes,
		uc.logger,
	)

	if err != nil {
		switch {
		case errors.Is(err, authservice.ErrInvalidCredentials):
			// 401 Unauthorized - generic error (username doesn't exist OR wrong password)
			return nil, http.StatusUnauthorized, err
		case errors.Is(err, authservice.ErrAccountLocked):
			// 423 Locked - account locked due to too many failed attempts
			return nil, http.StatusLocked, err
		case errors.Is(err, authservice.ErrAccountDisabled):
			// 401 Unauthorized - treat disabled as invalid credentials (generic error)
			return nil, http.StatusUnauthorized, authservice.ErrInvalidCredentials
		default:
			// 500 Internal Server Error - unexpected error
			uc.logger.Error("Unexpected error during login",
				zap.String("username", req.Username),
				zap.Error(err),
			)
			return nil, http.StatusInternalServerError, errors.New("internal server error")
		}
	}

	response := &models.AuthResponse{
		UserId:    serviceResp.UserID,
		Token:     serviceResp.Token,
		ExpiresAt: serviceResp.ExpiresAt,
	}

	return response, http.StatusOK, nil
}
