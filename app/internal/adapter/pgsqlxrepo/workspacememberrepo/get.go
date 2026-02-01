package workspacememberrepo

import (
	"context"
	"database/sql"
	"errors"

	"blink-backend/internal/entity"
)

// GetByWorkspaceAndUserID retrieves a member for a specific workspace and user
func (r *Repository) GetByWorkspaceAndUserID(ctx context.Context, workspaceID entity.WorkspaceID, userID entity.UserID) (*entity.WorkspaceMember, error) {
	var member entity.WorkspaceMember

	query := `
		SELECT id, workspace_id, user_id, role, status, created_at, updated_at
		FROM workspace_memberships
		WHERE workspace_id = $1 AND user_id = $2 AND deleted_at IS NULL
	`

	conn := r.GetConn(ctx)
	err := conn.GetContext(ctx, &member, query, workspaceID, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrMemberNotFound
		}
		return nil, err
	}

	return &member, nil
}
