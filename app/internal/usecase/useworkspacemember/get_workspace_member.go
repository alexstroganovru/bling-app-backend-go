package useworkspacemember

import (
	"time"

	"blink-backend/internal/entity"
)

// WorkspaceMemberOutput contains the result of workspace member operations
type WorkspaceMemberOutput struct {
	ID          entity.WorkspaceMemberID
	WorkspaceID entity.WorkspaceID
	UserID      entity.UserID
	Role        entity.WorkspaceMemberRole
	Status      entity.WorkspaceMemberStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func newWorkspaceMemberOutput(member *entity.WorkspaceMember) *WorkspaceMemberOutput {
	return &WorkspaceMemberOutput{
		ID:          member.ID,
		WorkspaceID: member.WorkspaceID,
		UserID:      member.UserID,
		Role:        member.Role,
		Status:      member.Status,
		CreatedAt:   member.CreatedAt,
		UpdatedAt:   member.UpdatedAt,
	}
}
