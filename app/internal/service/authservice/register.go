package authservice

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"blink-backend/internal/entity"
	"blink-backend/pkg/jwt"
	"blink-backend/pkg/password"
)

var (
	ErrUsernameAlreadyExists = errors.New("username already exists")
	ErrPasswordValidation    = errors.New("password validation failed")
)

// RegisterRequest contains the parameters for user registration
type RegisterRequest struct {
	Username  string
	Password  string
	IPAddress string
	UserAgent string
}

// RegisterResponse contains the result of successful registration
type RegisterResponse struct {
	UserID    uuid.UUID
	Token     string
	ExpiresAt time.Time
}

// Register creates a new user account and returns a JWT token
func (s *Service) Register(ctx context.Context, req RegisterRequest, jwtSecret string, jwtExpireHours int, bcryptCost int, logger *zap.Logger) (*RegisterResponse, error) {
	if err := password.ValidatePassword(req.Password); err != nil {
		logger.Warn("Password validation failed during registration",
			zap.String("username", req.Username),
			zap.Error(err),
		)
		_ = s.LogAuthEvent(ctx, nil, entity.EventTypeRegistration, req.IPAddress, req.UserAgent, entity.OutcomeFailure, err.Error())
		return nil, ErrPasswordValidation
	}

	existingUser, err := s.userRepo.FindByUsername(ctx, req.Username)
	if err == nil && existingUser != nil {
		logger.Warn("Registration attempted with existing username",
			zap.String("username", req.Username),
		)
		_ = s.LogAuthEvent(ctx, nil, entity.EventTypeRegistration, req.IPAddress, req.UserAgent, entity.OutcomeFailure, "username already exists")
		return nil, ErrUsernameAlreadyExists
	}

	hashedPassword, err := password.HashPassword(req.Password, bcryptCost)
	if err != nil {
		logger.Error("Failed to hash password during registration",
			zap.String("username", req.Username),
			zap.Error(err),
		)
		_ = s.LogAuthEvent(ctx, nil, entity.EventTypeRegistration, req.IPAddress, req.UserAgent, entity.OutcomeFailure, "password hashing failed")
		return nil, err
	}

	now := time.Now()
	user := &entity.User{
		ID:                  uuid.New(),
		Username:            req.Username,
		Password:            hashedPassword,
		Status:              entity.UserStatusActive,
		TokenVersion:        0,
		FailedLoginAttempts: 0,
		LockedUntil:         nil,
		LastLoginAt:         nil,
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	txCtx := s.userRepo.NewTxContext(ctx)

	if err := s.userRepo.InTransaction(txCtx, func(txCtx context.Context) error {
		return s.userRepo.Create(txCtx, user)
	}); err != nil {
		logger.Error("Failed to queue user creation in transaction",
			zap.String("username", req.Username),
			zap.Error(err),
		)
		return nil, err
	}

	if err := s.authEventRepo.InTransaction(txCtx, func(txCtx context.Context) error {
		return s.LogAuthEvent(txCtx, &user.ID, entity.EventTypeRegistration, req.IPAddress, req.UserAgent, entity.OutcomeSuccess, "")
	}); err != nil {
		logger.Error("Failed to queue auth event in transaction",
			zap.String("username", req.Username),
			zap.Error(err),
		)
		return nil, err
	}

	if err := s.userRepo.RunTransaction(txCtx); err != nil {
		logger.Error("Failed to create user during registration",
			zap.String("username", req.Username),
			zap.Error(err),
		)
		_ = s.LogAuthEvent(ctx, &user.ID, entity.EventTypeRegistration, req.IPAddress, req.UserAgent, entity.OutcomeFailure, "user creation failed")
		return nil, err
	}

	token, expiresAt, err := jwt.GenerateToken(user.ID, user.TokenVersion, jwtSecret, jwtExpireHours)
	if err != nil {
		logger.Error("Failed to generate JWT token during registration",
			zap.String("user_id", user.ID.String()),
			zap.String("username", req.Username),
			zap.Error(err),
		)
		_ = s.LogAuthEvent(ctx, &user.ID, entity.EventTypeRegistration, req.IPAddress, req.UserAgent, entity.OutcomeFailure, "token generation failed")
		return nil, err
	}

	logger.Info("User registered successfully",
		zap.String("user_id", user.ID.String()),
		zap.String("username", req.Username),
	)

	return &RegisterResponse{
		UserID:    user.ID,
		Token:     token,
		ExpiresAt: expiresAt,
	}, nil
}
