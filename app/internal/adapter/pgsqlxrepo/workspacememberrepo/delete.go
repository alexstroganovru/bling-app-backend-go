package workspacememberrepo

import (
	"context"

	"blink-backend/internal/entity"
)

// Delete removes a record from the database (hard delete)
func (r *Repository) Delete(ctx context.Context, id entity.WorkspaceMemberID) error {
	query := `DELETE FROM workspace_memberships WHERE id = $1`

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
		return ErrMemberNotFound
	}

	return nil
}
