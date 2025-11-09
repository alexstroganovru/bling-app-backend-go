package userrepo

import (
	"context"
	"errors"
	"strings"

	"blink-backend/internal/entity"
)

var (
	ErrUserAlreadyExists = errors.New("user already exists")
)

// Create inserts a new user into the database
func (r *Repository) Create(ctx context.Context, user *entity.User) error {
	query := `
		INSERT INTO users (id, username, password, status, token_version, failed_login_attempts, created_at, updated_at)
		VALUES (:id, :username, :password, :status, :token_version, :failed_login_attempts, :created_at, :updated_at)
	`

	conn := r.GetConn(ctx)
	_, err := conn.NamedExecContext(ctx, query, user)
	if err != nil {
		// Check for unique constraint violation (username already exists)
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique constraint") {
			return ErrUserAlreadyExists
		}
		return err
	}

	return nil
}
