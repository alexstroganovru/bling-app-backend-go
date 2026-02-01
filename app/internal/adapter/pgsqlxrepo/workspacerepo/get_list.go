package workspacerepo

import (
	"context"

	"blink-backend/internal/entity"
)

// ListData contains parameters for listing records with pagination and filtering
type ListData struct {
	Limit  int    // Number of records to return
	Offset int    // Number of records to skip
	SortBy string // Field to sort by (e.g., "created_at", "username")
	Order  string // Sort order: "ASC" or "DESC"
}

// GetList retrieves all records with pagination
func (r *Repository) GetList(ctx context.Context, data ListData) ([]*entity.Workspace, error) {
	var workspaces []*entity.Workspace

	query := `
        SELECT id, name, slug, status, created_at, updated_at
        FROM workspaces
        WHERE deleted_at IS NULL
        ORDER BY $3 $4
        LIMIT $1 OFFSET $2
    `

	data = updateListData(data)

	conn := r.GetConn(ctx)
	err := conn.SelectContext(ctx, &workspaces, query, data.Limit, data.Offset, data.SortBy, data.Order)
	if err != nil {
		return nil, err
	}

	return workspaces, nil
}

// CountList returns the total number of records (useful for pagination)
func (r *Repository) CountList(ctx context.Context) (int, error) {
	query := `SELECT COUNT(*) FROM workspaces WHERE deleted_at IS NULL`

	conn := r.GetConn(ctx)
	var count int
	err := conn.GetContext(ctx, &count, query)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// GetListByIDs retrieves multiple workspaces by their IDs (batch loading)
func (r *Repository) GetListByIDs(ctx context.Context, ids []entity.WorkspaceID) ([]*entity.Workspace, error) {
	if len(ids) == 0 {
		return []*entity.Workspace{}, nil
	}

	var workspaces []*entity.Workspace
	query := `
		SELECT id, name, slug, status, created_at, updated_at
		FROM workspaces
		WHERE id = ANY($1) AND deleted_at IS NULL
	`

	conn := r.GetConn(ctx)
	err := conn.SelectContext(ctx, &workspaces, query, ids)
	if err != nil {
		return nil, err
	}

	return workspaces, nil
}

func updateListData(data ListData) ListData {
	if data.Limit == 0 {
		data.Limit = 50 // Default page size
	}
	if data.Offset < 0 {
		data.Offset = 0
	}
	if data.SortBy == "" {
		data.SortBy = "created_at"
	}
	if data.Order == "" {
		data.Order = "DESC"
	}

	return data
}
