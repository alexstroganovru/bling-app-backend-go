package entity

import (
	"time"

	"github.com/google/uuid"
)

// AuthEventID represents the authentication event ID
type AuthEventID uuid.UUID

// String returns the string representation of the AuthEventID
func (id AuthEventID) String() string {
	return uuid.UUID(id).String()
}

// NewAuthEventID creates a new AuthEventID
func NewAuthEventID() AuthEventID {
	return AuthEventID(uuid.New())
}

// AuthEventType represents the type of authentication event
type AuthEventType string

const (
	AuthEventRegistration  AuthEventType = "REGISTRATION"
	AuthEventLogin         AuthEventType = "LOGIN"
	AuthEventLogout        AuthEventType = "LOGOUT"
	AuthEventLoginFailed   AuthEventType = "LOGIN_FAILED"
	AuthEventAccountLocked AuthEventType = "ACCOUNT_LOCKED"
	AuthEventTokenRevoked  AuthEventType = "TOKEN_REVOKED"
)

// AuthEventOutcome represents the outcome of an authentication event
type AuthEventOutcome string

const (
	AuthEventOutcomeSuccess AuthEventOutcome = "SUCCESS"
	AuthEventOutcomeFailure AuthEventOutcome = "FAILURE"
)

// AuthenticationEvent represents a security audit log entry for authentication activities
type AuthenticationEvent struct {
	ID           AuthEventID      `db:"id" json:"id"`
	UserID       *UserID          `db:"user_id" json:"user_id,omitempty"` // Nullable for failed registration attempts
	EventType    AuthEventType    `db:"event_type" json:"event_type"`
	IPAddress    *string          `db:"ip_address" json:"ip_address,omitempty"`
	UserAgent    *string          `db:"user_agent" json:"user_agent,omitempty"`
	Outcome      AuthEventOutcome `db:"outcome" json:"outcome"`
	ErrorMessage *string          `db:"error_message" json:"-"` // Never expose to client, server-side only
	CreatedAt    time.Time        `db:"created_at" json:"created_at"`
}

// IsSuccess returns true if the authentication event was successful
func (ae *AuthenticationEvent) IsSuccess() bool { return ae.Outcome == AuthEventOutcomeSuccess }

// IsFailure returns true if the authentication event failed
func (ae *AuthenticationEvent) IsFailure() bool { return ae.Outcome == AuthEventOutcomeFailure }
