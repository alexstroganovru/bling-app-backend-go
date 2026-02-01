package workspacelogservice

import (
	"context"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/adapter/pgsqlxrepo/workspacelogrepo"
)

// CreateWorkspaceLogInput contains the parameters for create workspace log
type CreateWorkspaceLogInput struct {
	WorkspaceID entity.WorkspaceID
	EditorID    *entity.UserID
	Type        entity.WorkspaceLogType
	Data        []byte
}

// CreateWorkspaceLog is a public method to log workspace events
func (s *Service) CreateWorkspaceLog(ctx context.Context, input CreateWorkspaceLogInput) (*entity.WorkspaceLog, error) {
	if err := s.validateCreateWorkspaceLog(input); err != nil {
		return nil, err
	}

	workspaceLog, err := s.repository.Create(ctx, newCreateData(input))
	if err != nil {
		s.logger.Error("Failed to create workspace log",
			zap.String("workspace_id", input.WorkspaceID.String()),
			zap.Error(err),
		)
		return nil, ErrWorkspaceLogFailedToCreate
	}

	s.logger.Info("Workspace log created successfully",
		zap.String("model_id", input.WorkspaceID.String()),
		zap.String("type", string(input.Type)),
	)

	return workspaceLog, nil
}

func (s *Service) validateCreateWorkspaceLog(input CreateWorkspaceLogInput) error {
	if !ValidateType(input.Type) {
		s.logger.Warn("Create Workspace Log failed: Type validation failed",
			zap.String("type", string(input.Type)),
		)
		return ErrInvalidType
	}

	return nil
}

func newCreateData(input CreateWorkspaceLogInput) workspacelogrepo.CreateData {
	return workspacelogrepo.CreateData{
		WorkspaceID: input.WorkspaceID,
		EditorID:    input.EditorID,
		Type:        input.Type,
		Data:        input.Data,
	}
}
