package v1

import (
	"go.uber.org/zap"

	"blink-backend/internal/config"
	"blink-backend/internal/handler/http/api/v1/auth"
	"blink-backend/internal/usecase"
)

type Handler struct {
	uc     *usecase.UseCase
	logger *zap.Logger
	cfg    config.Config
	auth   *AuthHandler
}

type AuthHandler struct {
	handler    *auth.Handler
	middleware *auth.Middleware
}

func NewHandler(uc *usecase.UseCase, cfg config.Config, logger *zap.Logger, userRepo auth.UserRepository) *Handler {
	return &Handler{
		uc:     uc,
		logger: logger,
		cfg:    cfg,

		auth: &AuthHandler{
			handler:    auth.NewAuthHandler(uc.Auth, cfg, logger),
			middleware: auth.NewAuthMiddleware(userRepo, cfg, logger),
		},
	}
}
