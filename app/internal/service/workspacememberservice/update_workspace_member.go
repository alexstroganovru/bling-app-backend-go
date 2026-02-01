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
		s.logger.Error("Update Member failed: Failed to rewrite input",
			zap.Any("input", input),
			zap.Error(err),
		)
		return ErrMemberFailedToUpdate
	}

	if err := s.validateUpdateMember(memberID, *newInput); err != nil {
		return err
	}

	if err := s.repository.Update(ctx, newUpdateMemberData(memberID, *newInput)); err != nil {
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

func (s *Service) validateUpdateMember(memberID entity.WorkspaceMemberID, input UpdateMemberInput) error {
	if !ValidateRole(input.Role) {
		s.logger.Warn("Update Member failed: Role validation failed",
			zap.String("member_id", memberID.String()),
			zap.String("role", string(input.Role)),
		)
		return ErrInvalidRole
	}

	if !ValidateStatus(input.Status) {
		s.logger.Warn("Update Member failed: Status validation failed",
			zap.String("member_id", memberID.String()),
			zap.String("status", string(input.Status)),
		)
		return ErrInvalidStatus
	}

	return nil
}

func newUpdateMemberData(memberID entity.WorkspaceMemberID, input UpdateMemberInput) workspacememberrepo.UpdateData {
	return workspacememberrepo.UpdateData{
		ID:     memberID,
		Role:   input.Role,
		Status: input.Status,
	}
}
