package workspacerepo

import (
	"context"

	"blink-backend/internal/entity"
)

// Delete removes a record from the database (hard delete)
func (r *Repository) Delete(ctx context.Context, id entity.WorkspaceID) error {
	query := `DELETE FROM workspaces WHERE id = $1 AND deleted_at IS NULL`

	conn := r.GetConn(ctx)
	result, err := conn.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrWorkspaceNotFound
	}

	return nil
}

// SoftDelete marks a record as deleted without removing it (soft delete pattern)
func (r *Repository) SoftDelete(ctx context.Context, id entity.WorkspaceID) error {
	query := `
		UPDATE workspaces SET deleted_at = NOW(), updated_at = NOW() 
		WHERE id = $1 AND deleted_at IS NULL
	`

	conn := r.GetConn(ctx)
	result, err := conn.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrWorkspaceNotFound
	}

	return nil
}
