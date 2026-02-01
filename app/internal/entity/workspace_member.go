package entity

import (
	"time"

	"github.com/google/uuid"
)

// WorkspaceMemberID represents the workspace member ID
type WorkspaceMemberID uuid.UUID

// String returns the string representation of the WorkspaceMemberID
func (id WorkspaceMemberID) String() string {
	return uuid.UUID(id).String()
}

// NewWorkspaceMemberID creates a new WorkspaceMemberID
func NewWorkspaceMemberID() WorkspaceMemberID {
	return WorkspaceMemberID(uuid.New())
}

// WorkspaceMemberRole defines user role within workspace
type WorkspaceMemberRole string

const (
	WorkspaceMemberRoleOwner       WorkspaceMemberRole = "OWNER"
	WorkspaceMemberRoleManager     WorkspaceMemberRole = "MANAGER"
	WorkspaceMemberRoleAnalyst     WorkspaceMemberRole = "ANALYST"
	WorkspaceMemberRoleVideoEditor WorkspaceMemberRole = "VIDEO_EDITOR"
	WorkspaceMemberRolePhotoEditor WorkspaceMemberRole = "PHOTO_EDITOR"
	WorkspaceMemberRoleCopywriter  WorkspaceMemberRole = "COPYWRITER"
	WorkspaceMemberRoleClient      WorkspaceMemberRole = "CLIENT"
	WorkspaceMemberRoleGuest       WorkspaceMemberRole = "GUEST"
)

// WorkspaceMemberStatus defines member operational status
type WorkspaceMemberStatus string

const (
	WorkspaceMemberStatusActive WorkspaceMemberStatus = "ACTIVE"
	WorkspaceMemberStatusPause  WorkspaceMemberStatus = "PAUSE"
	WorkspaceMemberStatusStop   WorkspaceMemberStatus = "STOP"
)

// WorkspaceMember represents user member in a workspace
type WorkspaceMember struct {
	ID          WorkspaceMemberID     `db:"id"`
	WorkspaceID WorkspaceID           `db:"workspace_id"`
	UserID      UserID                `db:"user_id"`
	Role        WorkspaceMemberRole   `db:"role"`
	Status      WorkspaceMemberStatus `db:"status"`
	CreatedAt   time.Time             `db:"created_at"`
	UpdatedAt   time.Time             `db:"updated_at"`
	DeletedAt   *time.Time            `db:"deleted_at"`
}
