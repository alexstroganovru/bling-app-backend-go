package projectrepo

import (
	"context"
	"fmt"

	"blink-backend/internal/entity"
)

// ListData contains parameters for listing projects with pagination and filtering
type ListData struct {
	Limit  int
	Offset int
	SortBy string
	Order  string
}

// allowedSortColumns — whitelist of columns safe for ORDER BY.
var allowedSortColumns = map[string]bool{
	"created_at": true,
	"updated_at": true,
	"name":       true,
	"slug":       true,
}

// GetList retrieves projects for a workspace with pagination
func (r *Repository) GetList(ctx context.Context, data ListData) ([]*entity.Project, error) {
	data = validateListData(data)

	var projects []*entity.Project

	query := fmt.Sprintf(SQL_GET_LIST, data.SortBy, data.Order)

	conn := r.GetConn(ctx)
	err := conn.SelectContext(ctx, &projects, query, data.Limit, data.Offset)
	if err != nil {
		return nil, err
	}

	return projects, nil
}

// CountList returns the total number of projects for a workspace
func (r *Repository) CountList(ctx context.Context) (int, error) {
	conn := r.GetConn(ctx)
	var count int
	err := conn.GetContext(ctx, &count, SQL_COUNT_LIST)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// GetListByIDs retrieves multiple projects by their IDs (batch loading)
func (r *Repository) GetListByIDs(ctx context.Context, ids []entity.ProjectID) ([]*entity.Project, error) {
	var projects []*entity.Project

	if len(ids) == 0 {
		return projects, nil
	}

	conn := r.GetConn(ctx)
	err := conn.SelectContext(ctx, &projects, SQL_GET_LIST_BY_IDS, ids)
	if err != nil {
		return nil, err
	}

	return projects, nil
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
