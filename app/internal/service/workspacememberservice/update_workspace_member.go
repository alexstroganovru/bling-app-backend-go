package workspacememberservice

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/adapter/pgsqlxrepo/workspacememberrepo"
)

// UpdateMemberInput contains the parameters for updating a workspace member
type UpdateMemberInput struct {
	Role   entity.WorkspaceMemberRole
	Status entity.WorkspaceMemberStatus
}

// UpdateMember updates a workspace member's role and/or status
func (s *Service) UpdateMember(ctx context.Context, memberID entity.WorkspaceMemberID, input UpdateMemberInput) error {
	newInput, err := rewriteUpdateMemberInput(input)
	if err != nil {
		s.logger.Warn("Update Member failed: Failed to rewrite input",
			zap.String("member_id", memberID.String()),
			zap.Any("input", input),
			zap.Error(err),
		)
		return ErrMemberFailedToUpdate
	}

	if err := s.validateUpdateMember(ctx, memberID, *newInput); err != nil {
		return err
	}

	if err := s.repository.Update(ctx, memberID, newUpdateMemberData(*newInput)); err != nil {
		if errors.Is(err, workspacememberrepo.ErrMemberNotFound) {
			return ErrMemberNotFound
		}
		s.logger.Error("Failed to update member",
			zap.String("member_id", memberID.String()),
			zap.Any("input", input),
			zap.Error(err),
		)
		return ErrMemberFailedToUpdate
	}

	return nil
}

func rewriteUpdateMemberInput(input UpdateMemberInput) (*UpdateMemberInput, error) {
	return &input, nil
}

func (s *Service) validateUpdateMember(ctx context.Context, memberID entity.WorkspaceMemberID, input UpdateMemberInput) error {
	member, err := s.repository.GetByID(ctx, memberID)
	if err != nil {
		return ErrMemberNotFound
	}

	if member.Role != input.Role && !ValidateRole(input.Role) {
		return ErrInvalidRole
	}

	if member.Status != input.Status && !ValidateStatus(input.Status) {
		return ErrInvalidStatus
	}

	return nil
}

func newUpdateMemberData(input UpdateMemberInput) workspacememberrepo.UpdateData {
	return workspacememberrepo.UpdateData{
		Role:   input.Role,
		Status: input.Status,
	}
}
