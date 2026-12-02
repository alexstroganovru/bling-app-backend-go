package workspaceprojectrepo

import (
	"context"

	"blink-backend/internal/entity"
)

// AttachToWorkspace attaches a project to a workspace
func (r *Repository) AttachToWorkspace(ctx context.Context, workspaceID entity.WorkspaceID, projectID entity.ProjectID) error {
	var sqlData = map[string]interface{}{
		"workspace_id": workspaceID,
		"project_id":   projectID,
	}

	conn := r.GetConn(ctx)
	result, err := conn.NamedExecContext(ctx, SQL_ATTACH, sqlData)

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrProjectNotFound
	}

	return nil
}
