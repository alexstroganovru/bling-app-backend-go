package entity

import (
	"time"

	"github.com/google/uuid"
)

// UserID represents the user ID
type UserID uuid.UUID

// String returns the string representation of the UserID
func (id UserID) String() string {
	return uuid.UUID(id).String()
}

// NewUserID creates a new UserID
func NewUserID() UserID {
	return UserID(uuid.New())
}

// UserStatus represents the account status of a user
type UserStatus string

const (
	UserStatusActive   UserStatus = "ACTIVE"
	UserStatusLocked   UserStatus = "LOCKED"
	UserStatusDisabled UserStatus = "DISABLED"
)

// User represents a platform user with authentication credentials
type User struct {
	ID                  UserID     `db:"id" json:"id"`
	Username            string     `db:"username" json:"username"`
	Password            string     `db:"password" json:"-"` // Never expose password in JSON
	Status              UserStatus `db:"status" json:"status"`
	TokenVersion        int        `db:"token_version" json:"token_version"`
	FailedLoginAttempts int        `db:"failed_login_attempts" json:"failed_login_attempts"`
	LockedUntil         *time.Time `db:"locked_until" json:"locked_until,omitempty"`
	LastLoginAt         *time.Time `db:"last_login_at" json:"last_login_at,omitempty"`
	CreatedAt           time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt           time.Time  `db:"updated_at" json:"updated_at"`
	DeletedAt           *time.Time `db:"deleted_at" json:"-"`
}

// IsActive returns true if the user account is active
func (u *User) IsActive() bool {
	return u.Status == UserStatusActive
}

// IsLocked returns true if the user account is currently locked
func (u *User) IsLocked() bool {
	if u.Status != UserStatusLocked {
		return false
	}

	// Check if lock has expired
	if u.LockedUntil != nil && time.Now().After(*u.LockedUntil) {
		return false
	}

	return true
}

// CanAuthenticate returns true if the user can attempt authentication
func (u *User) CanAuthenticate() bool {
	return u.IsActive() && !u.IsLocked()
}
