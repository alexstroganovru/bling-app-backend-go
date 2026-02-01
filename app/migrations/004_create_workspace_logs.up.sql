-- Create workspace_logs table for audit trail
CREATE TABLE workspace_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    model_id UUID NOT NULL,
    editor_id UUID NULL,
    type VARCHAR(32) NOT NULL,
    data JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    -- Foreign keys
    CONSTRAINT fk_workspace FOREIGN KEY (model_id)
        REFERENCES workspaces(id) ON DELETE CASCADE,
    CONSTRAINT fk_editor FOREIGN KEY (editor_id)
        REFERENCES users(id) ON DELETE SET NULL,
);

-- Indexes
CREATE INDEX idx_workspace_logs_model_id ON workspace_logs (model_id);
CREATE INDEX idx_workspace_logs_editor_id ON workspace_logs (editor_id);
CREATE INDEX idx_workspace_logs_type ON workspace_logs (type);
CREATE INDEX idx_workspace_logs_created_at ON workspace_logs (created_at DESC);