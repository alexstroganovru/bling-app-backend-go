-- Rollback Migration 004: Drop workspace_memberships table

DROP TRIGGER IF EXISTS update_workspace_memberships_updated_at ON workspace_memberships;
DROP TABLE IF EXISTS workspace_memberships CASCADE;
