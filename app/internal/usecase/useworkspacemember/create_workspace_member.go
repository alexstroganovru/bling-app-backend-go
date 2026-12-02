package useworkspacemember

import (
	"context"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/service/workspacememberservice"
)

type MemberCreateInput struct {
	UserID entity.UserID
	Role   entity.WorkspaceMemberRole
}

// CreateWorkspaceMember orchestrates the process of creating a new workspace member
func (uc *UseCase) CreateWorkspaceMember(
	ctx context.Context,

	workspaceID entity.WorkspaceID,
	actorID entity.UserID,

	input MemberCreateInput,
) (*WorkspaceMemberOutput, error) {
	workspace, member, err := uc.getWorkspaceAndMember(ctx, workspaceID, actorID)
	if err != nil {
		return nil, err
	}

	if err := checkPermissionsForCreate(workspace, member); err != nil {
		uc.logger.Warn("Actor lacks permission to create workspace member",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("actor_id", actorID.String()),
			zap.Error(err),
		)
		return nil, err
	}

	member, err = uc.memberService.CreateMember(ctx, newCreateMemberInput(workspace.ID, input))
	if err != nil {
		uc.logger.Error("Failed to create workspace member",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("actor_id", actorID.String()),
			zap.Error(err),
		)
		return nil, ErrMemberFailedToCreate
	}

	return newWorkspaceMemberOutput(member), nil
}

func checkPermissionsForCreate(workspace *entity.Workspace, member *entity.WorkspaceMember) error {
	if err := checkPermissions(workspace, member); err != nil {
		return err
	}

	if member.Role != entity.WorkspaceMemberRoleOwner &&
		member.Role != entity.WorkspaceMemberRoleManager {
		return ErrMemberInsufficientPermissions
	}

	return nil
}

func newCreateMemberInput(workspaceID entity.WorkspaceID, input MemberCreateInput) workspacememberservice.CreateMemberInput {
	return workspacememberservice.CreateMemberInput{
		WorkspaceID: workspaceID,
		UserID:      input.UserID,
		Role:        input.Role,
	}
}
