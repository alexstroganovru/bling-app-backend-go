package workspacememberrepo

import (
	"context"
	"strings"
	"time"

	"blink-backend/internal/entity"
)

// CreateData contains the parameters for create workspace member
type CreateData struct {
	WorkspaceID entity.WorkspaceID
	UserID      entity.UserID
	Role        entity.WorkspaceMemberRole
	Status      entity.WorkspaceMemberStatus
}

// Create inserts a new workspace member into the database
func (r *Repository) Create(ctx context.Context, data CreateData) (*entity.WorkspaceMember, error) {
	now := time.Now()
	member := &entity.WorkspaceMember{
		ID:          entity.NewWorkspaceMemberID(),
		WorkspaceID: data.WorkspaceID,
		UserID:      data.UserID,
		Role:        data.Role,
		Status:      data.Status,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	query := `
		INSERT INTO workspace_memberships (id, workspace_id, user_id, role, status, created_at, updated_at)
		VALUES (:id, :workspace_id, :user_id, :role, :status, :created_at, :updated_at)
	`

	conn := r.GetConn(ctx)
	_, err := conn.NamedExecContext(ctx, query, member)
	if err != nil {
		// Check for unique constraint violation
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique constraint") {
			return nil, ErrMemberAlreadyExists
		}
		return nil, err
	}

	return member, nil
}
