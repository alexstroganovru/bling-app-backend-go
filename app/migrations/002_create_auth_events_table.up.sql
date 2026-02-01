-- Migration 002: Create auth_events table
-- Feature: User Authentication & Registration

CREATE TABLE IF NOT EXISTS auth_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NULL,
    event_type VARCHAR(50) NOT NULL,
    ip_address INET NULL,
    user_agent TEXT NULL,
    outcome VARCHAR(20) NOT NULL,
    error_message TEXT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT auth_events_event_type_check CHECK (
        event_type IN ('REGISTRATION', 'LOGIN', 'LOGOUT', 'LOGIN_FAILED', 'ACCOUNT_LOCKED', 'TOKEN_REVOKED'))
    ),
    CONSTRAINT auth_events_outcome_check CHECK (outcome IN ('SUCCESS', 'FAILURE'))
);

-- Indexes for auth_events table
CREATE INDEX idx_auth_events_user_id ON auth_events(user_id);
CREATE INDEX idx_auth_events_created_at ON auth_events(created_at);
CREATE INDEX idx_auth_events_event_type ON auth_events(event_type);

-- Foreign key constraint (added separately to handle null user_id)
ALTER TABLE auth_events
    ADD CONSTRAINT fk_auth_events_user_id
    FOREIGN KEY (user_id) REFERENCES users(id)
    ON DELETE SET NULL;