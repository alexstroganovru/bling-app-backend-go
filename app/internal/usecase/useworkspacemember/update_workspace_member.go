package useworkspacemember

import (
	"context"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/service/workspacememberservice"
)

type MemberUpdateInput struct {
	Role   entity.WorkspaceMemberRole
	Status entity.WorkspaceMemberStatus
}

// UpdateWorkspaceMember orchestrates the process of updating a workspace member's
func (uc *UseCase) UpdateWorkspaceMember(
	ctx context.Context,

	workspaceID entity.WorkspaceID,
	actorID entity.UserID,

	memberID entity.WorkspaceMemberID,

	input MemberUpdateInput,
) error {
	workspace, member, err := uc.getWorkspaceAndMember(ctx, workspaceID, actorID)
	if err != nil {
		return err
	}

	if err := checkPermissionsForUpdate(workspace, member); err != nil {
		uc.logger.Warn("Actor lacks permission to update workspace member",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("actor_id", actorID.String()),
			zap.String("member_id", memberID.String()),
			zap.Error(err),
		)
		return err
	}

	if err := uc.memberService.UpdateMember(ctx, newUpdateMemberInput(memberID, input)); err != nil {
		uc.logger.Error("Failed to update workspace member",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("actor_id", actorID.String()),
			zap.String("member_id", memberID.String()),
			zap.Error(err),
		)
		return ErrMemberFailedToUpdate
	}

	return nil
}

func checkPermissionsForUpdate(workspace *entity.Workspace, member *entity.WorkspaceMember) error {
	if err := checkPermissions(workspace, member); err != nil {
		return err
	}

	if member.Role != entity.WorkspaceMemberRoleOwner &&
		member.Role != entity.WorkspaceMemberRoleManager {
		return ErrMemberInsufficientPermissions
	}

	return nil
}

func newUpdateMemberInput(memberID entity.WorkspaceMemberID, input MemberUpdateInput) workspacememberservice.UpdateMemberInput {
	return workspacememberservice.UpdateMemberInput{
		ID:     memberID,
		Role:   input.Role,
		Status: input.Status,
	}
}
