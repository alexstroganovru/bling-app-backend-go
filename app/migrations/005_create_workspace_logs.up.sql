-- Migration 005: Create workspace_logs table
-- Feature: Workspace Management

CREATE TABLE IF NOT EXISTS workspace_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL,
    editor_id UUID NULL,
    type VARCHAR(50) NOT NULL,
    data JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    -- Foreign keys
    CONSTRAINT fk_workspace FOREIGN KEY (workspace_id)
        REFERENCES workspaces(id) ON DELETE CASCADE,
    CONSTRAINT fk_editor FOREIGN KEY (editor_id)
        REFERENCES users(id) ON DELETE SET NULL
);

-- Indexes
CREATE INDEX idx_workspace_logs_workspace_id ON workspace_logs (workspace_id);
CREATE INDEX idx_workspace_logs_editor_id ON workspace_logs (editor_id);
CREATE INDEX idx_workspace_logs_type ON workspace_logs (type);
CREATE INDEX idx_workspace_logs_created_at ON workspace_logs (created_at DESC);
