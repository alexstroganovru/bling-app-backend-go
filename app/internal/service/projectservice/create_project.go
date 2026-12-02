package projectservice

import (
	"context"
	"errors"
	"strings"

	"go.uber.org/zap"

	"blink-backend/pkg/slugify"

	"blink-backend/internal/entity"

	"blink-backend/internal/adapter/pgsqlxrepo/projectrepo"
)

// CreateProjectInput contains the parameters for creating a project
type CreateProjectInput struct {
	Name string
	Slug string
}

// CreateProject creates a new project
func (s *Service) CreateProject(ctx context.Context, input CreateProjectInput) (*entity.Project, error) {
	newInput, err := rewriteCreateProjectInput(input)
	if err != nil {
		s.logger.Error("Create Project failed: Failed to rewrite input",
			zap.Any("input", input),
			zap.Error(err),
		)
		return nil, ErrProjectFailedToCreate
	}

	if err := s.validateCreateProject(ctx, *newInput); err != nil {
		return nil, err
	}

	project, err := s.repository.Create(ctx, newCreateProjectData(*newInput))
	if err != nil {
		if errors.Is(err, projectrepo.ErrProjectAlreadyExists) {
			return nil, ErrProjectAlreadyExists
		}
		s.logger.Error("Failed to create project",
			zap.Any("input", input),
			zap.Error(err),
		)
		return nil, ErrProjectFailedToCreate
	}

	s.logger.Info("Project created successfully", zap.String("project_id", project.ID.String()))

	return project, nil
}

func rewriteCreateProjectInput(input CreateProjectInput) (*CreateProjectInput, error) {
	input.Name = strings.TrimSpace(input.Name)

	if input.Slug == "" {
		input.Slug = slugify.GenerateSlug(input.Name)
	} else {
		input.Slug = slugify.GenerateSlug(input.Slug)
	}

	return &input, nil
}

func (s *Service) validateCreateProject(ctx context.Context, input CreateProjectInput) error {
	if err := ValidateName(input.Name); err != nil {
		return err
	}

	if err := ValidateSlug(input.Slug); err != nil {
		return err
	}

	project, err := s.GetProjectBySlug(ctx, input.Slug)
	if err == nil && project != nil {
		return ErrSlugAlreadyExists
	}

	return nil
}

func newCreateProjectData(input CreateProjectInput) projectrepo.CreateData {
	return projectrepo.CreateData{
		Name: input.Name,
		Slug: input.Slug,
	}
}
