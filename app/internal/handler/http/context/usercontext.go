package context

import (
	stdcontext "context"
	"errors"

	"blink-backend/internal/entity"
)

const (
	UserIDContextKey       contextKey = "user_id"
	TokenVersionContextKey contextKey = "token_version"
)

var (
	ErrUserIDNotFound    = errors.New("user ID not found in context")
	ErrInvalidUserIDType = errors.New("invalid user ID type in context")

	ErrTokenVersionNotFound    = errors.New("token version not found in context")
	ErrInvalidTokenVersionType = errors.New("invalid token version type in context")
)

// GetUserID extracts entity.UserID from the context.
func GetUserID(ctx stdcontext.Context) (entity.UserID, error) {
	userIDVal := ctx.Value(UserIDContextKey)
	if userIDVal == nil {
		return entity.UserID{}, ErrUserIDNotFound
	}

	userID, ok := userIDVal.(entity.UserID)
	if !ok {
		return entity.UserID{}, ErrInvalidUserIDType
	}

	return userID, nil
}

// GetTokenVersion extracts token version from the context.
func GetTokenVersion(ctx stdcontext.Context) (int, error) {
	versionVal := ctx.Value(TokenVersionContextKey)
	if versionVal == nil {
		return 0, ErrTokenVersionNotFound
	}

	version, ok := versionVal.(int)
	if !ok {
		return 0, ErrInvalidTokenVersionType
	}

	return version, nil
}
