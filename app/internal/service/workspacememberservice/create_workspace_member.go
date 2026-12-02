package workspacememberservice

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/adapter/pgsqlxrepo/workspacememberrepo"
)

// CreateMemberInput contains the parameters for creating a workspace member
type CreateMemberInput struct {
	WorkspaceID entity.WorkspaceID
	UserID      entity.UserID
	Role        entity.WorkspaceMemberRole
}

// CreateMember creates a new workspace member
// Note: This method should be called within a transaction context
func (s *Service) CreateMember(ctx context.Context, input CreateMemberInput) (*entity.WorkspaceMember, error) {
	newInput, err := rewriteCreateMemberInput(input)
	if err != nil {
		s.logger.Warn("Create Member failed: Failed to rewrite input",
			zap.Any("input", input),
			zap.Error(err),
		)
		return nil, ErrMemberFailedToCreate
	}

	if err := s.validateCreateMember(ctx, *newInput); err != nil {
		return nil, err
	}

	member, err := s.repository.Create(ctx, newCreateMemberData(*newInput))
	if err != nil {
		if errors.Is(err, workspacememberrepo.ErrMemberAlreadyExists) {
			return nil, ErrMemberAlreadyExists
		}
		s.logger.Error("Failed to create member",
			zap.Any("input", input),
			zap.Error(err),
		)
		return nil, ErrMemberFailedToCreate
	}

	return member, nil
}

func rewriteCreateMemberInput(input CreateMemberInput) (*CreateMemberInput, error) {
	return &input, nil
}

func (s *Service) validateCreateMember(ctx context.Context, input CreateMemberInput) error {
	if !ValidateRole(input.Role) {
		return ErrInvalidRole
	}

	member, err := s.repository.GetByWorkspaceAndUserID(ctx, input.WorkspaceID, input.UserID)
	if err == nil && member != nil {
		return ErrMemberAlreadyExists
	}

	return nil
}

func newCreateMemberData(input CreateMemberInput) workspacememberrepo.CreateData {
	return workspacememberrepo.CreateData{
		WorkspaceID: input.WorkspaceID,
		UserID:      input.UserID,
		Role:        input.Role,
		Status:      entity.WorkspaceMemberStatusActive,
	}
}
