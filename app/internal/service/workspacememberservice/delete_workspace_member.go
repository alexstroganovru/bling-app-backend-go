package workspacememberservice

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/adapter/pgsqlxrepo/workspacememberrepo"
)

// DeleteMember removes a member from the workspace
func (s *Service) DeleteMember(ctx context.Context, memberID entity.WorkspaceMemberID) error {
	if err := s.repository.Delete(ctx, memberID); err != nil {
		if errors.Is(err, workspacememberrepo.ErrMemberNotFound) {
			return ErrMemberNotFound
		}
		s.logger.Error("Failed to delete member",
			zap.String("member_id", memberID.String()),
			zap.Error(err),
		)
		return ErrMemberFailedToDelete
	}

	return nil
}
