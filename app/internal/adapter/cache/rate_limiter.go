package cache

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

type LoginAttempt struct {
	Timestamp time.Time
	UserID    uuid.UUID
}

type RateLimiter interface {
	CheckLimit(userID uuid.UUID, maxAttempts int, windowMinutes int) (bool, int)
	RecordAttempt(userID uuid.UUID)
	ResetAttempts(userID uuid.UUID)
	IsLocked(userID uuid.UUID, lockoutMinutes int) bool
	LockAccount(userID uuid.UUID)
}

// InMemoryRateLimiter implements RateLimiter using sync.Map for thread-safe in-memory storage
type InMemoryRateLimiter struct {
	attempts sync.Map // map[uuid.UUID][]LoginAttempt
	locks    sync.Map // map[uuid.UUID]time.Time (lock expiry time)
}

// NewInMemoryRateLimiter creates a new in-memory rate limiter
func NewInMemoryRateLimiter() RateLimiter {
	return &InMemoryRateLimiter{}
}

// CheckLimit checks if the user has exceeded the rate limit
// Returns (exceeded bool, attemptCount int)
func (r *InMemoryRateLimiter) CheckLimit(userID uuid.UUID, maxAttempts int, windowMinutes int) (bool, int) {
	value, exists := r.attempts.Load(userID)
	if !exists {
		return false, 0
	}

	attempts := value.([]LoginAttempt)
	cutoff := time.Now().Add(-time.Duration(windowMinutes) * time.Minute)

	// Count attempts within the time window
	recentAttempts := 0
	for _, attempt := range attempts {
		if attempt.Timestamp.After(cutoff) {
			recentAttempts++
		}
	}

	exceeded := recentAttempts >= maxAttempts
	return exceeded, recentAttempts
}

// RecordAttempt records a failed login attempt
func (r *InMemoryRateLimiter) RecordAttempt(userID uuid.UUID) {
	now := time.Now()
	attempt := LoginAttempt{
		Timestamp: now,
		UserID:    userID,
	}

	value, exists := r.attempts.Load(userID)
	if !exists {
		r.attempts.Store(userID, []LoginAttempt{attempt})
		return
	}

	attempts := value.([]LoginAttempt)

	// Clean up old attempts (older than 15 minutes to save memory)
	cutoff := now.Add(-15 * time.Minute)
	var recentAttempts []LoginAttempt
	for _, a := range attempts {
		if a.Timestamp.After(cutoff) {
			recentAttempts = append(recentAttempts, a)
		}
	}

	// Add new attempt
	recentAttempts = append(recentAttempts, attempt)
	r.attempts.Store(userID, recentAttempts)
}

// ResetAttempts clears all failed login attempts for a user
func (r *InMemoryRateLimiter) ResetAttempts(userID uuid.UUID) {
	r.attempts.Delete(userID)
}

// IsLocked checks if a user account is currently locked
func (r *InMemoryRateLimiter) IsLocked(userID uuid.UUID, lockoutMinutes int) bool {
	value, exists := r.locks.Load(userID)
	if !exists {
		return false
	}

	lockExpiry := value.(time.Time)

	// Check if lock has expired
	if time.Now().After(lockExpiry) {
		r.locks.Delete(userID)
		return false
	}

	return true
}

// LockAccount locks a user account for the configured lockout duration
// Note: This sets a lock expiry time in memory
// The database should also be updated with the locked_until timestamp
func (r *InMemoryRateLimiter) LockAccount(userID uuid.UUID) {
	// Lock expiry is managed in the database (locked_until field)
	// This in-memory lock is a fast check before database lookup
	// We'll set a 30-minute lock here as a default
	lockExpiry := time.Now().Add(30 * time.Minute)
	r.locks.Store(userID, lockExpiry)
}
