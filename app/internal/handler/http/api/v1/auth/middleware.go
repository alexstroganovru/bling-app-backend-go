package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"blink-backend/internal/config"
	"blink-backend/internal/entity"
	"blink-backend/pkg/jwt"
)

type contextKey string

const (
	UserIDContextKey       contextKey = "user_id"
	TokenVersionContextKey contextKey = "token_version"
)

type UserRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
}

type Middleware struct {
	userRepo UserRepository
	config   config.Config
	logger   *zap.Logger
}

func NewAuthMiddleware(userRepo UserRepository, cfg config.Config, logger *zap.Logger) *Middleware {
	return &Middleware{
		userRepo: userRepo,
		config:   cfg,
		logger:   logger,
	}
}

// ValidateToken is the middleware function that validates JWT tokens
func (m *Middleware) ValidateToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			m.logger.Warn("Missing Authorization header")
			m.respondError(w, http.StatusUnauthorized, "Missing authorization token")
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			m.logger.Warn("Invalid Authorization header format", zap.String("header", authHeader))
			m.respondError(w, http.StatusUnauthorized, "Invalid authorization header format")
			return
		}

		tokenString := parts[1]

		claims, err := jwt.ValidateToken(tokenString, m.config.JWT.Secret)
		if err != nil {
			switch err {
			case jwt.ErrExpiredToken:
				m.logger.Warn("Token expired", zap.String("token_substring", tokenString[:10]+"..."))
				m.respondError(w, http.StatusUnauthorized, "Token has expired")
			case jwt.ErrInvalidToken:
				m.logger.Warn("Invalid token", zap.String("token_substring", tokenString[:10]+"..."))
				m.respondError(w, http.StatusUnauthorized, "Invalid token")
			case jwt.ErrInvalidClaims:
				m.logger.Warn("Invalid token claims", zap.String("token_substring", tokenString[:10]+"..."))
				m.respondError(w, http.StatusUnauthorized, "Invalid token claims")
			default:
				m.logger.Error("Token validation error", zap.Error(err))
				m.respondError(w, http.StatusUnauthorized, "Token validation failed")
			}
			return
		}

		user, err := m.userRepo.FindByID(r.Context(), claims.UserID)
		if err != nil {
			m.logger.Warn("User not found for token",
				zap.String("user_id", claims.UserID.String()),
				zap.Error(err),
			)
			m.respondError(w, http.StatusUnauthorized, "Invalid token: user not found")
			return
		}

		if claims.TokenVersion != user.TokenVersion {
			m.logger.Warn("Token version mismatch (token revoked)",
				zap.String("user_id", user.ID.String()),
				zap.Int("claim_version", claims.TokenVersion),
				zap.Int("user_version", user.TokenVersion),
			)
			m.respondError(w, http.StatusUnauthorized, "Token is no longer valid")
			return
		}

		if user.Status != entity.UserStatusActive {
			m.logger.Warn("User account is not active",
				zap.String("user_id", user.ID.String()),
				zap.String("status", string(user.Status)),
			)

			m.respondError(w, http.StatusUnauthorized, "Invalid token")
			return
		}

		ctx := r.Context()
		ctx = context.WithValue(ctx, UserIDContextKey, claims.UserID)
		ctx = context.WithValue(ctx, TokenVersionContextKey, claims.TokenVersion)

		m.logger.Info("Token validated successfully",
			zap.String("user_id", claims.UserID.String()),
		)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// respondError sends a JSON error response
func (m *Middleware) respondError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	response := map[string]string{
		"error": message,
	}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		m.logger.Error("Failed to encode error response", zap.Error(err))
	}
}
