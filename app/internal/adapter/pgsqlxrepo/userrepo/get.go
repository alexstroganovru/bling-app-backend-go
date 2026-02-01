package userrepo

import (
	"context"
	"database/sql"
	"errors"

	"blink-backend/internal/entity"
)

// GetByID retrieves a user by ID
func (r *Repository) GetByID(ctx context.Context, id entity.UserID) (*entity.User, error) {
	var user entity.User

	query := `
		SELECT id, username, password, status, token_version,
		       failed_login_attempts, locked_until, 
		       last_login_at, created_at, updated_at
		FROM users
		WHERE id = $1 AND deleted_at IS NULL
	`

	conn := r.GetConn(ctx)
	err := conn.GetContext(ctx, &user, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil
}

// GetByUsername retrieves a user by username
func (r *Repository) GetByUsername(ctx context.Context, username string) (*entity.User, error) {
	var user entity.User

	query := `
		SELECT id, username, password, status, token_version,
		       failed_login_attempts, locked_until, 
		       last_login_at, created_at, updated_at
		FROM users
		WHERE username = $1 AND deleted_at IS NULL
	`

	conn := r.GetConn(ctx)
	err := conn.GetContext(ctx, &user, query, username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil
}
