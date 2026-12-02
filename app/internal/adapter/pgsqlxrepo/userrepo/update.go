package userrepo

import (
	"context"
	"strings"
	"time"

	"blink-backend/internal/entity"
)

// UpdateData contains the parameters for update user
type UpdateData struct {
	Username            string
	Status              entity.UserStatus
	TokenVersion        int
	FailedLoginAttempts int
	LockedUntil         *time.Time
	LastLoginAt         *time.Time
}

// Update updates an existing user in the database
func (r *Repository) Update(ctx context.Context, id entity.UserID, data UpdateData) error {
	var sqlData = map[string]interface{}{
		"id":                    id,
		"username":              data.Username,
		"status":                data.Status,
		"token_version":         data.TokenVersion,
		"failed_login_attempts": data.FailedLoginAttempts,
		"locked_until":          data.LockedUntil,
		"last_login_at":         data.LastLoginAt,
	}

	conn := r.GetConn(ctx)
	result, err := conn.NamedExecContext(ctx, SQL_UPDATE, sqlData)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") ||
			strings.Contains(err.Error(), "unique constraint") {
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
