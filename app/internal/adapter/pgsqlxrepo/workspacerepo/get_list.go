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
	var workspaces []*entity.Workspace

	data = validateListData(data)

	query := fmt.Sprintf(SQL_GET_LIST, data.SortBy, data.Order)

	conn := r.GetConn(ctx)
	err := conn.SelectContext(ctx, &workspaces, query, data.Limit, data.Offset)
	if err != nil {
		return nil, err
	}

	return workspaces, nil
}

// CountList returns the total number of records (useful for pagination)
func (r *Repository) CountList(ctx context.Context) (int, error) {
	var count int

	conn := r.GetConn(ctx)
	err := conn.GetContext(ctx, &count, SQL_COUNT_LIST)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// GetListByIDs retrieves multiple workspaces by their IDs (batch loading)
func (r *Repository) GetListByIDs(ctx context.Context, ids []entity.WorkspaceID) ([]*entity.Workspace, error) {
	var workspaces []*entity.Workspace

	if len(ids) == 0 {
		return workspaces, nil
	}

	conn := r.GetConn(ctx)
	err := conn.SelectContext(ctx, &workspaces, SQL_GET_LIST_BY_IDS, ids)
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
