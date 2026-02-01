package userservice

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/adapter/pgsqlxrepo/userrepo"
)

// UpdateUserInput contains the parameters for update user
type UpdateUserInput struct {
	Username            string
	Status              entity.UserStatus
	TokenVersion        int
	FailedLoginAttempts int
	LockedUntil         *time.Time
	LastLoginAt         *time.Time
}

// UpdateUser updates user account
// Input: UpdateUserInput
func (s *Service) UpdateUser(ctx context.Context, id entity.UserID, input UpdateUserInput) error {
	if err := s.validateUpdateUser(ctx, id, input); err != nil {
		return err
	}

	newInput, err := rewriteUpdateUserInput(input)
	if err != nil {
		s.logger.Error("Update User failed: Failed to rewrite input",
			zap.String("username", input.Username),
			zap.Error(err),
		)
		return ErrUserFailedToUpdate
	}

	if err := s.repository.Update(ctx, newUpdateUserData(id, *newInput)); err != nil {
		if errors.Is(err, userrepo.ErrUserNotFound) {
			return ErrUserNotFound
		}
		if errors.Is(err, userrepo.ErrUserAlreadyExists) {
			return ErrUserAlreadyExists
		}
		s.logger.Error("Failed to update user",
			zap.String("userID", id.String()),
			zap.Any("input", input),
			zap.Error(err),
		)
		return ErrUserFailedToUpdate
	}

	s.logger.Info("User updated successfully", zap.String("user_id", id.String()))

	return nil
}

func rewriteUpdateUserInput(input UpdateUserInput) (*UpdateUserInput, error) {
	// Add rewrite input logic

	return &input, nil
}

func (s *Service) validateUpdateUser(ctx context.Context, id entity.UserID, input UpdateUserInput) error {
	if err := ValidateUsername(input.Username); err != nil {
		s.logger.Warn("Update User failed: Username validation failed",
			zap.String("username", input.Username),
			zap.Error(err),
		)
		return ErrUsernameValidation
	}

	user, err := s.GetUserByID(ctx, id)
	if err != nil {
		s.logger.Warn("Update User failed: user not found",
			zap.String("userID", id.String()),
			zap.Error(err),
		)
		return ErrUserNotFound
	}

	if user.Username != input.Username {
		existsUser, err := s.GetUserByUsername(ctx, input.Username)
		if err == nil && existsUser != nil {
			s.logger.Warn("Update User failed: Username already exists",
				zap.String("username", input.Username),
			)
			return ErrUsernameAlreadyExists
		}
	}

	return nil
}

func newUpdateUserData(id entity.UserID, input UpdateUserInput) userrepo.UpdateData {
	return userrepo.UpdateData{
		ID:                  id,
		Username:            input.Username,
		Status:              input.Status,
		TokenVersion:        input.TokenVersion,
		FailedLoginAttempts: input.FailedLoginAttempts,
		LockedUntil:         input.LockedUntil,
		LastLoginAt:         input.LastLoginAt,
	}
}
