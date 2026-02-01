package workspaceservice

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/pkg/slugify"

	"blink-backend/internal/entity"

	"blink-backend/internal/adapter/pgsqlxrepo/workspacerepo"
)

// CreateWorkspaceInput contains the parameters for create workspace
type CreateWorkspaceInput struct {
	Name string
	Slug string
}

// CreateWorkspace creates a new workspace
func (s *Service) CreateWorkspace(ctx context.Context, input CreateWorkspaceInput) (*entity.Workspace, error) {
	newInput, err := rewriteCreateWorkspaceInput(input)
	if err != nil {
		s.logger.Error("Create Workspace failed: Failed to rewrite input",
			zap.Any("input", input),
			zap.Error(err),
		)
		return nil, ErrWorkspaceFailedToCreate
	}

	if err := s.validateCreateWorkspace(ctx, *newInput); err != nil {
		return nil, err
	}

	workspace, err := s.repository.Create(ctx, newCreateWorkspaceData(*newInput))
	if err != nil {
		if errors.Is(err, workspacerepo.ErrWorkspaceAlreadyExists) {
			return nil, ErrWorkspaceAlreadyExists
		}
		s.logger.Error("Failed to create workspace",
			zap.Any("input", input),
			zap.Error(err),
		)
		return nil, ErrWorkspaceFailedToCreate
	}

	s.logger.Info("Workspace created successfully", zap.String("workspace_id", workspace.ID.String()))

	return workspace, nil
}

func rewriteCreateWorkspaceInput(input CreateWorkspaceInput) (*CreateWorkspaceInput, error) {
	if input.Slug == "" {
		input.Slug = slugify.GenerateSlug(input.Name)
	} else {
		input.Slug = slugify.GenerateSlug(input.Slug)
	}

	return &input, nil
}

func (s *Service) validateCreateWorkspace(ctx context.Context, input CreateWorkspaceInput) error {
	if err := ValidateSlug(input.Slug); err != nil {
		s.logger.Warn("Create Workspace failed: Slug validation failed",
			zap.String("slug", input.Slug),
			zap.Error(err),
		)
		return err
	}

	workspace, err := s.GetWorkspaceBySlug(ctx, input.Slug)
	if err == nil && workspace != nil {
		s.logger.Warn("Create Workspace failed: Slug already exists",
			zap.String("slug", input.Slug),
		)
		return ErrSlugAlreadyExists
	}

	return nil
}

func newCreateWorkspaceData(input CreateWorkspaceInput) workspacerepo.CreateData {
	return workspacerepo.CreateData{
		Name: input.Name,
		Slug: input.Slug,
	}
}
