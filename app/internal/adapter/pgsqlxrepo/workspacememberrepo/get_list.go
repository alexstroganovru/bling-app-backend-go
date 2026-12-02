package workspacememberrepo

import (
	"context"

	"blink-backend/internal/entity"
)

// GetListByUser retrieves all members for a specific user
func (r *Repository) GetListByUser(ctx context.Context, userID entity.UserID) ([]*entity.WorkspaceMember, error) {
	var members []*entity.WorkspaceMember

	conn := r.GetConn(ctx)
	err := conn.SelectContext(ctx, &members, SQL_GET_LIST_BY_USER_ID, userID, entity.WorkspaceMemberStatusStop)
	if err != nil {
		return nil, err
	}

	return members, nil
}

// GetListByWorkspace retrieves all memberships for a specific workspace
func (r *Repository) GetListByWorkspace(ctx context.Context, workspaceID entity.WorkspaceID) ([]*entity.WorkspaceMember, error) {
	var members []*entity.WorkspaceMember

	conn := r.GetConn(ctx)
	err := conn.SelectContext(ctx, &members, SQL_GET_LIST_BY_WORKSPACE_ID, workspaceID)
	if err != nil {
		return nil, err
	}

	return members, nil
}
