package workspaceservice

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/entity"
	"blink-backend/internal/service"

	"blink-backend/internal/adapter/pgsqlxrepo/workspacerepo"
)

var (
	ErrWorkspaceNotFound      = errors.New("workspace not found")
	ErrWorkspaceAlreadyExists = errors.New("workspace already exists")

	ErrInvalidStatus = errors.New("invalid workspace status")

	ErrSlugAlreadyExists = errors.New("workspace with this slug already exists")

	ErrWorkspaceFailedToList   = errors.New("failed to get list of workspaces")
	ErrWorkspaceFailedToCount  = errors.New("failed to count workspaces")
	ErrWorkspaceFailedToGet    = errors.New("failed to get workspace")
	ErrWorkspaceFailedToCreate = errors.New("failed to create workspace")
	ErrWorkspaceFailedToUpdate = errors.New("failed to update workspace")
	ErrWorkspaceFailedToDelete = errors.New("failed to delete workspace")
)

type repository interface {
	service.Transactor

	GetList(ctx context.Context, data workspacerepo.ListData) ([]*entity.Workspace, error)
	CountList(ctx context.Context) (int, error)

	GetListByIDs(ctx context.Context, ids []entity.WorkspaceID) ([]*entity.Workspace, error)

	GetByID(ctx context.Context, id entity.WorkspaceID) (*entity.Workspace, error)
	GetBySlug(ctx context.Context, slug string) (*entity.Workspace, error)

	Create(ctx context.Context, data workspacerepo.CreateData) (*entity.Workspace, error)
	Update(ctx context.Context, id entity.WorkspaceID, data workspacerepo.UpdateData) error
	Delete(ctx context.Context, id entity.WorkspaceID) error
	SoftDelete(ctx context.Context, id entity.WorkspaceID) error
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
