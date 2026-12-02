package projectservice

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/adapter/pgsqlxrepo/projectrepo"
)

// DeleteProject soft-deletes a project
func (s *Service) DeleteProject(ctx context.Context, projectID entity.ProjectID) error {
	if err := s.repository.SoftDelete(ctx, projectID); err != nil {
		if errors.Is(err, projectrepo.ErrProjectNotFound) {
			return ErrProjectNotFound
		}
		s.logger.Error("Failed to delete project",
			zap.String("project_id", projectID.String()),
			zap.Error(err),
		)
		return ErrProjectFailedToDelete
	}

	s.logger.Info("Project deleted successfully", zap.String("project_id", projectID.String()))

	return nil
}
