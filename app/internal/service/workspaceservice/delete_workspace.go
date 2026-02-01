package workspaceservice

import (
	"context"

	"go.uber.org/zap"

	"blink-backend/internal/entity"
)

// DeleteWorkspace deletes a workspace
func (s *Service) DeleteWorkspace(ctx context.Context, workspaceID entity.WorkspaceID) error {
	if err := s.repository.SoftDelete(ctx, workspaceID); err != nil {
		s.logger.Error("Failed to delete workspace",
			zap.String("workspace_id", workspaceID.String()),
			zap.Error(err),
		)
		return ErrWorkspaceFailedToDelete
	}

	s.logger.Info("Workspace deleted successfully", zap.String("workspace_id", workspaceID.String()))

	return nil
}
