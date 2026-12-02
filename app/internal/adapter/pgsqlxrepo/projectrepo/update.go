package projectrepo

import (
	"context"
	"strings"

	"blink-backend/internal/entity"
)

// UpdateData contains the parameters for updating a project
type UpdateData struct {
	Name   string
	Slug   string
	Status entity.ProjectStatus
}

// Update modifies an existing project in the database
func (r *Repository) Update(ctx context.Context, id entity.ProjectID, data UpdateData) error {
	var sqlData = map[string]interface{}{
		"id":     id,
		"name":   data.Name,
		"slug":   data.Slug,
		"status": data.Status,
	}

	conn := r.GetConn(ctx)
	result, err := conn.NamedExecContext(ctx, SQL_UPDATE, sqlData)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") ||
			strings.Contains(err.Error(), "unique constraint") {
			return ErrProjectAlreadyExists
		}
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrProjectNotFound
	}

	return nil
}
