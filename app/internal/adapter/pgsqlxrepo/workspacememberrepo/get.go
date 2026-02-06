package workspacememberrepo

import (
	"context"
	"database/sql"
	"errors"

	"blink-backend/internal/entity"
)

// GetByID retrieves a workspace member by ID
func (r *Repository) GetByID(ctx context.Context, memberID entity.WorkspaceMemberID) (*entity.WorkspaceMember, error) {
	var member entity.WorkspaceMember

	conn := r.GetConn(ctx)
	err := conn.GetContext(ctx, &member, SQL_GET_BY_ID, memberID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrMemberNotFound
		}
		return nil, err
	}

	return &member, nil
}

// GetByWorkspaceAndUserID retrieves a member for a specific workspace and user
func (r *Repository) GetByWorkspaceAndUserID(ctx context.Context, workspaceID entity.WorkspaceID, userID entity.UserID) (*entity.WorkspaceMember, error) {
	var member entity.WorkspaceMember

	conn := r.GetConn(ctx)
	err := conn.GetContext(ctx, &member, SQL_GET_BY_WORKSPACE_AND_USER_ID, workspaceID, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrMemberNotFound
		}
		return nil, err
	}

	return &member, nil
}
