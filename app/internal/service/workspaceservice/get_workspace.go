package workspaceservice

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/pkg/slugify"

	"blink-backend/internal/entity"

	"blink-backend/internal/adapter/pgsqlxrepo/workspacerepo"
)

// GetWorkspaceByID get a workspace by its ID
func (s *Service) GetWorkspaceByID(ctx context.Context, id entity.WorkspaceID) (*entity.Workspace, error) {
	workspace, err := s.repository.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, workspacerepo.ErrWorkspaceNotFound) {
			s.logger.Warn("Workspace not found",
				zap.String("workspace_id", id.String()),
				zap.Error(err),
			)
			return nil, ErrWorkspaceNotFound
		}
		s.logger.Error("Failed to find workspace by ID",
			zap.String("workspace_id", id.String()),
			zap.Error(err),
		)
		return nil, ErrWorkspaceFailedToGet
	}

	return workspace, nil
}

// GetWorkspaceBySlug get a workspace by its slug
func (s *Service) GetWorkspaceBySlug(ctx context.Context, slug string) (*entity.Workspace, error) {
	workspace, err := s.repository.GetBySlug(ctx, slugify.GenerateSlug(slug))
	if err != nil {
		if errors.Is(err, workspacerepo.ErrWorkspaceNotFound) {
			s.logger.Warn("Workspace not found",
				zap.String("slug", slug),
				zap.Error(err),
			)
			return nil, ErrWorkspaceNotFound
		}
		s.logger.Error("Failed to find workspace by slug",
			zap.String("slug", slug),
			zap.Error(err),
		)
		return nil, ErrWorkspaceFailedToGet
	}

	return workspace, nil
}
