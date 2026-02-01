package entity

import (
	"time"

	"github.com/google/uuid"
)

// WorkspaceID represents the workspace ID
type WorkspaceID uuid.UUID

// String returns the string representation of the WorkspaceID
func (id WorkspaceID) String() string {
	return uuid.UUID(id).String()
}

// NewWorkspaceID creates a new WorkspaceID
func NewWorkspaceID() WorkspaceID {
	return WorkspaceID(uuid.New())
}

// WorkspaceStatus defines workspace operational status
type WorkspaceStatus string

const (
	WorkspaceStatusActive WorkspaceStatus = "ACTIVE"
	WorkspaceStatusPause  WorkspaceStatus = "PAUSE"
	WorkspaceStatusStop   WorkspaceStatus = "STOP"
	WorkspaceStatusBan    WorkspaceStatus = "BAN"
)

// Workspace represents a tenant/organization in the multi-tenant system
type Workspace struct {
	ID        WorkspaceID     `db:"id" json:"id"`
	Name      string          `db:"name" json:"name"`
	Slug      string          `db:"slug" json:"slug"`
	Status    WorkspaceStatus `db:"status" json:"status"`
	CreatedAt time.Time       `db:"created_at" json:"created_at"`
	UpdatedAt time.Time       `db:"updated_at" json:"updated_at"`
	DeletedAt *time.Time      `db:"deleted_at" json:"-"`
}
