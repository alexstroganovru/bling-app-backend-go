package projectrepo

import (
	"context"
	"database/sql"
	"errors"

	"blink-backend/internal/entity"
)

// GetByID retrieves a project by ID
func (r *Repository) GetByID(ctx context.Context, id entity.ProjectID) (*entity.Project, error) {
	var project entity.Project

	conn := r.GetConn(ctx)
	err := conn.GetContext(ctx, &project, SQL_GET_BY_ID, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}

	return &project, nil
}

// GetBySlug retrieves a workspace by slug
func (r *Repository) GetBySlug(ctx context.Context, slug string) (*entity.Project, error) {
	var project entity.Project

	conn := r.GetConn(ctx)
	err := conn.GetContext(ctx, &project, SQL_GET_BY_SLUG, slug)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}

	return &project, nil
}
