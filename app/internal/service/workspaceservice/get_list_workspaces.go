package workspaceservice

import (
	"context"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/adapter/pgsqlxrepo/workspacerepo"
)

// GetListWorkspacesInput contains parameters for listing workspaces
type GetListWorkspacesInput struct {
	Limit  int
	Offset int
}

// GetListWorkspaces retrieves a paginated list of workspaces
func (s *Service) GetListWorkspaces(ctx context.Context, input GetListWorkspacesInput) ([]*entity.Workspace, int, error) {
	workspaces, err := s.repository.GetList(ctx, newGetListData(input))
	if err != nil {
		s.logger.Error("Failed to list workspaces",
			zap.Int("limit", input.Limit),
			zap.Int("offset", input.Offset),
			zap.Error(err),
		)
		return []*entity.Workspace{}, 0, ErrWorkspaceFailedToList
	}

	total, err := s.repository.CountList(ctx)
	if err != nil {
		s.logger.Error("Get List Workspaces failed: Failed to count workspaces", zap.Error(err))
		return []*entity.Workspace{}, 0, ErrWorkspaceFailedToCount
	}

	return workspaces, total, nil
}

// GetListWorkspacesByIDs retrieves a list of workspaces by their IDs
func (s *Service) GetListWorkspacesByIDs(ctx context.Context, ids []entity.WorkspaceID) ([]*entity.Workspace, error) {
	workspaces, err := s.repository.GetListByIDs(ctx, ids)
	if err != nil {
		s.logger.Error("Failed to get list of workspaces by IDs",
			zap.Any("workspace_ids", ids),
			zap.Error(err),
		)
		return nil, ErrWorkspaceFailedToList
	}

	return workspaces, nil
}

func newGetListData(input GetListWorkspacesInput) workspacerepo.ListData {
	return workspacerepo.ListData{
		Limit:  input.Limit,
		Offset: input.Offset,
	}
}
