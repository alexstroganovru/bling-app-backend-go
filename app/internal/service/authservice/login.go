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
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrAccountLocked      = errors.New("account locked")
	ErrAccountDisabled    = errors.New("account disabled")
)

// LoginRequest contains the parameters for user login
type LoginRequest struct {
	Username  string
	Password  string
	IPAddress string
	UserAgent string
}

// LoginResponse contains the result of successful login
type LoginResponse struct {
	UserID    uuid.UUID
	Token     string
	ExpiresAt time.Time
}

// Login authenticates a user and returns a JWT token
func (s *Service) Login(ctx context.Context, req LoginRequest, jwtSecret string, jwtExpireHours int, maxAttempts int, lockoutMinutes int, logger *zap.Logger) (*LoginResponse, error) {
	user, err := s.userRepo.FindByUsername(ctx, req.Username)
	if err != nil {
		logger.Warn("Login failed: user not found",
			zap.String("username", req.Username),
		)
		_ = s.LogAuthEvent(ctx, nil, entity.EventTypeLoginFailed, req.IPAddress, req.UserAgent, entity.OutcomeFailure, "user not found")
		return nil, ErrInvalidCredentials
	}

	if user.Status == entity.UserStatusDisabled {
		logger.Warn("Login failed: account disabled",
			zap.String("user_id", user.ID.String()),
			zap.String("username", req.Username),
		)
		_ = s.LogAuthEvent(ctx, &user.ID, entity.EventTypeLoginFailed, req.IPAddress, req.UserAgent, entity.OutcomeFailure, "account disabled")
		return nil, ErrAccountDisabled
	}

	if user.Status == entity.UserStatusLocked {
		if user.LockedUntil != nil && time.Now().After(*user.LockedUntil) {
			user.Status = entity.UserStatusActive
			user.FailedLoginAttempts = 0
			user.LockedUntil = nil

			txCtx := s.userRepo.NewTxContext(ctx)
			if err := s.userRepo.InTransaction(txCtx, func(txCtx context.Context) error {
				return s.userRepo.Update(txCtx, user)
			}); err != nil {
				return nil, err
			}

			if err := s.userRepo.RunTransaction(txCtx); err != nil {
				logger.Error("Failed to auto-unlock account",
					zap.String("user_id", user.ID.String()),
					zap.Error(err),
				)
				return nil, err
			}

			logger.Info("Account auto-unlocked after lockout period",
				zap.String("user_id", user.ID.String()),
				zap.String("username", req.Username),
			)
		} else {
			logger.Warn("Login failed: account locked",
				zap.String("user_id", user.ID.String()),
				zap.String("username", req.Username),
				zap.Time("locked_until", *user.LockedUntil),
			)
			_ = s.LogAuthEvent(ctx, &user.ID, entity.EventTypeLoginFailed, req.IPAddress, req.UserAgent, entity.OutcomeFailure, "account locked")
			return nil, ErrAccountLocked
		}
	}

	if err := password.ComparePassword(user.Password, req.Password); err != nil {
		user.FailedLoginAttempts++

		var eventType entity.EventType
		var eventMessage string

		if user.FailedLoginAttempts >= maxAttempts {
			user.Status = entity.UserStatusLocked
			lockUntil := time.Now().Add(time.Duration(lockoutMinutes) * time.Minute)
			user.LockedUntil = &lockUntil
			eventType = entity.EventTypeAccountLocked
			eventMessage = "too many failed login attempts"

			logger.Warn("Account locked due to too many failed login attempts",
				zap.String("user_id", user.ID.String()),
				zap.String("username", req.Username),
				zap.Int("failed_attempts", user.FailedLoginAttempts),
				zap.Time("locked_until", lockUntil),
			)
		} else {
			eventType = entity.EventTypeLoginFailed
			eventMessage = "invalid password"

			logger.Warn("Login failed: invalid password",
				zap.String("user_id", user.ID.String()),
				zap.String("username", req.Username),
				zap.Int("failed_attempts", user.FailedLoginAttempts),
			)
		}

		txCtx := s.userRepo.NewTxContext(ctx)

		if err := s.userRepo.InTransaction(txCtx, func(txCtx context.Context) error {
			return s.userRepo.Update(txCtx, user)
		}); err != nil {
			return nil, err
		}

		if err := s.authEventRepo.InTransaction(txCtx, func(txCtx context.Context) error {
			return s.LogAuthEvent(txCtx, &user.ID, eventType, req.IPAddress, req.UserAgent, entity.OutcomeFailure, eventMessage)
		}); err != nil {
			return nil, err
		}

		if updateErr := s.userRepo.RunTransaction(txCtx); updateErr != nil {
			logger.Error("Failed to update user after failed login",
				zap.String("user_id", user.ID.String()),
				zap.Error(updateErr),
			)
			_ = s.LogAuthEvent(ctx, &user.ID, eventType, req.IPAddress, req.UserAgent, entity.OutcomeFailure, eventMessage)
		}

		return nil, ErrInvalidCredentials
	}

	user.FailedLoginAttempts = 0
	user.LockedUntil = nil
	now := time.Now()
	user.LastLoginAt = &now
	user.UpdatedAt = now

	txCtx := s.userRepo.NewTxContext(ctx)

	if err := s.userRepo.InTransaction(txCtx, func(txCtx context.Context) error {
		return s.userRepo.Update(txCtx, user)
	}); err != nil {
		return nil, err
	}

	if err := s.authEventRepo.InTransaction(txCtx, func(txCtx context.Context) error {
		return s.LogAuthEvent(txCtx, &user.ID, entity.EventTypeLogin, req.IPAddress, req.UserAgent, entity.OutcomeSuccess, "")
	}); err != nil {
		return nil, err
	}

	if err := s.userRepo.RunTransaction(txCtx); err != nil {
		logger.Error("Failed to update user after successful login",
			zap.String("user_id", user.ID.String()),
			zap.Error(err),
		)
		_ = s.LogAuthEvent(ctx, &user.ID, entity.EventTypeLoginFailed, req.IPAddress, req.UserAgent, entity.OutcomeFailure, "failed to update user record")
		return nil, err
	}

	token, expiresAt, err := jwt.GenerateToken(user.ID, user.TokenVersion, jwtSecret, jwtExpireHours)
	if err != nil {
		logger.Error("Failed to generate JWT token during login",
			zap.String("user_id", user.ID.String()),
			zap.String("username", req.Username),
			zap.Error(err),
		)
		_ = s.LogAuthEvent(ctx, &user.ID, entity.EventTypeLoginFailed, req.IPAddress, req.UserAgent, entity.OutcomeFailure, "token generation failed")
		return nil, err
	}

	logger.Info("User logged in successfully",
		zap.String("user_id", user.ID.String()),
		zap.String("username", req.Username),
	)

	return &LoginResponse{
		UserID:    user.ID,
		Token:     token,
		ExpiresAt: expiresAt,
	}, nil
}
