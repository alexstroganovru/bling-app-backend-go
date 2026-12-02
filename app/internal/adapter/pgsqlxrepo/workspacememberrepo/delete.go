package workspacememberrepo

import (
	"context"

	"blink-backend/internal/entity"
)

// Delete removes a record from the database (hard delete)
func (r *Repository) Delete(ctx context.Context, id entity.WorkspaceMemberID) error {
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
		return ErrMemberNotFound
	}

	return nil
}
