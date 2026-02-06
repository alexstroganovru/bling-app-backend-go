package workspacememberrepo

import (
	"context"

	"blink-backend/internal/entity"
)

// UpdateData contains the parameters for update workspace member
type UpdateData struct {
	ID     entity.WorkspaceMemberID
	Role   entity.WorkspaceMemberRole
	Status entity.WorkspaceMemberStatus
}

// Update modifies an existing workspace member in the database
func (r *Repository) Update(ctx context.Context, id entity.WorkspaceMemberID, data UpdateData) error {
	var sqlData = map[string]interface{}{
		"id":     id,
		"role":   data.Role,
		"status": data.Status,
	}

	conn := r.GetConn(ctx)
	result, err := conn.NamedExecContext(ctx, SQL_UPDATE, sqlData)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrMemberNotFound
	}

	return nil
}
