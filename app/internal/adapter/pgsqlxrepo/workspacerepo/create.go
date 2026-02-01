package workspacerepo

import (
	"context"
	"strings"

	"blink-backend/internal/entity"
)

// CreateData contains the parameters for create workspace
type CreateData struct {
	Name string
	Slug string
}

// Create inserts a new workspace into the database
func (r *Repository) Create(ctx context.Context, data CreateData) (*entity.Workspace, error) {
	workspace := entity.Workspace{
		ID:     entity.NewWorkspaceID(),
		Name:   data.Name,
		Slug:   data.Slug,
		Status: entity.WorkspaceStatusActive,
	}

	query := `
		INSERT INTO workspaces (id, name, slug, status, created_at, updated_at)
		VALUES (:id, :name, :slug, :status, NOW(), NOW())
	`

	conn := r.GetConn(ctx)
	_, err := conn.NamedExecContext(ctx, query, workspace)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique constraint") {
			return nil, ErrWorkspaceAlreadyExists
		}
		return nil, err
	}

	return &workspace, nil
}
