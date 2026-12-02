package useworkspace

import (
	"context"

	"go.uber.org/zap"

	"blink-backend/internal/entity"
)

// GetListWorkspaces Returns workspaces with the user's role in each workspace
func (uc *UseCase) GetListWorkspaces(ctx context.Context, actorID entity.UserID) ([]*WorkspaceOutput, error) {
	members, err := uc.memberService.GetListMembersByUser(ctx, actorID)
	if err != nil {
		uc.logger.Error("Failed to list user members",
			zap.String("actor_id", actorID.String()),
			zap.Error(err),
		)
		return nil, ErrWorkspaceFailedToList
	}

	total := len(members)
	if total == 0 {
		return []*WorkspaceOutput{}, nil
	}

	workspacesID, memberMap := extractWorkspaceMember(members)

	workspaces, err := uc.workspaceService.GetListWorkspacesByIDs(ctx, workspacesID)
	if err != nil {
		uc.logger.Error("Failed to list workspaces",
			zap.String("actor_id", actorID.String()),
			zap.Error(err),
		)
		return nil, ErrWorkspaceFailedToList
	}

	workspacesOutput := make([]*WorkspaceOutput, total)
	for i, workspace := range workspaces {
		workspacesOutput[i] = newWorkspaceOutput(workspace, memberMap[workspace.ID])
	}

	return workspacesOutput, nil
}

func extractWorkspaceMember(members []*entity.WorkspaceMember) ([]entity.WorkspaceID, map[entity.WorkspaceID]*entity.WorkspaceMember) {
	workspacesID := make([]entity.WorkspaceID, len(members))
	memberMap := make(map[entity.WorkspaceID]*entity.WorkspaceMember)

	for i, member := range members {
		workspacesID[i] = member.WorkspaceID
		memberMap[member.WorkspaceID] = member
	}

	return workspacesID, memberMap
}
