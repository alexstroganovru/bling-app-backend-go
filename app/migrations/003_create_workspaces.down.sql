-- Rollback Migration 003: Drop workspaces table

DROP TRIGGER IF EXISTS update_workspaces_updated_at ON workspaces;
DROP TABLE IF EXISTS workspaces CASCADE;
