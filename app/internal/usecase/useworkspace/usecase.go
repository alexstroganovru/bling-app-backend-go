package useworkspace

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/entity"
	"blink-backend/internal/service"

	"blink-backend/internal/service/workspacelogservice"
	"blink-backend/internal/service/workspacememberservice"
	"blink-backend/internal/service/workspaceservice"
)

var (
	ErrWorkspaceNotFound = errors.New("workspace not found")
	ErrWorkspaceInactive = errors.New("workspace is not active")

	ErrMemberFailedToGet             = errors.New("failed to get workspace member")
	ErrMemberNotFound                = errors.New("user is not a member of this workspace")
	ErrMemberInactive                = errors.New("member is not active in this workspace")
	ErrMemberInsufficientPermissions = errors.New("member does not have sufficient permissions")

	ErrWorkspaceFailedToGet    = errors.New("failed to get workspace")
	ErrWorkspaceFailedToList   = errors.New("failed to list workspaces")
	ErrWorkspaceFailedToCreate = errors.New("failed to create workspace")
	ErrWorkspaceFailedToUpdate = errors.New("failed to update workspace")
	ErrWorkspaceFailedToDelete = errors.New("failed to delete workspace")
)

type workspaceService interface {
	service.Transactor

	GetWorkspaceByID(ctx context.Context, workspaceID entity.WorkspaceID) (*entity.Workspace, error)

	GetListWorkspacesByIDs(ctx context.Context, ids []entity.WorkspaceID) ([]*entity.Workspace, error)

	CreateWorkspace(ctx context.Context, input workspaceservice.CreateWorkspaceInput) (*entity.Workspace, error)
	UpdateWorkspace(ctx context.Context, workspaceID entity.WorkspaceID, input workspaceservice.UpdateWorkspaceInput) error
	DeleteWorkspace(ctx context.Context, workspaceID entity.WorkspaceID) error
}

type workspaceMemberService interface {
	service.Transactor

	GetMemberByWorkspaceAndUserID(ctx context.Context, workspaceID entity.WorkspaceID, userID entity.UserID) (*entity.WorkspaceMember, error)

	GetListMembersByUser(ctx context.Context, userID entity.UserID) ([]*entity.WorkspaceMember, error)

	CreateMember(ctx context.Context, input workspacememberservice.CreateMemberInput) (*entity.WorkspaceMember, error)
}

type workspaceLogService interface {
	service.Transactor

	CreateWorkspaceLog(ctx context.Context, input workspacelogservice.CreateWorkspaceLogInput) (*entity.WorkspaceLog, error)
}

type UseCase struct {
	workspaceService workspaceService
	memberService    workspaceMemberService
	logService       workspaceLogService

	logger *zap.Logger
}

func NewUseCase(
	workspaceService workspaceService,
	memberService workspaceMemberService,
	logService workspaceLogService,

	logger *zap.Logger,
) *UseCase {
	return &UseCase{workspaceService, memberService, logService, logger}
}

func (uc *UseCase) getWorkspaceAndMember(
	ctx context.Context,

	workspaceID entity.WorkspaceID,
	actorID entity.UserID,
) (*entity.Workspace, *entity.WorkspaceMember, error) {
	workspace, err := uc.workspaceService.GetWorkspaceByID(ctx, workspaceID)
	if err != nil {
		if errors.Is(err, workspaceservice.ErrWorkspaceNotFound) {
			uc.logger.Warn("Workspace not found",
				zap.String("workspace_id", workspaceID.String()),
				zap.Error(err),
			)
			return nil, nil, ErrWorkspaceNotFound
		}
		uc.logger.Error("Failed to get workspace",
			zap.String("workspace_id", workspaceID.String()),
			zap.Error(err),
		)
		return nil, nil, ErrWorkspaceFailedToGet
	}

	member, err := uc.memberService.GetMemberByWorkspaceAndUserID(ctx, workspaceID, actorID)
	if err != nil {
		if errors.Is(err, workspacememberservice.ErrMemberNotFound) {
			uc.logger.Warn("Actor not found in workspace",
				zap.String("workspace_id", workspaceID.String()),
				zap.String("actor_id", actorID.String()),
				zap.Error(err),
			)
			return nil, nil, ErrMemberNotFound
		}
		uc.logger.Error("Failed to get workspace member",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("actor_id", actorID.String()),
			zap.Error(err),
		)
		return nil, nil, ErrMemberFailedToGet
	}

	return workspace, member, nil
}

func checkPermissions(workspace *entity.Workspace, member *entity.WorkspaceMember) error {
	if workspace.Status != entity.WorkspaceStatusActive {
		return ErrWorkspaceInactive
	}

	if member.Status != entity.WorkspaceMemberStatusActive {
		return ErrMemberInactive
	}

	return nil
}
