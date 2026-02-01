package workspacelogrepo

import (
	"context"
	"time"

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
	now := time.Now()
	workspaceLog := entity.WorkspaceLog{
		ID:          entity.NewWorkspaceLogID(),
		WorkspaceID: data.WorkspaceID,
		EditorID:    data.EditorID,
		Type:        data.Type,
		Data:        data.Data,
		CreatedAt:   now,
	}

	query := `
		INSERT INTO workspace_logs (id, model_id, editor_id, type, data, created_at)
		VALUES (:id, :model_id, :editor_id, :type, :data, :created_at)
	`

	conn := r.GetConn(ctx)
	_, err := conn.NamedExecContext(ctx, query, workspaceLog)
	if err != nil {
		return nil, err
	}

	return &workspaceLog, nil
}
