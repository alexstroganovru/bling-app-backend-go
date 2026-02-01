package useworkspacemember

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/service/workspacelogservice"
	"blink-backend/internal/service/workspacememberservice"
)

var (
	ErrWorkspaceNotFound = errors.New("workspace not found")
	ErrWorkspaceInactive = errors.New("workspace is not active")

	ErrMemberNotFound                = errors.New("user is not a member of this workspace")
	ErrMemberInactive                = errors.New("member is not active in this workspace")
	ErrMemberInsufficientPermissions = errors.New("member does not have sufficient permissions")

	ErrMemberFailedToCreate = errors.New("failed to create workspace member")
	ErrMemberFailedToList   = errors.New("failed to list workspace members")
	ErrMemberFailedToUpdate = errors.New("failed to update workspace member")
	ErrMemberFailedToDelete = errors.New("failed to delete workspace member")
)

type workspaceService interface {
	GetWorkspaceByID(ctx context.Context, workspaceID entity.WorkspaceID) (*entity.Workspace, error)
}

type workspaceMemberService interface {
	GetMemberByWorkspaceAndUserID(ctx context.Context, workspaceID entity.WorkspaceID, userID entity.UserID) (*entity.WorkspaceMember, error)

	GetListMembersByWorkspace(ctx context.Context, workspaceID entity.WorkspaceID) ([]*entity.WorkspaceMember, error)

	CreateMember(ctx context.Context, input workspacememberservice.CreateMemberInput) (*entity.WorkspaceMember, error)
	UpdateMember(ctx context.Context, input workspacememberservice.UpdateMemberInput) error
	DeleteMember(ctx context.Context, memberID entity.WorkspaceMemberID) error
}

type workspaceLogService interface {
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
		uc.logger.Warn("Workspace not found",
			zap.String("workspace_id", workspaceID.String()),
			zap.Error(err),
		)
		return nil, nil, ErrWorkspaceNotFound
	}

	member, err := uc.memberService.GetMemberByWorkspaceAndUserID(ctx, workspaceID, actorID)
	if err != nil {
		uc.logger.Warn("Actor not found in workspace",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("actor_id", actorID.String()),
			zap.Error(err),
		)
		return nil, nil, ErrMemberNotFound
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
