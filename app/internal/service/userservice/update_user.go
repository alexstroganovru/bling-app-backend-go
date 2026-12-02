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
func (s *Service) UpdateUser(ctx context.Context, userID entity.UserID, input UpdateUserInput) error {
	newInput, err := rewriteUpdateUserInput(input)
	if err != nil {
		s.logger.Warn("Update User failed: Failed to rewrite input",
			zap.String("userID", userID.String()),
			zap.String("username", input.Username),
			zap.Error(err),
		)
		return ErrUserFailedToUpdate
	}

	if err := s.validateUpdateUser(ctx, userID, *newInput); err != nil {
		return err
	}

	if err := s.repository.Update(ctx, userID, newUpdateUserData(*newInput)); err != nil {
		if errors.Is(err, userrepo.ErrUserNotFound) {
			return ErrUserNotFound
		}
		if errors.Is(err, userrepo.ErrUserAlreadyExists) {
			return ErrUserAlreadyExists
		}
		s.logger.Error("Failed to update user",
			zap.String("userID", userID.String()),
			zap.Any("input", input),
			zap.Error(err),
		)
		return ErrUserFailedToUpdate
	}

	s.logger.Info("User updated successfully", zap.String("user_id", userID.String()))

	return nil
}

func rewriteUpdateUserInput(input UpdateUserInput) (*UpdateUserInput, error) {
	return &input, nil
}

func (s *Service) validateUpdateUser(ctx context.Context, userId entity.UserID, input UpdateUserInput) error {
	user, err := s.GetUserByID(ctx, userId)
	if err != nil {
		return ErrUserNotFound
	}

	if user.Username != input.Username {
		if err := ValidateUsername(input.Username); err != nil {
			return ErrUsernameValidation
		}

		existsUser, err := s.GetUserByUsername(ctx, input.Username)
		if err == nil && existsUser != nil {
			return ErrUsernameAlreadyExists
		}
	}

	return nil
}

func newUpdateUserData(input UpdateUserInput) userrepo.UpdateData {
	return userrepo.UpdateData{
		Username:            input.Username,
		Status:              input.Status,
		TokenVersion:        input.TokenVersion,
		FailedLoginAttempts: input.FailedLoginAttempts,
		LockedUntil:         input.LockedUntil,
		LastLoginAt:         input.LastLoginAt,
	}
}
