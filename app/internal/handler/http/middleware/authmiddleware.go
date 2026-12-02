package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"blink-backend/pkg/httputil"
	"blink-backend/pkg/jwt"

	"blink-backend/internal/config"
	"blink-backend/internal/entity"

	httpctx "blink-backend/internal/handler/http/context"
)

var (
	ErrMissingAuthorizationToken = errors.New("missing authorization token")
	ErrInvalidAuthorizationToken = errors.New("invalid authorization token")

	ErrTokenExpired          = errors.New("token expired")
	ErrTokenInvalid          = errors.New("token invalid")
	ErrInvalidTokenClaims    = errors.New("invalid token claims")
	ErrTokenValidationFailed = errors.New("token validation failed")
)

type UserService interface {
	GetUserByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
}

type AuthMiddleware struct {
	service UserService
	config  config.Config
	logger  *zap.Logger
}

func NewAuthMiddleware(service UserService, config config.Config, logger *zap.Logger) *AuthMiddleware {
	return &AuthMiddleware{service, config, logger}
}

// ValidateToken is the middleware function that validates JWT tokens
func (m *AuthMiddleware) ValidateToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			m.logger.Warn("Missing Authorization header")
			_ = httputil.RespondError(w, http.StatusUnauthorized, ErrMissingAuthorizationToken)
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			m.logger.Warn("Invalid Authorization header format", zap.String("header", authHeader))
			_ = httputil.RespondError(w, http.StatusUnauthorized, ErrInvalidAuthorizationToken)
			return
		}

		tokenString := parts[1]

		claims, err := jwt.ValidateToken(tokenString, m.config.JWT.Secret)
		if err != nil {
			switch {
			case errors.Is(err, jwt.ErrExpiredToken):
				m.logger.Warn("Token expired", zap.String("token_substring", tokenString[:10]+"..."))
				_ = httputil.RespondError(w, http.StatusUnauthorized, ErrTokenExpired)
			case errors.Is(err, jwt.ErrInvalidToken):
				m.logger.Warn("Invalid token", zap.String("token_substring", tokenString[:10]+"..."))
				_ = httputil.RespondError(w, http.StatusUnauthorized, ErrTokenInvalid)
			case errors.Is(err, jwt.ErrInvalidClaims):
				m.logger.Warn("Invalid token claims", zap.String("token_substring", tokenString[:10]+"..."))
				_ = httputil.RespondError(w, http.StatusUnauthorized, ErrInvalidTokenClaims)
			default:
				m.logger.Error("Token validation error", zap.Error(err))
				_ = httputil.RespondError(w, http.StatusUnauthorized, ErrTokenValidationFailed)
			}
			return
		}

		user, err := m.service.GetUserByID(r.Context(), claims.UserID)
		if err != nil {
			m.logger.Warn("User not found for token",
				zap.String("user_id", claims.UserID.String()),
				zap.Error(err),
			)
			_ = httputil.RespondError(w, http.StatusUnauthorized, ErrTokenInvalid)
			return
		}

		if claims.TokenVersion != user.TokenVersion {
			m.logger.Warn("Token version mismatch (token revoked)",
				zap.String("user_id", user.ID.String()),
				zap.Int("claim_version", claims.TokenVersion),
				zap.Int("user_version", user.TokenVersion),
			)
			_ = httputil.RespondError(w, http.StatusUnauthorized, ErrTokenInvalid)
			return
		}

		if user.Status != entity.UserStatusActive {
			m.logger.Warn("User account is not active",
				zap.String("user_id", user.ID.String()),
				zap.String("status", string(user.Status)),
			)
			_ = httputil.RespondError(w, http.StatusUnauthorized, ErrTokenInvalid)
			return
		}

		ctx := r.Context()
		ctx = context.WithValue(ctx, httpctx.UserIDContextKey, claims.UserID)
		ctx = context.WithValue(ctx, httpctx.TokenVersionContextKey, claims.TokenVersion)

		m.logger.Info("Token validated successfully", zap.String("user_id", claims.UserID.String()))

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
