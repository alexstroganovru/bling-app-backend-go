package useworkspace

import (
	"context"
	"time"

	"go.uber.org/zap"

	"blink-backend/internal/entity"
)

// WorkspaceOutput contains the result of successful workspace creation
type WorkspaceOutput struct {
	ID        entity.WorkspaceID
	Name      string
	Slug      string
	Status    entity.WorkspaceStatus
	CreatedAt time.Time
}

// GetWorkspace orchestrates the get workspace process
func (uc *UseCase) GetWorkspace(
	ctx context.Context,

	actorID entity.UserID,
	workspaceID entity.WorkspaceID,
) (*WorkspaceOutput, error) {
	workspace, member, err := uc.getWorkspaceAndMember(ctx, workspaceID, actorID)
	if err != nil {
		return nil, err
	}

	if err := checkPermissionsForGet(workspace, member); err != nil {
		uc.logger.Warn("Actor lacks permission to get workspace",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("actor_id", actorID.String()),
			zap.Error(err),
		)
		return nil, err
	}

	return newWorkspaceOutput(workspace, member), nil
}

func checkPermissionsForGet(workspace *entity.Workspace, member *entity.WorkspaceMember) error {
	if err := checkPermissions(workspace, member); err != nil {
		return err
	}

	return nil
}

func newWorkspaceOutput(workspace *entity.Workspace, member *entity.WorkspaceMember) *WorkspaceOutput {
	return &WorkspaceOutput{
		ID:        workspace.ID,
		Name:      workspace.Name,
		Slug:      workspace.Slug,
		Status:    workspace.Status,
		CreatedAt: workspace.CreatedAt,
	}
}
