package workspacememberservice

import (
	"context"

	"go.uber.org/zap"

	"blink-backend/internal/entity"
)

// GetListMembersByWorkspace retrieves all members of a workspace
func (s *Service) GetListMembersByWorkspace(ctx context.Context, workspaceID entity.WorkspaceID) ([]*entity.WorkspaceMember, error) {
	members, err := s.repository.GetListByWorkspace(ctx, workspaceID)
	if err != nil {
		s.logger.Error("Failed to list workspace members",
			zap.String("workspace_id", workspaceID.String()),
			zap.Error(err),
		)
		return nil, ErrMemberFailedToList
	}

	return members, nil
}

// GetListMembersByUser retrieves all members for a specific user
func (s *Service) GetListMembersByUser(ctx context.Context, userID entity.UserID) ([]*entity.WorkspaceMember, error) {
	members, err := s.repository.GetListByUser(ctx, userID)
	if err != nil {
		s.logger.Error("Failed to list user members",
			zap.String("user_id", userID.String()),
			zap.Error(err),
		)
		return nil, ErrMemberFailedToList
	}

	return members, nil
}
