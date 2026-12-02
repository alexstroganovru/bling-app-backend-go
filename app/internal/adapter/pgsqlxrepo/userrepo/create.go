package userrepo

import (
	"context"
	"strings"

	"blink-backend/internal/entity"
)

// CreateData contains the parameters for create user
type CreateData struct {
	Username string
	Password string
}

// Create inserts a new user into the database
func (r *Repository) Create(ctx context.Context, data CreateData) (*entity.User, error) {
	user := entity.User{
		ID:                  entity.NewUserID(),
		Username:            data.Username,
		Password:            data.Password,
		Status:              entity.UserStatusActive,
		TokenVersion:        0,
		FailedLoginAttempts: 0,
		LockedUntil:         nil,
		LastLoginAt:         nil,
	}

	conn := r.GetConn(ctx)
	_, err := conn.NamedExecContext(ctx, SQL_CREATE, user)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") ||
			strings.Contains(err.Error(), "unique constraint") {
			return nil, ErrUserAlreadyExists
		}
		return nil, err
	}

	return &user, nil
}
