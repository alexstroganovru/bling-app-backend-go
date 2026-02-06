package useproject

import (
	"context"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/service/workspaceprojectservice"
)

// GetListProjectsInput contains parameters for listing projects
type GetListProjectsInput struct {
	Limit  int
	Offset int
}

// GetListProjects orchestrates the list projects process
func (uc *UseCase) GetListProjects(
	ctx context.Context,

	actorID entity.UserID,
	workspaceID entity.WorkspaceID,

	input GetListProjectsInput,
) ([]*ProjectOutput, int, error) {
	workspace, member, err := uc.getWorkspaceAndMember(ctx, workspaceID, actorID)
	if err != nil {
		return nil, 0, err
	}

	if err := checkPermissionsForGetList(workspace, member); err != nil {
		uc.logger.Warn("Actor lacks permission to list projects",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("actor_id", actorID.String()),
			zap.Error(err),
		)
		return nil, 0, err
	}

	projects, total, err := uc.workspaceProjectService.GetListProjects(ctx, workspaceID, newGetListProjectsInput(input))
	if err != nil {
		uc.logger.Error("Failed to list projects",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("actor_id", actorID.String()),
			zap.Error(err),
		)
		return nil, 0, ErrProjectFailedToList
	}

	projectsOutput := make([]*ProjectOutput, total)
	for i, project := range projects {
		projectsOutput[i] = newProjectOutput(project)
	}

	return projectsOutput, total, nil
}

func checkPermissionsForGetList(workspace *entity.Workspace, member *entity.WorkspaceMember) error {
	if err := checkPermissions(workspace, member); err != nil {
		return err
	}

	return nil
}

func newGetListProjectsInput(input GetListProjectsInput) workspaceprojectservice.GetListProjectsInput {
	return workspaceprojectservice.GetListProjectsInput{
		Limit:  input.Limit,
		Offset: input.Offset,
	}
}
