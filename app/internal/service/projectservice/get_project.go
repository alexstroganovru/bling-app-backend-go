package projectservice

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/adapter/pgsqlxrepo/projectrepo"
)

// GetProjectByID gets a project by its ID
func (s *Service) GetProjectByID(ctx context.Context, id entity.ProjectID) (*entity.Project, error) {
	project, err := s.repository.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, projectrepo.ErrProjectNotFound) {
			return nil, ErrProjectNotFound
		}
		s.logger.Error("Failed to find project by ID",
			zap.String("project_id", id.String()),
			zap.Error(err),
		)
		return nil, ErrProjectFailedToGet
	}

	return project, nil
}

// GetProjectBySlug gets a project by its ID within a workspace
func (s *Service) GetProjectBySlug(ctx context.Context, slug string) (*entity.Project, error) {
	project, err := s.repository.GetBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, projectrepo.ErrProjectNotFound) {
			return nil, ErrProjectNotFound
		}
		s.logger.Error("Failed to find project by ID",
			zap.String("slug", slug),
			zap.Error(err),
		)
		return nil, ErrProjectFailedToGet
	}

	return project, nil
}
