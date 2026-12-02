package useworkspace

import (
	"context"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/service/workspaceservice"
)

// WorkspaceUpdateInput contains the parameters for updating workspace
type WorkspaceUpdateInput struct {
	Name   string
	Slug   string
	Status entity.WorkspaceStatus
}

// UpdateWorkspace orchestrates the update workspace process
func (uc *UseCase) UpdateWorkspace(
	ctx context.Context,

	actorID entity.UserID,
	workspaceID entity.WorkspaceID,

	input WorkspaceUpdateInput,
) error {
	workspace, member, err := uc.getWorkspaceAndMember(ctx, workspaceID, actorID)
	if err != nil {
		return err
	}

	if err := checkPermissionsForUpdate(workspace, member, input); err != nil {
		uc.logger.Warn("Actor lacks permission to update workspace",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("actor_id", actorID.String()),
			zap.Error(err),
		)
		return err
	}

	if err := uc.workspaceService.UpdateWorkspace(ctx, workspaceID, newUpdateWorkspaceInput(input, workspace.Status)); err != nil {
		uc.logger.Error("Failed to update workspace",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("actor_id", actorID.String()),
			zap.Error(err),
		)
		return ErrWorkspaceFailedToUpdate
	}

	return nil
}

func checkPermissionsForUpdate(workspace *entity.Workspace, member *entity.WorkspaceMember, input WorkspaceUpdateInput) error {
	if err := checkPermissions(workspace, member); err != nil {
		return err
	}

	if member.Role != entity.WorkspaceMemberRoleOwner &&
		member.Role != entity.WorkspaceMemberRoleManager {
		return ErrMemberInsufficientPermissions
	}

	if input.Slug != workspace.Slug {
		if member.Role != entity.WorkspaceMemberRoleOwner {
			return ErrMemberInsufficientPermissions
		}
	}

	return nil
}

func newUpdateWorkspaceInput(input WorkspaceUpdateInput, status entity.WorkspaceStatus) workspaceservice.UpdateWorkspaceInput {
	return workspaceservice.UpdateWorkspaceInput{
		Name:   input.Name,
		Slug:   input.Slug,
		Status: status,
	}
}
