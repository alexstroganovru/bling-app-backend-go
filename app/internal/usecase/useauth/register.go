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

// Register orchestrates the user registration process
// Input: models.RegisterRequest with additional context (IP, User-Agent)
// Output: models.AuthResponse with HTTP status code
func (uc *UseCase) Register(ctx context.Context, req models.RegisterRequest, ipAddress, userAgent string, cfg config.Config) (*models.AuthResponse, int, error) {
	serviceReq := authservice.RegisterRequest{
		Username:  req.Username,
		Password:  req.Password,
		IPAddress: ipAddress,
		UserAgent: userAgent,
	}

	serviceResp, err := uc.authService.Register(
		ctx,
		serviceReq,
		cfg.JWT.Secret,
		cfg.JWT.ExpireHours,
		cfg.Password.BcryptCost,
		uc.logger,
	)

	if err != nil {
		switch {
		case errors.Is(err, authservice.ErrPasswordValidation):
			// 400 Bad Request - password doesn't meet requirements
			return nil, http.StatusBadRequest, err
		case errors.Is(err, authservice.ErrUsernameAlreadyExists):
			// 409 Conflict - username already taken
			return nil, http.StatusConflict, err
		default:
			// 500 Internal Server Error - unexpected error
			uc.logger.Error("Unexpected error during registration",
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

	return response, http.StatusCreated, nil
}
