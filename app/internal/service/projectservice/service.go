package projectservice

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/entity"
	"blink-backend/internal/service"

	"blink-backend/internal/adapter/pgsqlxrepo/projectrepo"
)

var (
	ErrProjectNotFound      = errors.New("project not found")
	ErrProjectAlreadyExists = errors.New("project already exists")

	ErrInvalidStatus = errors.New("invalid project status")

	ErrSlugAlreadyExists = errors.New("project with this slug already exists")

	ErrProjectFailedToList   = errors.New("failed to get list of projects")
	ErrProjectFailedToCount  = errors.New("failed to count projects")
	ErrProjectFailedToGet    = errors.New("failed to get project")
	ErrProjectFailedToCreate = errors.New("failed to create project")
	ErrProjectFailedToUpdate = errors.New("failed to update project")
	ErrProjectFailedToDelete = errors.New("failed to delete project")
)

type repository interface {
	service.Transactor

	GetList(ctx context.Context, data projectrepo.ListData) ([]*entity.Project, error)
	CountList(ctx context.Context) (int, error)

	GetListByIDs(ctx context.Context, ids []entity.ProjectID) ([]*entity.Project, error)

	GetByID(ctx context.Context, id entity.ProjectID) (*entity.Project, error)
	GetBySlug(ctx context.Context, slug string) (*entity.Project, error)

	Create(ctx context.Context, data projectrepo.CreateData) (*entity.Project, error)
	Update(ctx context.Context, id entity.ProjectID, data projectrepo.UpdateData) error
	Delete(ctx context.Context, id entity.ProjectID) error
	SoftDelete(ctx context.Context, id entity.ProjectID) error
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
