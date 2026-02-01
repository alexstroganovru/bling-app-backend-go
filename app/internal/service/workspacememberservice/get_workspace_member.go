package workspacememberservice

import (
	"context"

	"go.uber.org/zap"

	"blink-backend/internal/entity"
)

// GetMemberByWorkspaceAndUserID retrieves a specific member by workspace and user ID
func (s *Service) GetMemberByWorkspaceAndUserID(ctx context.Context, workspaceID entity.WorkspaceID, userID entity.UserID) (*entity.WorkspaceMember, error) {
	member, err := s.repository.GetByWorkspaceAndUserID(ctx, workspaceID, userID)
	if err != nil {
		s.logger.Warn("Member not found",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("user_id", userID.String()),
			zap.Error(err),
		)
		return nil, ErrMemberNotFound
	}

	return member, nil
}
