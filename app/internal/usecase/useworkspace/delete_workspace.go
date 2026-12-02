package useworkspace

import (
	"context"

	"go.uber.org/zap"

	"blink-backend/internal/entity"
)

// DeleteWorkspace orchestrates the delete workspace process
func (uc *UseCase) DeleteWorkspace(ctx context.Context, actorID entity.UserID, workspaceID entity.WorkspaceID) error {
	workspace, member, err := uc.getWorkspaceAndMember(ctx, workspaceID, actorID)
	if err != nil {
		return err
	}

	if err := checkPermissionsForDelete(workspace, member); err != nil {
		uc.logger.Warn("Actor lacks permission to delete workspace",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("actor_id", actorID.String()),
			zap.Error(err),
		)
		return err
	}

	if err := uc.workspaceService.DeleteWorkspace(ctx, workspaceID); err != nil {
		uc.logger.Error("Failed to delete workspace",
			zap.String("workspace_id", workspaceID.String()),
			zap.Error(err),
		)
		return ErrWorkspaceFailedToDelete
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
