package useproject

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/service/projectservice"
)

// UpdateProjectInput contains the parameters for updating a project
type UpdateProjectInput struct {
	Name   string
	Slug   string
	Status entity.ProjectStatus
}

// UpdateProject orchestrates the update project process
func (uc *UseCase) UpdateProject(
	ctx context.Context,

	actorID entity.UserID,
	workspaceID entity.WorkspaceID,

	projectID entity.ProjectID,

	input UpdateProjectInput,
) error {
	workspace, member, project, err := uc.getWorkspaceAndMemberAndProject(ctx, workspaceID, actorID, projectID)
	if err != nil {
		return err
	}

	if err := checkPermissionsForUpdate(workspace, member, project); err != nil {
		uc.logger.Warn("Actor lacks permission to update project",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("actor_id", actorID.String()),
			zap.String("project_id", projectID.String()),
			zap.Error(err),
		)
		return err
	}

	if err := uc.projectService.UpdateProject(ctx, projectID, newUpdateProjectInput(input)); err != nil {
		if errors.Is(err, projectservice.ErrProjectNotFound) {
			return ErrProjectNotFound
		}
		if errors.Is(err, projectservice.ErrProjectAlreadyExists) {
			return ErrProjectAlreadyExists
		}
		if errors.Is(err, projectservice.ErrNameTooShort) ||
			errors.Is(err, projectservice.ErrNameTooLong) ||
			errors.Is(err, projectservice.ErrInvalidStatus) {
			return err
		}
		uc.logger.Error("Failed to update project",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("project_id", projectID.String()),
			zap.String("actor_id", actorID.String()),
			zap.Error(err),
		)
		return ErrProjectFailedToUpdate
	}

	return nil
}

func checkPermissionsForUpdate(
	workspace *entity.Workspace,
	member *entity.WorkspaceMember,

	project *entity.Project,
) error {
	if err := checkPermissionsWithProject(workspace, member, project); err != nil {
		return err
	}

	return nil
}

func newUpdateProjectInput(input UpdateProjectInput) projectservice.UpdateProjectInput {
	return projectservice.UpdateProjectInput{
		Name:   input.Name,
		Slug:   input.Slug,
		Status: input.Status,
	}
}
