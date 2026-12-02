package useproject

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"blink-backend/internal/entity"
	"blink-backend/internal/service"

	"blink-backend/internal/service/projectservice"
	"blink-backend/internal/service/workspacememberservice"
	"blink-backend/internal/service/workspaceprojectservice"
	"blink-backend/internal/service/workspaceservice"
)

var (
	ErrWorkspaceNotFound = errors.New("workspace not found")
	ErrWorkspaceInactive = errors.New("workspace is not active")

	ErrMemberFailedToGet             = errors.New("failed to get workspace member")
	ErrMemberNotFound                = errors.New("user is not a member of this workspace")
	ErrMemberInactive                = errors.New("member is not active in this workspace")
	ErrMemberInsufficientPermissions = errors.New("member does not have sufficient permissions")

	ErrWorkspaceFailedToGet = errors.New("failed to get workspace")

	ErrProjectNotFound      = errors.New("project not found")
	ErrProjectAlreadyExists = errors.New("project already exists")
	ErrProjectInactive      = errors.New("project is not active")

	ErrProjectFailedToGet    = errors.New("failed to get project")
	ErrProjectFailedToList   = errors.New("failed to list projects")
	ErrProjectFailedToCreate = errors.New("failed to create project")
	ErrProjectFailedToUpdate = errors.New("failed to update project")
	ErrProjectFailedToDelete = errors.New("failed to delete project")
)

type workspaceService interface {
	service.Transactor

	GetWorkspaceByID(ctx context.Context, workspaceID entity.WorkspaceID) (*entity.Workspace, error)
}

type workspaceMemberService interface {
	GetMemberByWorkspaceAndUserID(ctx context.Context, workspaceID entity.WorkspaceID, userID entity.UserID) (*entity.WorkspaceMember, error)
}

type workspaceProjectService interface {
	GetListProjects(ctx context.Context, workspaceID entity.WorkspaceID, input workspaceprojectservice.GetListProjectsInput) ([]*entity.Project, int, error)

	CreateProject(ctx context.Context, workspaceID entity.WorkspaceID, input workspaceprojectservice.CreateProjectInput) (*entity.Project, error)
}

type projectService interface {
	GetProjectByID(ctx context.Context, projectID entity.ProjectID) (*entity.Project, error)
	GetProjectBySlug(ctx context.Context, slug string) (*entity.Project, error)

	CreateProject(ctx context.Context, input projectservice.CreateProjectInput) (*entity.Project, error)
	UpdateProject(ctx context.Context, projectID entity.ProjectID, input projectservice.UpdateProjectInput) error
	DeleteProject(ctx context.Context, projectID entity.ProjectID) error
}

type UseCase struct {
	projectService projectService

	workspaceService        workspaceService
	workspaceMemberService  workspaceMemberService
	workspaceProjectService workspaceProjectService

	logger *zap.Logger
}

func NewUseCase(
	projectService projectService,

	workspaceService workspaceService,
	workspaceMemberService workspaceMemberService,
	workspaceProjectService workspaceProjectService,

	logger *zap.Logger,
) *UseCase {
	return &UseCase{
		projectService,

		workspaceService,
		workspaceMemberService,
		workspaceProjectService,

		logger,
	}
}

func (uc *UseCase) getWorkspaceAndMember(
	ctx context.Context,

	workspaceID entity.WorkspaceID,
	actorID entity.UserID,
) (*entity.Workspace, *entity.WorkspaceMember, error) {
	workspace, err := uc.workspaceService.GetWorkspaceByID(ctx, workspaceID)
	if err != nil {
		if errors.Is(err, workspaceservice.ErrWorkspaceNotFound) {
			uc.logger.Warn("Workspace not found",
				zap.String("workspace_id", workspaceID.String()),
				zap.Error(err),
			)
			return nil, nil, ErrWorkspaceNotFound
		}
		uc.logger.Error("Failed to get workspace",
			zap.String("workspace_id", workspaceID.String()),
			zap.Error(err),
		)
		return nil, nil, ErrWorkspaceFailedToGet
	}

	member, err := uc.workspaceMemberService.GetMemberByWorkspaceAndUserID(ctx, workspaceID, actorID)
	if err != nil {
		if errors.Is(err, workspacememberservice.ErrMemberNotFound) {
			uc.logger.Warn("Actor not found in workspace",
				zap.String("workspace_id", workspaceID.String()),
				zap.String("actor_id", actorID.String()),
				zap.Error(err),
			)
			return nil, nil, ErrMemberNotFound
		}
		uc.logger.Error("Failed to get workspace member",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("actor_id", actorID.String()),
			zap.Error(err),
		)
		return nil, nil, ErrMemberFailedToGet
	}

	return workspace, member, nil
}

func (uc *UseCase) getWorkspaceAndMemberAndProject(
	ctx context.Context,

	workspaceID entity.WorkspaceID,
	actorID entity.UserID,

	projectID entity.ProjectID,
) (*entity.Workspace, *entity.WorkspaceMember, *entity.Project, error) {
	workspace, member, err := uc.getWorkspaceAndMember(ctx, workspaceID, actorID)
	if err != nil {
		return nil, nil, nil, err
	}

	project, err := uc.projectService.GetProjectByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, projectservice.ErrProjectNotFound) {
			return nil, nil, nil, ErrProjectNotFound
		}
		uc.logger.Error("Failed to get project",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("project_id", projectID.String()),
			zap.Error(err),
		)
		return nil, nil, nil, ErrProjectFailedToGet
	}

	return workspace, member, project, nil
}

func checkPermissions(workspace *entity.Workspace, member *entity.WorkspaceMember) error {
	if workspace.Status != entity.WorkspaceStatusActive {
		return ErrWorkspaceInactive
	}

	if member.Status != entity.WorkspaceMemberStatusActive {
		return ErrMemberInactive
	}

	return nil
}

func checkPermissionsWithProject(
	workspace *entity.Workspace,
	member *entity.WorkspaceMember,

	project *entity.Project,
) error {
	if err := checkPermissions(workspace, member); err != nil {
		return err
	}

	if project.Status != entity.ProjectStatusActive {
		return ErrProjectInactive
	}

	return nil
}
