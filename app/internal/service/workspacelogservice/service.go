package workspacelogservice

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/entity"
	"blink-backend/internal/service"

	"blink-backend/internal/adapter/pgsqlxrepo/workspacelogrepo"
)

var (
	ErrInvalidType = errors.New("invalid workspace log type")

	ErrWorkspaceLogFailedToCreate = errors.New("failed to create workspace log")
)

type repository interface {
	service.Transactor

	Create(ctx context.Context, data workspacelogrepo.CreateData) (*entity.WorkspaceLog, error)
}

type Service struct {
	repository repository
	logger     *zap.Logger
}

func NewService(repository repository, logger *zap.Logger) *Service {
	return &Service{repository, logger}
}
