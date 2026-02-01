package useworkspacemember

import (
	"context"

	"go.uber.org/zap"

	"blink-backend/internal/entity"
)

// DeleteWorkspaceMember orchestrates the deletion of a workspace member
func (uc *UseCase) DeleteWorkspaceMember(
	ctx context.Context,

	workspaceID entity.WorkspaceID,
	actorID entity.UserID,

	memberID entity.WorkspaceMemberID,
) error {
	workspace, member, err := uc.getWorkspaceAndMember(ctx, workspaceID, actorID)
	if err != nil {
		return err
	}

	if err := checkPermissionsForDelete(workspace, member); err != nil {
		uc.logger.Warn("Actor lacks permission to delete workspace",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("actor_id", actorID.String()),
			zap.String("member_id", memberID.String()),
			zap.Error(err),
		)
		return err
	}

	if err := uc.memberService.DeleteMember(ctx, memberID); err != nil {
		uc.logger.Error("Failed to remove member",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("member_id", memberID.String()),
			zap.String("actor_id", actorID.String()),
			zap.String("member_id", memberID.String()),
			zap.Error(err),
		)
		return ErrMemberFailedToDelete
	}

	return nil
}

func checkPermissionsForDelete(workspace *entity.Workspace, member *entity.WorkspaceMember) error {
	if err := checkPermissions(workspace, member); err != nil {
		return err
	}

	if member.Role != entity.WorkspaceMemberRoleOwner {
		return ErrMemberInsufficientPermissions
	}

	return nil
}
