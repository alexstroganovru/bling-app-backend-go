package userservice

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/adapter/pgsqlxrepo/userrepo"
)

// GetUserByID get a user by their ID
func (s *Service) GetUserByID(ctx context.Context, id entity.UserID) (*entity.User, error) {
	user, err := s.repository.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, userrepo.ErrUserNotFound) {
			s.logger.Warn("User not found",
				zap.String("user_id", id.String()),
				zap.Error(err),
			)
			return nil, ErrUserNotFound
		}
		s.logger.Error("Failed to find user by ID",
			zap.String("user_id", id.String()),
			zap.Error(err),
		)
		return nil, ErrUserFailedToGet
	}

	return user, nil
}

// GetUserByUsername get a user by their username
func (s *Service) GetUserByUsername(ctx context.Context, username string) (*entity.User, error) {
	user, err := s.repository.GetByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, userrepo.ErrUserNotFound) {
			s.logger.Warn("User not found",
				zap.String("username", username),
				zap.Error(err),
			)
			return nil, ErrUserNotFound
		}
		s.logger.Error("Failed to find user by username",
			zap.String("username", username),
			zap.Error(err),
		)
		return nil, ErrUserFailedToGet
	}

	return user, nil
}
