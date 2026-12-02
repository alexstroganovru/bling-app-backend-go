package v1

import (
	"go.uber.org/zap"

	"blink-backend/internal/config"

	"blink-backend/internal/usecase"

	"blink-backend/internal/handler/http/api/v1/auth"
	"blink-backend/internal/handler/http/api/v1/workspace"
)

type Handler struct {
	uc *usecase.UseCase

	config config.Config
	logger *zap.Logger

	auth      *AuthHandler
	workspace *WorkspaceHandler
}

type AuthHandler struct {
	handler *auth.Handler
}

type WorkspaceHandler struct {
	handler *workspace.Handler
}

func NewHandler(useCase *usecase.UseCase, config config.Config, logger *zap.Logger) *Handler {
	return &Handler{
		uc:     useCase,
		logger: logger,
		config: config,

		auth: &AuthHandler{
			handler: auth.NewAuthHandler(&useCase.Auth, config, logger),
		},

		workspace: &WorkspaceHandler{
			handler: workspace.NewWorkspaceHandler(&useCase.Workspace, config, logger),

			/** TODO: REMOVE
			createHandler: workspace.NewCreateHandler(workspaceUseCase, logger),
			listHandler:   workspace.NewListHandler(workspaceUseCase, logger),
			updateHandler: workspace.NewUpdateHandler(workspaceUseCase, logger),

			membership: &WorkspaceMembershipHandler{
				listHandler:   membership.NewListHandler(workspaceMembershipUseCase, logger),
				updateHandler: membership.NewUpdateHandler(workspaceMembershipUseCase, logger),
				removeHandler: membership.NewRemoveHandler(workspaceMembershipUseCase, logger),
			},
			*/
		},
	}
}
