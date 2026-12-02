package workspacememberservice

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/entity"
	"blink-backend/internal/service"

	"blink-backend/internal/adapter/pgsqlxrepo/workspacememberrepo"
)

var (
	ErrMemberNotFound      = errors.New("member not found")
	ErrMemberAlreadyExists = errors.New("user is already a member of this workspace")

	ErrInvalidRole   = errors.New("invalid workspace role")
	ErrInvalidStatus = errors.New("invalid workspace member status")

	ErrMemberFailedToList   = errors.New("failed to list members")
	ErrMemberFailedToCreate = errors.New("failed to create member")
	ErrMemberFailedToGet    = errors.New("failed to get member")
	ErrMemberFailedToUpdate = errors.New("failed to update member")
	ErrMemberFailedToDelete = errors.New("failed to delete member")
)

type repository interface {
	service.Transactor

	GetListByWorkspace(ctx context.Context, workspaceID entity.WorkspaceID) ([]*entity.WorkspaceMember, error)
	GetListByUser(ctx context.Context, userID entity.UserID) ([]*entity.WorkspaceMember, error)

	GetByWorkspaceAndUserID(ctx context.Context, workspaceID entity.WorkspaceID, userID entity.UserID) (*entity.WorkspaceMember, error)

	GetByID(ctx context.Context, memberID entity.WorkspaceMemberID) (*entity.WorkspaceMember, error)

	Create(ctx context.Context, data workspacememberrepo.CreateData) (*entity.WorkspaceMember, error)
	Update(ctx context.Context, id entity.WorkspaceMemberID, data workspacememberrepo.UpdateData) error
	Delete(ctx context.Context, id entity.WorkspaceMemberID) error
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
