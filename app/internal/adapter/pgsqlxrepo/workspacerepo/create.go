package workspacerepo

import (
	"context"
	"strings"
	"time"

	"blink-backend/internal/entity"
)

// CreateData contains the parameters for create workspace
type CreateData struct {
	Name string
	Slug string
}

// Create inserts a new workspace into the database
func (r *Repository) Create(ctx context.Context, data CreateData) (*entity.Workspace, error) {
	now := time.Now()
	workspace := entity.Workspace{
		ID:        entity.NewWorkspaceID(),
		Name:      data.Name,
		Slug:      data.Slug,
		Status:    entity.WorkspaceStatusActive,
		CreatedAt: now,
		UpdatedAt: now,
	}

	query := `
		INSERT INTO workspaces (id, name, slug, status, created_at, updated_at)
		VALUES (:id, :name, :slug, :status, :created_at, :updated_at)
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
