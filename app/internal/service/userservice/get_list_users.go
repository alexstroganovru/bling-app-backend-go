package userservice

import (
	"context"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/adapter/pgsqlxrepo/userrepo"
)

// GetListUsersInput contains parameters for listing users
type GetListUsersInput struct {
	Limit  int
	Offset int
}

// GetListUsers retrieves a paginated list of users
func (s *Service) GetListUsers(ctx context.Context, input GetListUsersInput) ([]*entity.User, int, error) {
	userList, err := s.repository.GetList(ctx, newGetListData(input))
	if err != nil {
		s.logger.Error("Failed to list users",
			zap.Int("limit", input.Limit),
			zap.Int("offset", input.Offset),
			zap.Error(err),
		)
		return []*entity.User{}, 0, ErrUserFailedToList
	}

	total, err := s.repository.CountList(ctx)
	if err != nil {
		s.logger.Error("Get List User failed: Failed to count users", zap.Error(err))
		return []*entity.User{}, 0, ErrUserFailedToCount
	}

	return userList, total, nil
}

func newGetListData(input GetListUsersInput) userrepo.ListData {
	return userrepo.ListData{
		Limit:  input.Limit,
		Offset: input.Offset,
	}
}
