package workspaceprojectservice

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/adapter/pgsqlxrepo/workspaceprojectrepo"
	"blink-backend/internal/entity"
	"blink-backend/internal/service/projectservice"
)

// CreateProjectInput contains the parameters for creating a project
type CreateProjectInput struct {
	Name string
	Slug string
}

// CreateProject creates a new project and attaches it to the workspace in a single transaction
func (s *Service) CreateProject(ctx context.Context, workspaceID entity.WorkspaceID, input CreateProjectInput) (*entity.Project, error) {
	var project *entity.Project

	txCtx := s.NewTxContext(ctx)

	err := s.InTransaction(txCtx, func(ctx context.Context) error {
		var err error
		project, err = s.projectService.CreateProject(ctx, newCreateProjectData(input))
		return err
	})
	if err != nil {
		return nil, err
	}

	err = s.InTransaction(txCtx, func(ctx context.Context) error {
		if project == nil {
			return ErrProjectFailedToCreate
		}
		return s.repository.AttachToWorkspace(ctx, workspaceID, project.ID)
	})
	if err != nil {
		return nil, err
	}

	if err := s.RunTransaction(txCtx); err != nil {
		if errors.Is(err, workspaceprojectrepo.ErrProjectNotFound) {
			return nil, ErrProjectNotFound
		}

		s.logger.Error("Failed to create project in workspace",
			zap.String("workspace_id", workspaceID.String()),
			zap.Error(err),
		)
		return nil, err
	}

	return project, nil
}

func newCreateProjectData(input CreateProjectInput) projectservice.CreateProjectInput {
	return projectservice.CreateProjectInput{
		Name: input.Name,
		Slug: input.Slug,
	}
}
