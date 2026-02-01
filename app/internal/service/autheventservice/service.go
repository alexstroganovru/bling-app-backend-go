package autheventservice

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/entity"
	"blink-backend/internal/service"

	"blink-backend/internal/adapter/pgsqlxrepo/autheventrepo"
)

var (
	ErrAuthEventFailedToCreate = errors.New("failed to create auth event")
)

type repository interface {
	service.Transactor

	Create(ctx context.Context, data autheventrepo.CreateData) (*entity.AuthenticationEvent, error)
}

type Service struct {
	repository repository
	logger     *zap.Logger
}

func NewService(repository repository, logger *zap.Logger) *Service {
	return &Service{repository, logger}
}
