package workspacememberservice

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/adapter/pgsqlxrepo/workspacememberrepo"
)

// GetMemberByWorkspaceAndUserID retrieves a specific member by workspace and user ID
func (s *Service) GetMemberByWorkspaceAndUserID(ctx context.Context, workspaceID entity.WorkspaceID, userID entity.UserID) (*entity.WorkspaceMember, error) {
	member, err := s.repository.GetByWorkspaceAndUserID(ctx, workspaceID, userID)
	if err != nil {
		if errors.Is(err, workspacememberrepo.ErrMemberNotFound) {
			s.logger.Warn("Member not found",
				zap.String("workspace_id", workspaceID.String()),
				zap.String("user_id", userID.String()),
				zap.Error(err),
			)
			return nil, ErrMemberNotFound
		}
		s.logger.Error("Failed to find member",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("user_id", userID.String()),
			zap.Error(err),
		)
		return nil, ErrMemberFailedToGet
	}

	return member, nil
}
