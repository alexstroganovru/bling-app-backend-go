package useproject

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"blink-backend/internal/entity"
	"blink-backend/internal/service/workspacememberservice"
	"blink-backend/internal/service/workspaceprojectservice"
	"blink-backend/internal/service/workspaceservice"
)

func TestGetListProjects(t *testing.T) {
	now := time.Now()
	validWorkspaceID := entity.WorkspaceID(uuid.New())
	validActorID := entity.UserID(uuid.New())

	activeWorkspace := &entity.Workspace{
		ID:        validWorkspaceID,
		Name:      "Test Workspace",
		Slug:      "test-workspace",
		Status:    entity.WorkspaceStatusActive,
		CreatedAt: now,
		UpdatedAt: now,
	}

	pausedWorkspace := &entity.Workspace{
		ID:        validWorkspaceID,
		Name:      "Paused Workspace",
		Slug:      "paused-workspace",
		Status:    entity.WorkspaceStatusPause,
		CreatedAt: now,
		UpdatedAt: now,
	}

	activeMember := &entity.WorkspaceMember{
		ID:          entity.NewWorkspaceMemberID(),
		WorkspaceID: validWorkspaceID,
		UserID:      validActorID,
		Role:        entity.WorkspaceMemberRoleCopywriter,
		Status:      entity.WorkspaceMemberStatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	pausedMember := &entity.WorkspaceMember{
		ID:          entity.NewWorkspaceMemberID(),
		WorkspaceID: validWorkspaceID,
		UserID:      validActorID,
		Role:        entity.WorkspaceMemberRoleOwner,
		Status:      entity.WorkspaceMemberStatusPause,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	projectList := []*entity.Project{
		{
			ID:          entity.NewProjectID(),
			WorkspaceID: &validWorkspaceID,
			Name:        "Project Alpha",
			Slug:        "project-alpha",
			Status:      entity.ProjectStatusActive,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          entity.NewProjectID(),
			WorkspaceID: &validWorkspaceID,
			Name:        "Project Beta",
			Slug:        "project-beta",
			Status:      entity.ProjectStatusActive,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
	}

	tests := []struct {
		name       string
		actorID    entity.UserID
		wsID       entity.WorkspaceID
		input      GetListProjectsInput
		setupMocks func(*mockWorkspaceService, *mockMemberService, *mockProjectService, *mockWorkspaceProjectService)
		wantErr    bool
		wantErrIs  error
		validate   func(t *testing.T, results []*entity.Project, total int)
	}{
		{
			name:    "successful list",
			actorID: validActorID,
			wsID:    validWorkspaceID,
			input:   GetListProjectsInput{Limit: 10, Offset: 0},
			setupMocks: func(wsSvc *mockWorkspaceService, memSvc *mockMemberService, _ *mockProjectService, wsProjSvc *mockWorkspaceProjectService) {
				wsSvc.getWorkspaceByIDFn = func(_ context.Context, _ entity.WorkspaceID) (*entity.Workspace, error) {
					return activeWorkspace, nil
				}
				memSvc.getMemberByWorkspaceAndUserIDFn = func(_ context.Context, _ entity.WorkspaceID, _ entity.UserID) (*entity.WorkspaceMember, error) {
					return activeMember, nil
				}
				wsProjSvc.getListProjectsFn = func(_ context.Context, wsID entity.WorkspaceID, input workspaceprojectservice.GetListProjectsInput) ([]*entity.Project, int, error) {
					assert.Equal(t, validWorkspaceID, wsID)
					assert.Equal(t, 10, input.Limit)
					assert.Equal(t, 0, input.Offset)
					return projectList, 2, nil
				}
			},
			wantErr: false,
			validate: func(t *testing.T, results []*entity.Project, total int) {
				assert.Len(t, results, 2)
				assert.Equal(t, 2, total)
				assert.Equal(t, "Project Alpha", results[0].Name)
				assert.Equal(t, "Project Beta", results[1].Name)
			},
		},
		{
			name:    "workspace not found",
			actorID: validActorID,
			wsID:    validWorkspaceID,
			input:   GetListProjectsInput{Limit: 10, Offset: 0},
			setupMocks: func(wsSvc *mockWorkspaceService, _ *mockMemberService, _ *mockProjectService, _ *mockWorkspaceProjectService) {
				wsSvc.getWorkspaceByIDFn = func(_ context.Context, _ entity.WorkspaceID) (*entity.Workspace, error) {
					return nil, workspaceservice.ErrWorkspaceNotFound
				}
			},
			wantErr:   true,
			wantErrIs: ErrWorkspaceNotFound,
		},
		{
			name:    "member not found",
			actorID: validActorID,
			wsID:    validWorkspaceID,
			input:   GetListProjectsInput{Limit: 10, Offset: 0},
			setupMocks: func(wsSvc *mockWorkspaceService, memSvc *mockMemberService, _ *mockProjectService, _ *mockWorkspaceProjectService) {
				wsSvc.getWorkspaceByIDFn = func(_ context.Context, _ entity.WorkspaceID) (*entity.Workspace, error) {
					return activeWorkspace, nil
				}
				memSvc.getMemberByWorkspaceAndUserIDFn = func(_ context.Context, _ entity.WorkspaceID, _ entity.UserID) (*entity.WorkspaceMember, error) {
					return nil, workspacememberservice.ErrMemberNotFound
				}
			},
			wantErr:   true,
			wantErrIs: ErrMemberNotFound,
		},
		{
			name:    "workspace inactive",
			actorID: validActorID,
			wsID:    validWorkspaceID,
			input:   GetListProjectsInput{Limit: 10, Offset: 0},
			setupMocks: func(wsSvc *mockWorkspaceService, memSvc *mockMemberService, _ *mockProjectService, _ *mockWorkspaceProjectService) {
				wsSvc.getWorkspaceByIDFn = func(_ context.Context, _ entity.WorkspaceID) (*entity.Workspace, error) {
					return pausedWorkspace, nil
				}
				memSvc.getMemberByWorkspaceAndUserIDFn = func(_ context.Context, _ entity.WorkspaceID, _ entity.UserID) (*entity.WorkspaceMember, error) {
					return activeMember, nil
				}
			},
			wantErr:   true,
			wantErrIs: ErrWorkspaceInactive,
		},
		{
			name:    "member inactive",
			actorID: validActorID,
			wsID:    validWorkspaceID,
			input:   GetListProjectsInput{Limit: 10, Offset: 0},
			setupMocks: func(wsSvc *mockWorkspaceService, memSvc *mockMemberService, _ *mockProjectService, _ *mockWorkspaceProjectService) {
				wsSvc.getWorkspaceByIDFn = func(_ context.Context, _ entity.WorkspaceID) (*entity.Workspace, error) {
					return activeWorkspace, nil
				}
				memSvc.getMemberByWorkspaceAndUserIDFn = func(_ context.Context, _ entity.WorkspaceID, _ entity.UserID) (*entity.WorkspaceMember, error) {
					return pausedMember, nil
				}
			},
			wantErr:   true,
			wantErrIs: ErrMemberInactive,
		},
		{
			name:    "workspace project service error",
			actorID: validActorID,
			wsID:    validWorkspaceID,
			input:   GetListProjectsInput{Limit: 10, Offset: 0},
			setupMocks: func(wsSvc *mockWorkspaceService, memSvc *mockMemberService, _ *mockProjectService, wsProjSvc *mockWorkspaceProjectService) {
				wsSvc.getWorkspaceByIDFn = func(_ context.Context, _ entity.WorkspaceID) (*entity.Workspace, error) {
					return activeWorkspace, nil
				}
				memSvc.getMemberByWorkspaceAndUserIDFn = func(_ context.Context, _ entity.WorkspaceID, _ entity.UserID) (*entity.WorkspaceMember, error) {
					return activeMember, nil
				}
				wsProjSvc.getListProjectsFn = func(_ context.Context, _ entity.WorkspaceID, _ workspaceprojectservice.GetListProjectsInput) ([]*entity.Project, int, error) {
					return nil, 0, errors.New("database query failed")
				}
			},
			wantErr:   true,
			wantErrIs: ErrProjectFailedToList,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wsSvc := &mockWorkspaceService{}
			memSvc := &mockMemberService{}
			projSvc := &mockProjectService{}
			wsProjSvc := &mockWorkspaceProjectService{}
			if tt.setupMocks != nil {
				tt.setupMocks(wsSvc, memSvc, projSvc, wsProjSvc)
			}

			uc := NewUseCase(projSvc, wsSvc, memSvc, wsProjSvc, zap.NewNop())
			results, total, err := uc.GetListProjects(context.Background(), tt.actorID, tt.wsID, tt.input)

			if tt.wantErr {
				require.Error(t, err)
				if tt.wantErrIs != nil {
					assert.ErrorIs(t, err, tt.wantErrIs)
				}
				assert.Nil(t, results)
				assert.Equal(t, 0, total)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, results)
			if tt.validate != nil {
				tt.validate(t, results, total)
			}
		})
	}
}
