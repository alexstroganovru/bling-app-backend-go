package userservice

import (
	"context"

	"go.uber.org/zap"

	"blink-backend/internal/entity"
)

// DeleteUser removes a user from the system
func (s *Service) DeleteUser(ctx context.Context, id entity.UserID) error {
	_, err := s.GetUserByID(ctx, id)
	if err != nil {
		return err
	}

	if err := s.repository.SoftDelete(ctx, id); err != nil {
		s.logger.Error("Failed to delete user",
			zap.String("user_id", id.String()),
			zap.Error(err),
		)
		return ErrUserFailedToDelete
	}

	s.logger.Info("User deleted successfully", zap.String("user_id", id.String()))

	return nil
}
