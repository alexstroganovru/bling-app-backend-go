package workspacelogservice

import (
	"blink-backend/internal/entity"
)

// ValidateType checks if the type is one of the valid workspace log types
func ValidateType(typeLog entity.WorkspaceLogType) bool {
	validTypes := []entity.WorkspaceLogType{
		entity.WorkspaceLogTypeAdd,
		entity.WorkspaceLogTypeUpdate,
		entity.WorkspaceLogTypeChangeStatus,
		entity.WorkspaceLogTypeAddMember,
		entity.WorkspaceLogTypeUpdateMember,
		entity.WorkspaceLogTypeChangeStatusMember,
		entity.WorkspaceLogTypeAddAccount,
		entity.WorkspaceLogTypeAddAccountGroup,
		entity.WorkspaceLogTypeUpdateAccountGroup,
	}

	for _, validType := range validTypes {
		if typeLog == validType {
			return true
		}
	}
	return false
}
