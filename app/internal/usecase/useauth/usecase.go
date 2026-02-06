package useauth

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/entity"
	"blink-backend/internal/service"

	"blink-backend/internal/service/autheventservice"
	"blink-backend/internal/service/userservice"
)

var (
	ErrInvalidPassword = errors.New("invalid password")

	ErrFailedToGenerateToken = errors.New("failed to generate token")

	ErrInvalidCredentials = errors.New("invalid credentials")

	ErrTooManyFailedAttempts = errors.New("too many failed login attempts")

	ErrAccountLocked   = errors.New("account locked")
	ErrAccountDisabled = errors.New("account disabled")
)

type userService interface {
	service.Transactor

	GetUserByID(ctx context.Context, id entity.UserID) (*entity.User, error)
	GetUserByUsername(ctx context.Context, username string) (*entity.User, error)

	CreateUser(ctx context.Context, input userservice.CreateUserInput, config userservice.CreateUserConfig) (*entity.User, error)
	UpdateUser(ctx context.Context, userID entity.UserID, input userservice.UpdateUserInput) error
}

type authEventService interface {
	service.Transactor

	CreateAuthEvent(ctx context.Context, input autheventservice.CreateAuthEventInput) (*entity.AuthenticationEvent, error)
}

type UseCase struct {
	userService      userService
	authEventService authEventService

	logger *zap.Logger
}

func NewUseCase(
	userService userService,
	authEventService authEventService,

	logger *zap.Logger,
) *UseCase {
	return &UseCase{userService, authEventService, logger}
}
