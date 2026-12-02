package workspacememberservice

import (
	"blink-backend/internal/entity"
)

// ValidateRole checks if the role is one of the valid workspace roles
func ValidateRole(role entity.WorkspaceMemberRole) bool {
	validRoles := []entity.WorkspaceMemberRole{
		entity.WorkspaceMemberRoleOwner,
		entity.WorkspaceMemberRoleManager,
		entity.WorkspaceMemberRoleAnalyst,
		entity.WorkspaceMemberRoleVideoEditor,
		entity.WorkspaceMemberRolePhotoEditor,
		entity.WorkspaceMemberRoleCopywriter,
		entity.WorkspaceMemberRoleClient,
		entity.WorkspaceMemberRoleGuest,
	}

	for _, validRole := range validRoles {
		if role == validRole {
			return true
		}
	}
	return false
}

// ValidateStatus checks if the status is one of the valid workspace member statuses
func ValidateStatus(status entity.WorkspaceMemberStatus) bool {
	validStatuses := []entity.WorkspaceMemberStatus{
		entity.WorkspaceMemberStatusActive,
		entity.WorkspaceMemberStatusPause,
		entity.WorkspaceMemberStatusStop,
	}

	for _, validStatus := range validStatuses {
		if status == validStatus {
			return true
		}
	}
	return false
}
