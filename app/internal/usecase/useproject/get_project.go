package useproject

import (
	"context"
	"time"

	"go.uber.org/zap"

	"blink-backend/internal/entity"
)

type ProjectOutput struct {
	ID          entity.ProjectID
	WorkspaceID entity.WorkspaceID
	Name        string
	Slug        string
	Status      entity.ProjectStatus
	CreatedAt   time.Time
}

// GetProject orchestrates the get project process
func (uc *UseCase) GetProject(
	ctx context.Context,

	actorID entity.UserID,
	workspaceID entity.WorkspaceID,

	projectID entity.ProjectID,
) (*ProjectOutput, error) {
	workspace, member, project, err := uc.getWorkspaceAndMemberAndProject(ctx, workspaceID, actorID, projectID)
	if err != nil {
		return nil, err
	}

	if err := checkPermissionsForGet(workspace, member, project); err != nil {
		uc.logger.Warn("Actor lacks permission to get project",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("actor_id", actorID.String()),
			zap.Error(err),
		)
		return nil, err
	}

	return newProjectOutput(project), nil
}

func checkPermissionsForGet(
	workspace *entity.Workspace,
	member *entity.WorkspaceMember,

	project *entity.Project,
) error {
	if err := checkPermissionsWithProject(workspace, member, project); err != nil {
		return err
	}

	return nil
}

func newProjectOutput(project *entity.Project) *ProjectOutput {
	return &ProjectOutput{
		ID:          project.ID,
		WorkspaceID: *project.WorkspaceID,
		Name:        project.Name,
		Slug:        project.Slug,
		Status:      project.Status,
		CreatedAt:   project.CreatedAt,
	}
}
