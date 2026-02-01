package useworkspace

import (
	"context"
	"errors"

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

	var workspace *entity.Workspace
	var member *entity.WorkspaceMember

	txCtx := uc.workspaceService.NewTxContext(ctx)

	uc.workspaceService.InTransaction(txCtx, func(ctx context.Context) error {
		var err error
		workspace, err = uc.workspaceService.CreateWorkspace(ctx, newCreateWorkspaceInput(input))
		return err
	})

	uc.memberService.InTransaction(txCtx, func(ctx context.Context) error {
		if workspace == nil {
			return errors.New("workspace not created")
		}
		var err error
		member, err = uc.memberService.CreateMember(ctx, newCreateMemberInput(workspace.ID, actorID))
		return err
	})

	if err := uc.workspaceService.RunTransaction(txCtx); err != nil {
		uc.logger.Error("Failed to create workspace with owner",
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
