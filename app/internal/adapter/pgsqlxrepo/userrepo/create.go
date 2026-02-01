package userrepo

import (
	"context"
	"strings"
	"time"

	"blink-backend/internal/entity"
)

// CreateData contains the parameters for create user
type CreateData struct {
	Username string
	Password string
}

// Create inserts a new user into the database
func (r *Repository) Create(ctx context.Context, data CreateData) (*entity.User, error) {
	now := time.Now()
	user := entity.User{
		ID:                  entity.NewUserID(),
		Username:            data.Username,
		Password:            data.Password,
		Status:              entity.UserStatusActive,
		TokenVersion:        0,
		FailedLoginAttempts: 0,
		LockedUntil:         nil,
		LastLoginAt:         nil,
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	query := `
		INSERT INTO users (id, username, password, status, token_version, failed_login_attempts, created_at, updated_at)
		VALUES (:id, :username, :password, :status, :token_version, :failed_login_attempts, :created_at, :updated_at)
	`

	conn := r.GetConn(ctx)
	_, err := conn.NamedExecContext(ctx, query, user)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique constraint") {
			return nil, ErrUserAlreadyExists
		}
		return nil, err
	}

	return &user, nil
}
