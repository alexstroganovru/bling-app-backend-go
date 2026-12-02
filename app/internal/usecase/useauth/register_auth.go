package useauth

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"blink-backend/pkg/jwt"

	"blink-backend/internal/entity"

	"blink-backend/internal/service/autheventservice"
	"blink-backend/internal/service/userservice"
)

// RegisterInput contains the parameters for user registration
type RegisterInput struct {
	Username  string
	Password  string
	IPAddress string
	UserAgent string
}

// RegisterConfig contains the configuration for user registration
type RegisterConfig struct {
	JwtSecret      string
	JwtExpireHours int
	BcryptCost     int
}

// RegisterOutput contains the result of successful registration
type RegisterOutput struct {
	UserID    entity.UserID
	Token     string
	ExpiresAt time.Time
}

// Register orchestrates the user registration process
func (uc *UseCase) Register(ctx context.Context, input RegisterInput, config RegisterConfig) (*RegisterOutput, error) {
	authEventInput := newCreateAuthEventRegisterInput(input)

	inputCreate := newCreateUserInput(input)
	configCreate := userservice.CreateUserConfig{BcryptCost: config.BcryptCost}

	user, err := uc.userService.CreateUser(ctx, inputCreate, configCreate)
	if err != nil {
		authEventInput.ErrorMessage = err.Error()
		_, _ = uc.authEventService.CreateAuthEvent(ctx, authEventInput)
		return nil, err
	}

	authEventInput.UserID = &user.ID
	authEventInput.Outcome = entity.AuthEventOutcomeSuccess
	_, _ = uc.authEventService.CreateAuthEvent(ctx, authEventInput)

	token, expiresAt, err := jwt.GenerateToken(uuid.UUID(user.ID), user.TokenVersion, config.JwtSecret, config.JwtExpireHours)
	if err != nil {
		uc.logger.Error("Failed to generate JWT token during registration",
			zap.String("user_id", user.ID.String()),
			zap.Error(err),
		)
		authEventInput.Outcome = entity.AuthEventOutcomeFailure
		authEventInput.ErrorMessage = ErrFailedToGenerateToken.Error()
		_, _ = uc.authEventService.CreateAuthEvent(ctx, authEventInput)
		return nil, err
	}

	uc.logger.Info("User registered successfully", zap.String("user_id", user.ID.String()))

	return newRegisterOutput(user, token, expiresAt), nil
}

func newCreateAuthEventRegisterInput(input RegisterInput) autheventservice.CreateAuthEventInput {
	return autheventservice.CreateAuthEventInput{
		UserID:    nil,
		EventType: entity.AuthEventRegistration,
		IPAddress: input.IPAddress,
		UserAgent: input.UserAgent,
		Outcome:   entity.AuthEventOutcomeFailure,
	}
}

func newCreateUserInput(input RegisterInput) userservice.CreateUserInput {
	return userservice.CreateUserInput{
		Username: input.Username,
		Password: input.Password,
	}
}

func newRegisterOutput(user *entity.User, token string, expiresAt time.Time) *RegisterOutput {
	return &RegisterOutput{
		UserID:    user.ID,
		Token:     token,
		ExpiresAt: expiresAt,
	}
}
