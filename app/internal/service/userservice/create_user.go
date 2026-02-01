package userservice

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/pkg/password"

	"blink-backend/internal/entity"

	"blink-backend/internal/adapter/pgsqlxrepo/userrepo"
)

// CreateUserInput contains the parameters for create user
type CreateUserInput struct {
	Username string
	Password string
}

// CreateUserConfig contains the configuration for create user
type CreateUserConfig struct{ BcryptCost int }

// CreateUser creates a new user account
// Input: CreateUserInput, CreateUserConfig
// Output: CreateUserOutput
func (s *Service) CreateUser(ctx context.Context, input CreateUserInput, config CreateUserConfig) (*entity.User, error) {
	if err := s.validateCreateUser(ctx, input); err != nil {
		return nil, err
	}

	newInput, err := rewriteCreateUserInput(input, config)
	if err != nil {
		s.logger.Error("Create User failed: Failed to rewrite input",
			zap.String("username", input.Username),
			zap.Error(err),
		)
		return nil, ErrUserFailedToCreate
	}

	user, err := s.repository.Create(ctx, newCreateUserData(*newInput))
	if err != nil {
		if errors.Is(err, userrepo.ErrUserAlreadyExists) {
			return nil, ErrUserAlreadyExists
		}
		s.logger.Error("Failed to create user",
			zap.String("username", input.Username),
			zap.Any("input", input),
			zap.Error(err),
		)
		return nil, ErrUserFailedToCreate
	}

	s.logger.Info("User created successfully", zap.String("user_id", user.ID.String()))

	return user, nil
}

func rewriteCreateUserInput(input CreateUserInput, config CreateUserConfig) (*CreateUserInput, error) {
	hashedPassword, err := password.HashPassword(input.Password, config.BcryptCost)
	if err != nil {
		return nil, err
	}

	input.Password = hashedPassword

	return &input, nil
}

func (s *Service) validateCreateUser(ctx context.Context, input CreateUserInput) error {
	if err := ValidateUsername(input.Username); err != nil {
		s.logger.Warn("Create User failed: Username validation failed",
			zap.String("username", input.Username),
			zap.Error(err),
		)
		return ErrUsernameValidation
	}

	if err := ValidatePassword(input.Password); err != nil {
		s.logger.Warn("Create User failed: Password validation failed",
			zap.String("username", input.Username),
			zap.Error(err),
		)
		return ErrPasswordValidation
	}

	user, err := s.GetUserByUsername(ctx, input.Username)
	if err == nil && user != nil {
		s.logger.Warn("Create User failed: Username already exists",
			zap.String("username", input.Username),
		)
		return ErrUsernameAlreadyExists
	}

	return nil
}

func newCreateUserData(input CreateUserInput) userrepo.CreateData {
	return userrepo.CreateData{
		Username: input.Username,
		Password: input.Password,
	}
}
