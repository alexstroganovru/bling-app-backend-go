package useauth

import (
	"context"

	"github.com/google/uuid"

	"go.uber.org/zap"

	"blink-backend/internal/service/authservice"
)

type authService interface {
	Register(ctx context.Context, req authservice.RegisterRequest, jwtSecret string, jwtExpireHours int, bcryptCost int, logger *zap.Logger) (*authservice.RegisterResponse, error)
	Login(ctx context.Context, req authservice.LoginRequest, jwtSecret string, jwtExpireHours int, maxAttempts int, lockoutMinutes int, logger *zap.Logger) (*authservice.LoginResponse, error)
	ValidateToken(ctx context.Context, userID uuid.UUID, logger *zap.Logger) (*authservice.ValidateResponse, error)
	Logout(ctx context.Context, userID uuid.UUID, ipAddress string, userAgent string, logger *zap.Logger) (*authservice.LogoutResponse, error)
}

type UseCase struct {
	authService authService
	logger      *zap.Logger
}

func NewUseCase(authService authService, logger *zap.Logger) *UseCase {
	return &UseCase{
		authService: authService,
		logger:      logger,
	}
}
