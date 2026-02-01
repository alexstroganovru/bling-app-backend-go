package useworkspacemember

import (
	"context"

	"go.uber.org/zap"

	"blink-backend/internal/entity"
)

// GetListWorkspaceMembers orchestrates the process of getting a list of workspace members
func (uc *UseCase) GetListWorkspaceMembers(
	ctx context.Context,

	workspaceID entity.WorkspaceID,
	actorID entity.UserID,
) ([]*WorkspaceMemberOutput, error) {
	workspace, member, err := uc.getWorkspaceAndMember(ctx, workspaceID, actorID)
	if err != nil {
		return nil, err
	}

	if err := checkPermissionsForGetList(workspace, member); err != nil {
		uc.logger.Warn("Actor lacks permission to get list of workspace members",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("actor_id", actorID.String()),
			zap.Error(err),
		)
		return nil, err
	}

	members, err := uc.memberService.GetListMembersByWorkspace(ctx, workspace.ID)
	if err != nil {
		uc.logger.Error("Failed to get list of workspace members",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("actor_id", actorID.String()),
			zap.Error(err),
		)
		return nil, ErrMemberFailedToList
	}

	output := make([]*WorkspaceMemberOutput, len(members))
	for i, member := range members {
		output[i] = newWorkspaceMemberOutput(member)
	}

	return output, nil
}

func checkPermissionsForGetList(workspace *entity.Workspace, member *entity.WorkspaceMember) error {
	if err := checkPermissions(workspace, member); err != nil {
		return err
	}

	return nil
}
