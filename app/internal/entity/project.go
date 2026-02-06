package entity

import (
	"time"

	"github.com/google/uuid"
)

// ProjectID represents the project ID
type ProjectID uuid.UUID

// String returns the string representation of the ProjectID
func (id ProjectID) String() string {
	return uuid.UUID(id).String()
}

// NewProjectID creates a new ProjectID
func NewProjectID() ProjectID {
	return ProjectID(uuid.New())
}

// ProjectStatus defines project operational status
type ProjectStatus string

const (
	ProjectStatusActive ProjectStatus = "ACTIVE"
	ProjectStatusPause  ProjectStatus = "PAUSE"
	ProjectStatusStop   ProjectStatus = "STOP"
	ProjectStatusBan    ProjectStatus = "BAN"
)

// Project represents a project within a workspace
type Project struct {
	ID          ProjectID     `db:"id" json:"id"`
	WorkspaceID *WorkspaceID  `db:"workspace_id" json:"workspace_id"`
	Name        string        `db:"name" json:"name"`
	Slug        string        `db:"slug" json:"slug"`
	Status      ProjectStatus `db:"status" json:"status"`
	CreatedAt   time.Time     `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time     `db:"updated_at" json:"updated_at"`
	DeletedAt   *time.Time    `db:"deleted_at" json:"-"`
}
