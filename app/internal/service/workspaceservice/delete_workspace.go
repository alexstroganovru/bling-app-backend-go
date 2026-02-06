package workspaceservice

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/adapter/pgsqlxrepo/workspacerepo"
)

// DeleteWorkspace deletes a workspace
func (s *Service) DeleteWorkspace(ctx context.Context, workspaceID entity.WorkspaceID) error {
	if err := s.repository.SoftDelete(ctx, workspaceID); err != nil {
		if errors.Is(err, workspacerepo.ErrWorkspaceNotFound) {
			return ErrWorkspaceNotFound
		}
		s.logger.Error("Failed to delete workspace",
			zap.String("workspace_id", workspaceID.String()),
			zap.Error(err),
		)
		return ErrWorkspaceFailedToDelete
	}

	s.logger.Info("Workspace deleted successfully", zap.String("workspace_id", workspaceID.String()))

	return nil
}
