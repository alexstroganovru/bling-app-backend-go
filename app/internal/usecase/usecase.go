package usecase

import (
	"go.uber.org/zap"

	"blink-backend/internal/service/authservice"
	"blink-backend/internal/usecase/useauth"
)

type UseCase struct {
	Auth *useauth.UseCase
}

func NewUseCase(authService *authservice.Service, logger *zap.Logger) *UseCase {
	return &UseCase{
		Auth: useauth.NewUseCase(authService, logger),
	}
}
