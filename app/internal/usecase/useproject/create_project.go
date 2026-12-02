package useproject

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/service/projectservice"
	"blink-backend/internal/service/workspaceprojectservice"
)

// CreateProjectInput contains the parameters for creating a project
type CreateProjectInput struct {
	Name string
	Slug string
}

// CreateProject orchestrates the create project process
func (uc *UseCase) CreateProject(
	ctx context.Context,

	actorID entity.UserID,
	workspaceID entity.WorkspaceID,

	input CreateProjectInput,
) (*ProjectOutput, error) {
	workspace, member, err := uc.getWorkspaceAndMember(ctx, workspaceID, actorID)
	if err != nil {
		return nil, err
	}

	if err := checkPermissionsForCreate(workspace, member); err != nil {
		uc.logger.Warn("Actor lacks permission to create project",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("actor_id", actorID.String()),
			zap.Error(err),
		)
		return nil, err
	}

	project, err := uc.workspaceProjectService.CreateProject(ctx, workspaceID, newCreateProjectInput(input))
	if err != nil {
		if errors.Is(err, projectservice.ErrProjectAlreadyExists) {
			return nil, ErrProjectAlreadyExists
		}
		if errors.Is(err, projectservice.ErrNameTooShort) ||
			errors.Is(err, projectservice.ErrNameTooLong) ||
			errors.Is(err, projectservice.ErrInvalidStatus) {
			return nil, err
		}
		uc.logger.Error("Failed to create project",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("actor_id", actorID.String()),
			zap.Error(err),
		)
		return nil, ErrProjectFailedToCreate
	}

	return newProjectOutput(project), nil
}

func checkPermissionsForCreate(workspace *entity.Workspace, member *entity.WorkspaceMember) error {
	if err := checkPermissions(workspace, member); err != nil {
		return err
	}

	return nil
}

func newCreateProjectInput(input CreateProjectInput) workspaceprojectservice.CreateProjectInput {
	return workspaceprojectservice.CreateProjectInput{
		Name: input.Name,
		Slug: input.Slug,
	}
}
