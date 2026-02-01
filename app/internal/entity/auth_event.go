package entity

import (
	"time"

	"github.com/google/uuid"
)

// AuthEventID represents the authentication event ID
type AuthEventID uuid.UUID

// NewAuthEventID creates a new AuthEventID
func NewAuthEventID() AuthEventID {
	return AuthEventID(uuid.New())
}

// AuthEventType represents the type of authentication event
type AuthEventType string

// EventType is an alias for AuthEventType for backwards compatibility
type EventType = AuthEventType

// Outcome is an alias for AuthEventOutcome for backwards compatibility
type Outcome = AuthEventOutcome

const (
	AuthEventRegistration  AuthEventType = "registration"
	AuthEventLogin         AuthEventType = "login"
	AuthEventLogout        AuthEventType = "logout"
	AuthEventLoginFailed   AuthEventType = "login_failed"
	AuthEventAccountLocked AuthEventType = "account_locked"
	AuthEventTokenRevoked  AuthEventType = "token_revoked"

	// Event type constants without prefix (for backwards compatibility)
	EventTypeRegistration  = AuthEventRegistration
	EventTypeLogin         = AuthEventLogin
	EventTypeLogout        = AuthEventLogout
	EventTypeLoginFailed   = AuthEventLoginFailed
	EventTypeAccountLocked = AuthEventAccountLocked
)

// AuthEventOutcome represents the outcome of an authentication event
type AuthEventOutcome string

const (
	AuthEventOutcomeSuccess AuthEventOutcome = "success"
	AuthEventOutcomeFailure AuthEventOutcome = "failure"

	// Outcome constants without prefix (for backwards compatibility)
	OutcomeSuccess = AuthEventOutcomeSuccess
	OutcomeFailure = AuthEventOutcomeFailure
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
