package userrepo

import (
	"context"

	"blink-backend/internal/entity"
)

// Delete removes a record from the database (hard delete)
func (r *Repository) Delete(ctx context.Context, id entity.UserID) error {
	conn := r.GetConn(ctx)
	result, err := conn.ExecContext(ctx, SQL_DELETE, id)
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

// SoftDelete marks a record as deleted without removing it (soft delete pattern)
func (r *Repository) SoftDelete(ctx context.Context, id entity.UserID) error {
	conn := r.GetConn(ctx)
	result, err := conn.NamedExecContext(ctx, SQL_SOFT_DELETE, id)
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
