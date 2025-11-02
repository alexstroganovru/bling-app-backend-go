package v1

import (
	"go.uber.org/zap"

	"blink-backend/internal/config"
	"blink-backend/internal/usecase"
)

type Handler struct {
	uc     *usecase.UseCase
	logger *zap.Logger
	cfg    config.Config
}

func NewHandler(uc *usecase.UseCase, cfg config.Config, logger *zap.Logger) *Handler {
	return &Handler{
		uc:     uc,
		logger: logger,
		cfg:    cfg,
	}
}
