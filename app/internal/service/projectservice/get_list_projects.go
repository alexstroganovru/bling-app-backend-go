package projectservice

import (
	"context"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/adapter/pgsqlxrepo/projectrepo"
)

// GetListProjectsInput contains parameters for listing projects
type GetListProjectsInput struct {
	Limit  int
	Offset int
}

// GetListProjects retrieves a paginated list of projects
func (s *Service) GetListProjects(ctx context.Context, input GetListProjectsInput) ([]*entity.Project, int, error) {
	projects, err := s.repository.GetList(ctx, newGetListData(input))
	if err != nil {
		s.logger.Error("Failed to list projects",
			zap.Int("limit", input.Limit),
			zap.Int("offset", input.Offset),
			zap.Error(err),
		)
		return []*entity.Project{}, 0, ErrProjectFailedToList
	}

	total, err := s.repository.CountList(ctx)
	if err != nil {
		s.logger.Error("Get List Projects failed: Failed to count projects", zap.Error(err))
		return []*entity.Project{}, 0, ErrProjectFailedToCount
	}

	return projects, total, nil
}

// GetListProjectsByIDs retrieves a list of projects by their IDs
func (s *Service) GetListProjectsByIDs(ctx context.Context, ids []entity.ProjectID) ([]*entity.Project, error) {
	projects, err := s.repository.GetListByIDs(ctx, ids)
	if err != nil {
		s.logger.Error("Failed to get list of projects by IDs",
			zap.Any("project_ids", ids),
			zap.Error(err),
		)
		return nil, ErrProjectFailedToList
	}

	return projects, nil
}

func newGetListData(input GetListProjectsInput) projectrepo.ListData {
	return projectrepo.ListData{
		Limit:  input.Limit,
		Offset: input.Offset,
	}
}
