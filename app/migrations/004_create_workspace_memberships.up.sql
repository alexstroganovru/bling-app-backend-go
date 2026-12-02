-- Migration 004: Create workspace_memberships junction table
-- Feature: Workspace Management

CREATE TABLE IF NOT EXISTS workspace_memberships (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL,
    user_id UUID NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'GUEST',
    status VARCHAR(20) NOT NULL DEFAULT 'STOP',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    -- Foreign keys
    CONSTRAINT fk_workspace FOREIGN KEY (workspace_id)
        REFERENCES workspaces(id) ON DELETE CASCADE,
    CONSTRAINT fk_user FOREIGN KEY (user_id)
        REFERENCES users(id) ON DELETE RESTRICT,

    -- Role validation
    CONSTRAINT check_role
        CHECK (role IN ('OWNER', 'MANAGER', 'ANALYST', 'VIDEO_EDITOR', 'PHOTO_EDITOR', 'COPYWRITER', 'CLIENT', 'GUEST')),

    -- Status validation
    CONSTRAINT check_status CHECK (status IN ('ACTIVE', 'PAUSE', 'STOP'))
);

-- Indexes
CREATE UNIQUE INDEX idx_workspace_memberships_unique ON workspace_memberships (workspace_id, user_id);
CREATE INDEX idx_workspace_memberships_workspace_id ON workspace_memberships (workspace_id);
CREATE INDEX idx_workspace_memberships_user_id ON workspace_memberships (user_id);
CREATE INDEX idx_workspace_memberships_role ON workspace_memberships (workspace_id, role);
CREATE INDEX idx_workspace_memberships_status ON workspace_memberships (status);

-- Updated_at trigger
CREATE TRIGGER update_workspace_memberships_updated_at
    BEFORE UPDATE ON workspace_memberships
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
