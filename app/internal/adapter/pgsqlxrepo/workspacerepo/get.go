package workspacerepo

import (
	"context"
	"database/sql"
	"errors"

	"blink-backend/internal/entity"
)

// GetByID retrieves a workspace by ID
func (r *Repository) GetByID(ctx context.Context, id entity.WorkspaceID) (*entity.Workspace, error) {
	var workspace entity.Workspace
	query := `
		SELECT id, name, slug, status, created_at, updated_at
		FROM workspaces
		WHERE id = $1 AND deleted_at IS NULL
	`

	conn := r.GetConn(ctx)
	err := conn.GetContext(ctx, &workspace, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrWorkspaceNotFound
		}
		return nil, err
	}

	return &workspace, nil
}

// GetBySlug retrieves a workspace by slug
func (r *Repository) GetBySlug(ctx context.Context, slug string) (*entity.Workspace, error) {
	var workspace entity.Workspace
	query := `
		SELECT id, name, slug, status, created_at, updated_at
		FROM workspaces
		WHERE slug = $1 AND deleted_at IS NULL
	`

	conn := r.GetConn(ctx)
	err := conn.GetContext(ctx, &workspace, query, slug)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrWorkspaceNotFound
		}
		return nil, err
	}

	return &workspace, nil
}
