package userrepo

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"

	"blink-backend/internal/entity"
)

// FindByID retrieves a user by ID
func (r *Repository) FindByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	var user entity.User
	query := `
		SELECT id, username, password, status, token_version,
		       failed_login_attempts, locked_until, last_login_at, created_at, updated_at
		FROM users
		WHERE id = $1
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
