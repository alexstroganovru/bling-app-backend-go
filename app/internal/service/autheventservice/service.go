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

func (s *Service) NewTxContext(ctx context.Context) context.Context {
	return s.repository.NewTxContext(ctx)
}

func (s *Service) InTransaction(ctx context.Context, txFunc func(ctx context.Context) error) error {
	return s.repository.InTransaction(ctx, txFunc)
}

func (s *Service) RunTransaction(ctx context.Context) error {
	return s.repository.RunTransaction(ctx)
}
