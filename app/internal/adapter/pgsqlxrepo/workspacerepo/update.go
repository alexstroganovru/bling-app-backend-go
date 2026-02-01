package workspacerepo

import (
	"context"
	"strings"

	"blink-backend/internal/entity"
)

// UpdateData contains the parameters for update workspace
type UpdateData struct {
	ID     entity.WorkspaceID
	Name   string
	Slug   string
	Status entity.WorkspaceStatus
}

// Update modifies an existing workspace in the database
func (r *Repository) Update(ctx context.Context, data UpdateData) error {
	query := `
		UPDATE workspaces
		SET name = :name, slug = :slug, status = :status
		WHERE id = :id AND deleted_at IS NULL
	`

	conn := r.GetConn(ctx)
	result, err := conn.NamedExecContext(ctx, query, map[string]interface{}{
		"id":     data.ID,
		"name":   data.Name,
		"slug":   data.Slug,
		"status": data.Status,
	})
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique constraint") {
			return ErrWorkspaceAlreadyExists
		}
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrWorkspaceNotFound
	}

	return nil
}
