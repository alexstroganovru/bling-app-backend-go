package useproject

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/service/projectservice"
)

// DeleteProject orchestrates the delete project process
func (uc *UseCase) DeleteProject(
	ctx context.Context,

	actorID entity.UserID,
	workspaceID entity.WorkspaceID,

	projectID entity.ProjectID,
) error {
	workspace, member, project, err := uc.getWorkspaceAndMemberAndProject(ctx, workspaceID, actorID, projectID)
	if err != nil {
		return err
	}

	if err := checkPermissionsForDelete(workspace, member, project); err != nil {
		uc.logger.Warn("Actor lacks permission to delete project",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("actor_id", actorID.String()),
			zap.String("project_id", projectID.String()),
			zap.Error(err),
		)
		return err
	}

	if err := uc.projectService.DeleteProject(ctx, projectID); err != nil {
		if errors.Is(err, projectservice.ErrProjectNotFound) {
			return ErrProjectNotFound
		}
		uc.logger.Error("Failed to delete project",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("project_id", projectID.String()),
			zap.String("actor_id", actorID.String()),
			zap.Error(err),
		)
		return ErrProjectFailedToDelete
	}

	return nil
}

func checkPermissionsForDelete(
	workspace *entity.Workspace,
	member *entity.WorkspaceMember,

	project *entity.Project,
) error {
	if err := checkPermissionsWithProject(workspace, member, project); err != nil {
		return err
	}

	return nil
}
