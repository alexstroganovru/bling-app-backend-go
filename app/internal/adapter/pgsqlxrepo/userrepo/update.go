package userrepo

import (
	"context"

	"blink-backend/internal/entity"
)

// Update updates an existing user in the database
func (r *Repository) Update(ctx context.Context, user *entity.User) error {
	query := `
		UPDATE users
		SET username = :username,
		    password = :password,
		    status = :status,
		    token_version = :token_version,
		    failed_login_attempts = :failed_login_attempts,
		    locked_until = :locked_until,
		    last_login_at = :last_login_at,
		    updated_at = NOW()
		WHERE id = :id
	`

	conn := r.GetConn(ctx)
	result, err := conn.NamedExecContext(ctx, query, user)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrUserNotFound
	}

	return nil
}
