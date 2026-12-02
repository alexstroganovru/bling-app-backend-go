package v1

import (
	"go.uber.org/zap"

	"blink-backend/internal/config"
	"blink-backend/internal/handler/http/api/v1/auth"
	"blink-backend/internal/handler/http/middleware"
	"blink-backend/internal/usecase"
)

type Handler struct {
	auth           *auth.Handler
	authMiddleware *middleware.AuthMiddleware
}

func NewHandler(uc *usecase.UseCase, cfg config.Config, logger *zap.Logger, userService middleware.UserService) *Handler {
	return &Handler{
		auth:           auth.NewAuthHandler(uc.Auth, cfg, logger),
		authMiddleware: middleware.NewAuthMiddleware(userService, cfg, logger),
	}
}
