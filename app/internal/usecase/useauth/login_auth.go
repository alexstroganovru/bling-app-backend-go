package useauth

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"blink-backend/pkg/jwt"
	"blink-backend/pkg/password"

	"blink-backend/internal/entity"

	"blink-backend/internal/service/autheventservice"
	"blink-backend/internal/service/userservice"
)

// LoginInput contains the parameters for user login
type LoginInput struct {
	Username  string
	Password  string
	IPAddress string
	UserAgent string
}

// LoginConfig contains the configuration for user login
type LoginConfig struct {
	JwtSecret      string
	JwtExpireHours int
	MaxAttempts    int
	LockoutMinutes int
}

// LoginOutput contains the result of successful login
type LoginOutput struct {
	UserID    entity.UserID
	Token     string
	ExpiresAt time.Time
}

// Login orchestrates the user login process
func (uc *UseCase) Login(ctx context.Context, input LoginInput, config LoginConfig) (*LoginOutput, error) {
	authEventInput := newCreateAuthEventLoginInput(input)

	user, err := uc.userService.GetUserByUsername(ctx, input.Username)
	if err != nil {
		uc.logger.Warn("Login failed: user not found",
			zap.String("username", input.Username),
		)
		authEventInput.ErrorMessage = userservice.ErrUserNotFound.Error()
		_, _ = uc.authEventService.CreateAuthEvent(ctx, authEventInput)
		return nil, ErrInvalidCredentials
	}

	authEventInput.UserID = &user.ID

	inputUpdate := newUpdateUserInput(user)

	if user.Status == entity.UserStatusDisabled {
		uc.logger.Warn("Login failed: account disabled",
			zap.String("user_id", user.ID.String()),
		)
		authEventInput.ErrorMessage = ErrAccountDisabled.Error()
		_, _ = uc.authEventService.CreateAuthEvent(ctx, authEventInput)
		return nil, ErrAccountDisabled
	}

	if user.Status == entity.UserStatusLocked {
		if user.LockedUntil != nil && time.Now().After(*user.LockedUntil) {
			inputUpdate.Status = entity.UserStatusActive
			inputUpdate.FailedLoginAttempts = 0
			inputUpdate.LockedUntil = nil

			if err := uc.userService.UpdateUser(ctx, user.ID, inputUpdate); err != nil {
				uc.logger.Error("Failed to auto-unlock account",
					zap.String("user_id", user.ID.String()),
					zap.Error(err),
				)
				return nil, err
			}

			uc.logger.Info("Account auto-unlocked after lockout period", zap.String("user_id", user.ID.String()))
		} else {
			uc.logger.Warn("Login failed: account locked",
				zap.String("user_id", user.ID.String()),
				zap.Time("locked_until", *user.LockedUntil),
			)
			authEventInput.ErrorMessage = ErrAccountLocked.Error()
			_, _ = uc.authEventService.CreateAuthEvent(ctx, authEventInput)
			return nil, ErrAccountLocked
		}
	}

	if err := password.ComparePassword(user.Password, input.Password); err != nil {
		inputUpdate.FailedLoginAttempts++

		if inputUpdate.FailedLoginAttempts >= config.MaxAttempts {
			inputUpdate.Status = entity.UserStatusLocked
			lockUntil := time.Now().Add(time.Duration(config.LockoutMinutes) * time.Minute)
			inputUpdate.LockedUntil = &lockUntil

			authEventInput.EventType = entity.AuthEventAccountLocked
			authEventInput.ErrorMessage = ErrTooManyFailedAttempts.Error()

			uc.logger.Warn("Account locked due to too many failed login attempts",
				zap.String("user_id", user.ID.String()),
				zap.Int("failed_attempts", inputUpdate.FailedLoginAttempts),
				zap.Time("locked_until", lockUntil),
			)
		} else {
			authEventInput.ErrorMessage = ErrInvalidPassword.Error()

			uc.logger.Warn("Login failed: invalid password",
				zap.String("user_id", user.ID.String()),
				zap.Int("failed_attempts", inputUpdate.FailedLoginAttempts),
			)
		}

		if err := uc.userService.UpdateUser(ctx, user.ID, inputUpdate); err != nil {
			uc.logger.Error("Failed to update user after failed login",
				zap.String("user_id", user.ID.String()),
				zap.Error(err),
			)
			_, _ = uc.authEventService.CreateAuthEvent(ctx, authEventInput)
			return nil, err
		}

		return nil, ErrInvalidCredentials
	}

	now := time.Now()
	inputUpdate.FailedLoginAttempts = 0
	inputUpdate.LockedUntil = nil
	inputUpdate.LastLoginAt = &now

	if err := uc.userService.UpdateUser(ctx, user.ID, inputUpdate); err != nil {
		uc.logger.Error("Failed to update user after successful login",
			zap.String("user_id", user.ID.String()),
			zap.Error(err),
		)
		authEventInput.ErrorMessage = userservice.ErrUserFailedToUpdate.Error()
		_, _ = uc.authEventService.CreateAuthEvent(ctx, authEventInput)
		return nil, err
	}

	authEventInput.EventType = entity.AuthEventLogin
	authEventInput.Outcome = entity.AuthEventOutcomeSuccess
	authEventInput.ErrorMessage = ""
	_, _ = uc.authEventService.CreateAuthEvent(ctx, authEventInput)

	token, expiresAt, err := jwt.GenerateToken(uuid.UUID(user.ID), user.TokenVersion, config.JwtSecret, config.JwtExpireHours)
	if err != nil {
		uc.logger.Error("Failed to generate JWT token during login",
			zap.String("user_id", user.ID.String()),
			zap.Error(err),
		)

		authEventInput.EventType = entity.AuthEventLoginFailed
		authEventInput.Outcome = entity.AuthEventOutcomeFailure
		authEventInput.ErrorMessage = ErrFailedToGenerateToken.Error()
		_, _ = uc.authEventService.CreateAuthEvent(ctx, authEventInput)
		return nil, err
	}

	return newLoginOutput(user, token, expiresAt), nil
}

func newCreateAuthEventLoginInput(input LoginInput) autheventservice.CreateAuthEventInput {
	return autheventservice.CreateAuthEventInput{
		UserID:    nil,
		EventType: entity.AuthEventLoginFailed,
		IPAddress: input.IPAddress,
		UserAgent: input.UserAgent,
		Outcome:   entity.AuthEventOutcomeFailure,
	}
}

func newUpdateUserInput(user *entity.User) userservice.UpdateUserInput {
	return userservice.UpdateUserInput{
		Username:            user.Username,
		Status:              user.Status,
		TokenVersion:        user.TokenVersion,
		FailedLoginAttempts: user.FailedLoginAttempts,
		LockedUntil:         user.LockedUntil,
		LastLoginAt:         user.LastLoginAt,
	}
}

func newLoginOutput(user *entity.User, token string, expiresAt time.Time) *LoginOutput {
	return &LoginOutput{
		UserID:    user.ID,
		Token:     token,
		ExpiresAt: expiresAt,
	}
}
