-- Migration 003: Create workspaces table
-- Feature: Workspace Management

CREATE TABLE IF NOT EXISTS workspaces (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(63) NOT NULL UNIQUE,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP NULL,

    -- Slug format validation (lowercase, alphanumeric, hyphens only)
    CONSTRAINT check_slug_format CHECK (slug ~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$'),

    -- Slug length validation
    CONSTRAINT check_slug_length CHECK (length(slug) >= 2 AND length(slug) <= 63),

    -- Status validation
    CONSTRAINT check_status CHECK (status IN ('ACTIVE', 'PAUSE', 'STOP', 'BAN'))
);

-- Indexes
CREATE INDEX idx_workspaces_status ON workspaces (status);
CREATE INDEX idx_workspaces_created_at ON workspaces (created_at DESC);
CREATE INDEX idx_workspaces_deleted_at ON workspaces (deleted_at) WHERE deleted_at IS NULL;

-- Updated_at trigger
CREATE TRIGGER update_workspaces_updated_at
    BEFORE UPDATE ON workspaces
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
