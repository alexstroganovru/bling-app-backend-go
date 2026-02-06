package userservice

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/entity"
	"blink-backend/internal/service"

	"blink-backend/internal/adapter/pgsqlxrepo/userrepo"
)

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")

	ErrUsernameValidation    = errors.New("username validation failed")
	ErrUsernameAlreadyExists = errors.New("username already exists")

	ErrPasswordValidation = errors.New("password validation failed")

	ErrUserFailedToList   = errors.New("failed to list users")
	ErrUserFailedToCount  = errors.New("failed to count users")
	ErrUserFailedToGet    = errors.New("failed to get user")
	ErrUserFailedToCreate = errors.New("failed to create user")
	ErrUserFailedToUpdate = errors.New("failed to update user")
	ErrUserFailedToDelete = errors.New("failed to delete user")
)

type repository interface {
	service.Transactor

	GetList(ctx context.Context, data userrepo.ListData) ([]*entity.User, error)
	CountList(ctx context.Context) (int, error)

	GetByID(ctx context.Context, id entity.UserID) (*entity.User, error)
	GetByUsername(ctx context.Context, username string) (*entity.User, error)

	Create(ctx context.Context, data userrepo.CreateData) (*entity.User, error)
	Update(ctx context.Context, id entity.UserID, data userrepo.UpdateData) error
	Delete(ctx context.Context, id entity.UserID) error
	SoftDelete(ctx context.Context, id entity.UserID) error
}

type Service struct {
	repository repository
	logger     *zap.Logger
}

func NewService(repository repository, logger *zap.Logger) *Service {
	return &Service{repository, logger}
}

func (s *Service) NewTxContext(ctx context.Context) context.Context {
	return s.repository.NewTxContext(ctx)
}

func (s *Service) InTransaction(ctx context.Context, txFunc func(ctx context.Context) error) error {
	return s.repository.InTransaction(ctx, txFunc)
}

func (s *Service) RunTransaction(ctx context.Context) error {
	return s.repository.RunTransaction(ctx)
}
