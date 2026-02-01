package workspacerepo

import (
	"context"
	"fmt"

	"blink-backend/internal/entity"
)

// ListData contains parameters for listing records with pagination and filtering
type ListData struct {
	Limit  int    // Number of records to return
	Offset int    // Number of records to skip
	SortBy string // Field to sort by (e.g., "created_at", "name")
	Order  string // Sort order: "ASC" or "DESC"
}

// allowedSortColumns — whitelist of columns safe for ORDER BY.
var allowedSortColumns = map[string]bool{
	"created_at": true,
	"updated_at": true,
	"name":       true,
}

// GetList retrieves all records with pagination
func (r *Repository) GetList(ctx context.Context, data ListData) ([]*entity.Workspace, error) {
	data = validateListData(data)

	var workspaces []*entity.Workspace

	// SortBy and Order are validated above — safe for string interpolation.
	// PostgreSQL does not allow positional parameters ($N) for column names or sort direction.
	query := fmt.Sprintf(`
        SELECT id, name, slug, status, created_at, updated_at
        FROM workspaces
        WHERE deleted_at IS NULL
        ORDER BY %s %s
        LIMIT $1 OFFSET $2`, data.SortBy, data.Order)

	conn := r.GetConn(ctx)
	err := conn.SelectContext(ctx, &workspaces, query, data.Limit, data.Offset)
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

// validateListData validates and normalizes pagination parameters.
func validateListData(data ListData) ListData {
	if data.Limit <= 0 || data.Limit > 100 {
		data.Limit = 50
	}
	if data.Offset < 0 {
		data.Offset = 0
	}
	if !allowedSortColumns[data.SortBy] {
		data.SortBy = "created_at"
	}
	if data.Order != "ASC" && data.Order != "DESC" {
		data.Order = "DESC"
	}
	return data
}
