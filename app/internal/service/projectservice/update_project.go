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

// UpdateProjectInput contains the parameters for updating a project
type UpdateProjectInput struct {
	Name   string
	Slug   string
	Status entity.ProjectStatus
}

// UpdateProject updates project details
func (s *Service) UpdateProject(ctx context.Context, projectID entity.ProjectID, input UpdateProjectInput) error {
	newInput, err := rewriteUpdateProjectInput(input)
	if err != nil {
		s.logger.Warn("Update Project failed: Failed to rewrite input",
			zap.Any("input", input),
			zap.Error(err),
		)
		return ErrProjectFailedToUpdate
	}

	if err := s.validateUpdateProject(ctx, projectID, *newInput); err != nil {
		return err
	}

	if err := s.repository.Update(ctx, projectID, newUpdateProjectData(*newInput)); err != nil {
		if errors.Is(err, projectrepo.ErrProjectNotFound) {
			return ErrProjectNotFound
		}
		if errors.Is(err, projectrepo.ErrProjectAlreadyExists) {
			return ErrProjectAlreadyExists
		}
		s.logger.Error("Failed to update project",
			zap.String("project_id", projectID.String()),
			zap.Any("input", input),
			zap.Error(err),
		)
		return ErrProjectFailedToUpdate
	}

	s.logger.Info("Project updated successfully", zap.String("project_id", projectID.String()))

	return nil
}

func rewriteUpdateProjectInput(input UpdateProjectInput) (*UpdateProjectInput, error) {
	input.Name = strings.TrimSpace(input.Name)

	if input.Slug != "" {
		input.Slug = slugify.GenerateSlug(input.Slug)
	}

	return &input, nil
}

func (s *Service) validateUpdateProject(ctx context.Context, projectID entity.ProjectID, input UpdateProjectInput) error {
	project, err := s.GetProjectByID(ctx, projectID)
	if err != nil {
		return ErrProjectNotFound
	}

	if input.Name != project.Name {
		if err := ValidateName(input.Name); err != nil {
			return err
		}
	}

	if input.Status != project.Status && !ValidateStatus(input.Status) {
		return ErrInvalidStatus
	}

	if input.Slug != project.Slug {
		if err := ValidateSlug(input.Slug); err != nil {
			return err
		}

		existsProject, err := s.GetProjectBySlug(ctx, input.Slug)
		if err == nil && existsProject != nil {
			return ErrSlugAlreadyExists
		}
	}

	return nil
}

func newUpdateProjectData(input UpdateProjectInput) projectrepo.UpdateData {
	return projectrepo.UpdateData{
		Name:   input.Name,
		Slug:   input.Slug,
		Status: input.Status,
	}
}
