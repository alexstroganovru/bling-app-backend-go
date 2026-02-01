package usecase

import (
	"go.uber.org/zap"

	"blink-backend/internal/service/autheventservice"
	"blink-backend/internal/service/userservice"
	"blink-backend/internal/usecase/useauth"

	"blink-backend/internal/service/workspacelogservice"
	"blink-backend/internal/service/workspacememberservice"
	"blink-backend/internal/service/workspaceservice"
	"blink-backend/internal/usecase/useworkspace"
	"blink-backend/internal/usecase/useworkspacemember"
)

type UseCase struct {
	Auth            *useauth.UseCase
	Workspace       *useworkspace.UseCase
	WorkspaceMember *useworkspacemember.UseCase
}

func NewUseCase(
	userService *userservice.Service,
	authEventService *autheventservice.Service,

	workspaceService *workspaceservice.Service,
	workspaceMemberService *workspacememberservice.Service,
	workspaceLogService *workspacelogservice.Service,

	logger *zap.Logger,
) *UseCase {
	return &UseCase{
		Auth:            useauth.NewUseCase(userService, authEventService, logger),
		Workspace:       useworkspace.NewUseCase(workspaceService, workspaceMemberService, workspaceLogService, logger),
		WorkspaceMember: useworkspacemember.NewUseCase(workspaceService, workspaceMemberService, workspaceLogService, logger),
	}
}
