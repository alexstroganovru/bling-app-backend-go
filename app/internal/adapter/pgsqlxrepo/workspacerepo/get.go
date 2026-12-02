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

	conn := r.GetConn(ctx)
	err := conn.GetContext(ctx, &workspace, SQL_GET_BY_ID, id)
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

	conn := r.GetConn(ctx)
	err := conn.GetContext(ctx, &workspace, SQL_GET_BY_SLUG, slug)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrWorkspaceNotFound
		}
		return nil, err
	}

	return &workspace, nil
}
