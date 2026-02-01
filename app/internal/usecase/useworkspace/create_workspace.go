package useworkspace

import (
	"context"

	"go.uber.org/zap"

	"blink-backend/internal/entity"

	"blink-backend/internal/service/workspacememberservice"
	"blink-backend/internal/service/workspaceservice"
)

// CreateWorkspaceInput contains the parameters for create workspace
type CreateWorkspaceInput struct {
	Name string
	Slug string
}

// CreateWorkspace orchestrates the create workspace process
func (uc *UseCase) CreateWorkspace(
	ctx context.Context,

	actorID entity.UserID,

	input CreateWorkspaceInput,
) (*WorkspaceOutput, error) {
	if err := checkPermissionsForCreate(actorID); err != nil {
		uc.logger.Warn("Actor lacks permission to create workspace",
			zap.String("actor_id", actorID.String()),
			zap.Error(err),
		)
		return nil, err
	}

	workspace, err := uc.workspaceService.CreateWorkspace(ctx, newCreateWorkspaceInput(input))
	if err != nil {
		uc.logger.Error("Failed to create workspace",
			zap.String("actor_id", actorID.String()),
			zap.Error(err),
		)
		return nil, ErrWorkspaceFailedToCreate
	}

	member, err := uc.memberService.CreateMember(ctx, newCreateMemberInput(workspace.ID, actorID))
	if err != nil {
		uc.logger.Error("Failed to create owner",
			zap.String("actor_id", actorID.String()),
			zap.Error(err),
		)
		return nil, ErrWorkspaceFailedToCreate
	}

	return newWorkspaceOutput(workspace, member), nil
}

func checkPermissionsForCreate(actorID entity.UserID) error {
	return nil
}

func newCreateWorkspaceInput(input CreateWorkspaceInput) workspaceservice.CreateWorkspaceInput {
	return workspaceservice.CreateWorkspaceInput{
		Name: input.Name,
		Slug: input.Slug,
	}
}

func newCreateMemberInput(workspaceID entity.WorkspaceID, actorID entity.UserID) workspacememberservice.CreateMemberInput {
	return workspacememberservice.CreateMemberInput{
		WorkspaceID: workspaceID,
		UserID:      actorID,
		Role:        entity.WorkspaceMemberRoleOwner,
	}
}
