package userrepo

import (
	"context"
	"database/sql"
	"errors"

	"blink-backend/internal/entity"
)

var (
	ErrUserNotFound = errors.New("user not found")
)

// FindByUsername retrieves a user by username
func (r *Repository) FindByUsername(ctx context.Context, username string) (*entity.User, error) {
	var user entity.User
	query := `
		SELECT id, username, password, status, token_version,
		       failed_login_attempts, locked_until, last_login_at, created_at, updated_at
		FROM users
		WHERE username = $1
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
