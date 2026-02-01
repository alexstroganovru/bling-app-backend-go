package workspaceservice

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/pkg/slugify"

	"blink-backend/internal/entity"

	"blink-backend/internal/adapter/pgsqlxrepo/workspacerepo"
)

// UpdateWorkspaceInput contains the parameters for update workspace
type UpdateWorkspaceInput struct {
	Name   string
	Slug   string
	Status entity.WorkspaceStatus
}

// UpdateWorkspace updates workspace details (name, slug, and status)
func (s *Service) UpdateWorkspace(ctx context.Context, workspaceID entity.WorkspaceID, input UpdateWorkspaceInput) error {
	newInput, err := rewriteUpdateWorkspaceInput(input)
	if err != nil {
		s.logger.Error("Update Workspace failed: Failed to rewrite input",
			zap.Any("input", input),
			zap.Error(err),
		)
		return ErrWorkspaceFailedToUpdate
	}

	if err := s.validateUpdateWorkspace(ctx, workspaceID, *newInput); err != nil {
		return err
	}

	if err := s.repository.Update(ctx, newUpdateWorkspaceData(workspaceID, *newInput)); err != nil {
		if errors.Is(err, workspacerepo.ErrWorkspaceNotFound) {
			return ErrWorkspaceNotFound
		}
		if errors.Is(err, workspacerepo.ErrWorkspaceAlreadyExists) {
			return ErrWorkspaceAlreadyExists
		}
		s.logger.Error("Failed to update workspace",
			zap.String("workspace_id", workspaceID.String()),
			zap.Any("input", input),
			zap.Error(err),
		)
		return ErrWorkspaceFailedToUpdate
	}

	s.logger.Info("Workspace updated successfully", zap.String("workspace_id", workspaceID.String()))

	return nil
}

func rewriteUpdateWorkspaceInput(input UpdateWorkspaceInput) (*UpdateWorkspaceInput, error) {
	if input.Slug == "" {
		input.Slug = slugify.GenerateSlug(input.Name)
	} else {
		input.Slug = slugify.GenerateSlug(input.Slug)
	}

	return &input, nil
}

func (s *Service) validateUpdateWorkspace(ctx context.Context, workspaceID entity.WorkspaceID, input UpdateWorkspaceInput) error {
	workspace, err := s.GetWorkspaceByID(ctx, workspaceID)
	if err != nil {
		s.logger.Warn("Update Workspace failed: workspace not found",
			zap.String("workspace_id", workspaceID.String()),
			zap.Error(err),
		)
		return ErrWorkspaceNotFound
	}

	if input.Status != workspace.Status {
		if !ValidateStatus(input.Status) {
			s.logger.Warn("Update Workspace failed: Invalid status",
				zap.String("workspace_id", workspaceID.String()),
				zap.String("status", string(input.Status)),
			)
			return ErrInvalidStatus
		}
	}

	if input.Slug != workspace.Slug {
		if err := ValidateSlug(input.Slug); err != nil {
			s.logger.Warn("Update Workspace failed: Slug validation failed",
				zap.String("workspace_id", workspaceID.String()),
				zap.String("slug", input.Slug),
				zap.Error(err),
			)
			return err
		}

		existsWorkspace, err := s.GetWorkspaceBySlug(ctx, input.Slug)
		if err == nil && existsWorkspace != nil {
			s.logger.Warn("Update Workspace failed: Slug already exists",
				zap.String("workspace_id", workspaceID.String()),
				zap.String("slug", input.Slug),
			)
			return ErrSlugAlreadyExists
		}
	}

	return nil
}

func newUpdateWorkspaceData(workspaceID entity.WorkspaceID, input UpdateWorkspaceInput) workspacerepo.UpdateData {
	return workspacerepo.UpdateData{
		ID:     workspaceID,
		Name:   input.Name,
		Slug:   input.Slug,
		Status: input.Status,
	}
}
