package auth

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/config"

	"blink-backend/internal/usecase/useauth"
)

var (
	ErrAuthRequired       = errors.New("authentication required")
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrAccountDisabled    = errors.New("account disabled")
	ErrAccountLocked      = errors.New("account temporarily locked due to too many failed login attempts. Please try again later")

	ErrValidateUsernameRequired      = errors.New("username is required")
	ErrValidateUsernameAlreadyExists = errors.New("username already exists")

	ErrValidatePasswordRequired = errors.New("password is required")
	ErrValidatePassword         = errors.New("password must be at least 8 characters and contain uppercase, lowercase, and numbers")
)

type UseCase interface {
	Register(ctx context.Context, input useauth.RegisterInput, config useauth.RegisterConfig) (*useauth.RegisterOutput, error)
	Login(ctx context.Context, input useauth.LoginInput, config useauth.LoginConfig) (*useauth.LoginOutput, error)
	Logout(ctx context.Context, input useauth.LogoutInput) error
}

type Handler struct {
	useCase UseCase
	config  config.Config
	logger  *zap.Logger
}

func NewAuthHandler(useCase UseCase, config config.Config, logger *zap.Logger) *Handler {
	return &Handler{useCase, config, logger}
}
