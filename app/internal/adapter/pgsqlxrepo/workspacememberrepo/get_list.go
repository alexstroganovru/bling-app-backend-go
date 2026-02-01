package workspacememberrepo

import (
	"context"

	"blink-backend/internal/entity"
)

// GetListByUser retrieves all members for a specific user
func (r *Repository) GetListByUser(ctx context.Context, userID entity.UserID) ([]*entity.WorkspaceMember, error) {
	var members []*entity.WorkspaceMember

	query := `
		SELECT id, workspace_id, user_id, role, status, created_at, updated_at
		FROM workspace_memberships
		WHERE user_id = $1 AND status != $2 AND deleted_at IS NULL
		ORDER BY created_at DESC
	`

	conn := r.GetConn(ctx)
	err := conn.SelectContext(ctx, &members, query, userID, entity.WorkspaceMemberStatusStop)
	if err != nil {
		return nil, err
	}

	return members, nil
}

// GetListByWorkspace retrieves all memberships for a specific workspace
func (r *Repository) GetListByWorkspace(ctx context.Context, workspaceID entity.WorkspaceID) ([]*entity.WorkspaceMember, error) {
	var members []*entity.WorkspaceMember

	query := `
		SELECT id, workspace_id, user_id, role, status, created_at, updated_at
		FROM workspace_memberships
		WHERE workspace_id = $1 AND deleted_at IS NULL
		ORDER BY created_at ASC
	`

	conn := r.GetConn(ctx)
	err := conn.SelectContext(ctx, &members, query, workspaceID)
	if err != nil {
		return nil, err
	}

	return members, nil
}
