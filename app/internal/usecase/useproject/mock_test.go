package useproject

import (
	"context"

	"blink-backend/internal/entity"
	"blink-backend/internal/service/projectservice"
	"blink-backend/internal/service/workspaceprojectservice"
)

// --- Mock workspace service ---

type mockWorkspaceService struct {
	getWorkspaceByIDFn func(ctx context.Context, workspaceID entity.WorkspaceID) (*entity.Workspace, error)
}

func (m *mockWorkspaceService) NewTxContext(ctx context.Context) context.Context {
	return ctx
}

func (m *mockWorkspaceService) InTransaction(ctx context.Context, txFunc func(context.Context) error) error {
	return txFunc(ctx)
}

func (m *mockWorkspaceService) RunTransaction(context.Context) error {
	return nil
}

func (m *mockWorkspaceService) GetWorkspaceByID(ctx context.Context, workspaceID entity.WorkspaceID) (*entity.Workspace, error) {
	return m.getWorkspaceByIDFn(ctx, workspaceID)
}

// --- Mock member service ---

type mockMemberService struct {
	getMemberByWorkspaceAndUserIDFn func(ctx context.Context, workspaceID entity.WorkspaceID, userID entity.UserID) (*entity.WorkspaceMember, error)
}

func (m *mockMemberService) GetMemberByWorkspaceAndUserID(ctx context.Context, workspaceID entity.WorkspaceID, userID entity.UserID) (*entity.WorkspaceMember, error) {
	return m.getMemberByWorkspaceAndUserIDFn(ctx, workspaceID, userID)
}

// --- Mock workspace project service ---

type mockWorkspaceProjectService struct {
	getListProjectsFn func(ctx context.Context, workspaceID entity.WorkspaceID, input workspaceprojectservice.GetListProjectsInput) ([]*entity.Project, int, error)
	createProjectFn   func(ctx context.Context, workspaceID entity.WorkspaceID, input workspaceprojectservice.CreateProjectInput) (*entity.Project, error)
}

func (m *mockWorkspaceProjectService) GetListProjects(ctx context.Context, workspaceID entity.WorkspaceID, input workspaceprojectservice.GetListProjectsInput) ([]*entity.Project, int, error) {
	return m.getListProjectsFn(ctx, workspaceID, input)
}

func (m *mockWorkspaceProjectService) CreateProject(ctx context.Context, workspaceID entity.WorkspaceID, input workspaceprojectservice.CreateProjectInput) (*entity.Project, error) {
	return m.createProjectFn(ctx, workspaceID, input)
}

// --- Mock project service ---

type mockProjectService struct {
	getProjectByIDFn   func(ctx context.Context, projectID entity.ProjectID) (*entity.Project, error)
	getProjectBySlugFn func(ctx context.Context, slug string) (*entity.Project, error)
	createProjectFn    func(ctx context.Context, input projectservice.CreateProjectInput) (*entity.Project, error)
	updateProjectFn    func(ctx context.Context, projectID entity.ProjectID, input projectservice.UpdateProjectInput) error
	deleteProjectFn    func(ctx context.Context, projectID entity.ProjectID) error
}

func (m *mockProjectService) GetProjectByID(ctx context.Context, id entity.ProjectID) (*entity.Project, error) {
	return m.getProjectByIDFn(ctx, id)
}

func (m *mockProjectService) GetProjectBySlug(ctx context.Context, slug string) (*entity.Project, error) {
	return m.getProjectBySlugFn(ctx, slug)
}

func (m *mockProjectService) CreateProject(ctx context.Context, input projectservice.CreateProjectInput) (*entity.Project, error) {
	return m.createProjectFn(ctx, input)
}

func (m *mockProjectService) UpdateProject(ctx context.Context, projectID entity.ProjectID, input projectservice.UpdateProjectInput) error {
	return m.updateProjectFn(ctx, projectID, input)
}

func (m *mockProjectService) DeleteProject(ctx context.Context, projectID entity.ProjectID) error {
	return m.deleteProjectFn(ctx, projectID)
}
