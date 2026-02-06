package userrepo

import (
	"context"
	"database/sql"
	"errors"

	"blink-backend/internal/entity"
)

// GetByID retrieves a user by ID
func (r *Repository) GetByID(ctx context.Context, id entity.UserID) (*entity.User, error) {
	var user entity.User

	conn := r.GetConn(ctx)
	err := conn.GetContext(ctx, &user, SQL_GET_BY_ID, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil
}

// GetByUsername retrieves a user by username
func (r *Repository) GetByUsername(ctx context.Context, username string) (*entity.User, error) {
	var user entity.User

	conn := r.GetConn(ctx)
	err := conn.GetContext(ctx, &user, SQL_GET_BY_USERNAME, username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil
}
