package entity

import (
	"time"

	"github.com/google/uuid"
)

// WorkspaceLogID represents the workspace log ID
type WorkspaceLogID uuid.UUID

// String returns the string representation of the WorkspaceLogID
func (id WorkspaceLogID) String() string {
	return uuid.UUID(id).String()
}

// NewWorkspaceLogID creates a new WorkspaceLogID
func NewWorkspaceLogID() WorkspaceLogID {
	return WorkspaceLogID(uuid.New())
}

// WorkspaceLogType enumerates log event types
type WorkspaceLogType string

const (
	WorkspaceLogTypeAdd                WorkspaceLogType = "ADD"
	WorkspaceLogTypeUpdate             WorkspaceLogType = "UPDATE"
	WorkspaceLogTypeChangeStatus       WorkspaceLogType = "CHANGE_STATUS"
	WorkspaceLogTypeAddMember          WorkspaceLogType = "ADD_MEMBER"
	WorkspaceLogTypeUpdateMember       WorkspaceLogType = "UPDATE_MEMBER"
	WorkspaceLogTypeChangeStatusMember WorkspaceLogType = "CHANGE_STATUS_MEMBER"
	WorkspaceLogTypeAddAccount         WorkspaceLogType = "ADD_ACCOUNT"
	WorkspaceLogTypeAddAccountGroup    WorkspaceLogType = "ADD_ACCOUNT_GROUP"
	WorkspaceLogTypeUpdateAccountGroup WorkspaceLogType = "UPDATE_ACCOUNT_GROUP"
)

// WorkspaceLog represents a single auditable workspace action
type WorkspaceLog struct {
	ID          WorkspaceLogID   `db:"id" json:"id"`
	WorkspaceID WorkspaceID      `db:"workspace_id" json:"workspace_id"`
	EditorID    *UserID          `db:"editor_id" json:"editor_id,omitempty"`
	Type        WorkspaceLogType `db:"type" json:"type"`
	Data        []byte           `db:"data" json:"data"`
	CreatedAt   time.Time        `db:"created_at" json:"created_at"`
}
