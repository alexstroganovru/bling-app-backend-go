package workspacelogrepo

import (
	"context"

	"blink-backend/internal/entity"
)

// CreateData contains the parameters for create workspace log
type CreateData struct {
	WorkspaceID entity.WorkspaceID
	EditorID    *entity.UserID
	Type        entity.WorkspaceLogType
	Data        []byte
}

// Create inserts a new workspace log entry into the database
func (r *Repository) Create(ctx context.Context, data CreateData) (*entity.WorkspaceLog, error) {
	workspaceLog := entity.WorkspaceLog{
		ID:          entity.NewWorkspaceLogID(),
		WorkspaceID: data.WorkspaceID,
		EditorID:    data.EditorID,
		Type:        data.Type,
		Data:        data.Data,
	}

	query := `
		INSERT INTO workspace_logs (id, workspace_id, editor_id, type, data, created_at)
		VALUES (:id, :workspace_id, :editor_id, :type, :data, NOW())
	`

	conn := r.GetConn(ctx)
	_, err := conn.NamedExecContext(ctx, query, workspaceLog)
	if err != nil {
		return nil, err
	}

	return &workspaceLog, nil
}
