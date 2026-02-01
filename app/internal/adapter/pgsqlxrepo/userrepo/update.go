package userrepo

import (
	"context"
	"strings"
	"time"

	"blink-backend/internal/entity"
)

// UpdateData contains the parameters for update user
type UpdateData struct {
	ID                  entity.UserID
	Username            string
	Status              entity.UserStatus
	TokenVersion        int
	FailedLoginAttempts int
	LockedUntil         *time.Time
	LastLoginAt         *time.Time
}

// Update updates an existing user in the database
func (r *Repository) Update(ctx context.Context, data UpdateData) error {
	query := `
		UPDATE users
		SET username = :username,
		    status = :status,
		    token_version = :token_version,
		    failed_login_attempts = :failed_login_attempts,
		    locked_until = :locked_until,
		    last_login_at = :last_login_at
		WHERE id = :id AND deleted_at IS NULL
	`

	conn := r.GetConn(ctx)
	result, err := conn.NamedExecContext(ctx, query, map[string]interface{}{
		"id":                    data.ID,
		"username":              data.Username,
		"status":                data.Status,
		"token_version":         data.TokenVersion,
		"failed_login_attempts": data.FailedLoginAttempts,
		"locked_until":          data.LockedUntil,
		"last_login_at":         data.LastLoginAt,
	})
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique constraint") {
			return ErrUserAlreadyExists
		}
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
