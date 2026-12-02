package workspaceprojectservice

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/entity"
	"blink-backend/internal/service"

	"blink-backend/internal/adapter/pgsqlxrepo/workspaceprojectrepo"

	"blink-backend/internal/service/projectservice"
)

var (
	ErrProjectNotFound = errors.New("project not found")

	ErrProjectFailedToList   = errors.New("failed to get list of projects")
	ErrProjectFailedToCount  = errors.New("failed to count projects")
	ErrProjectFailedToCreate = errors.New("failed to create project")
)

type repository interface {
	service.Transactor

	GetList(ctx context.Context, workspaceID entity.WorkspaceID, data workspaceprojectrepo.ListData) ([]*entity.Project, error)
	CountList(ctx context.Context, workspaceID entity.WorkspaceID) (int, error)

	AttachToWorkspace(ctx context.Context, workspaceID entity.WorkspaceID, projectID entity.ProjectID) error
}

type projectService interface {
	service.Transactor

	CreateProject(ctx context.Context, input projectservice.CreateProjectInput) (*entity.Project, error)
}

type Service struct {
	repository     repository
	projectService projectService

	logger *zap.Logger
}

func NewService(
	repository repository,
	projectService projectService,
	logger *zap.Logger,
) *Service {
	return &Service{repository, projectService, logger}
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
