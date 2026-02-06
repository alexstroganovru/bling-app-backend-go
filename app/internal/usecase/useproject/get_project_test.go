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
	"blink-backend/internal/service/projectservice"
	"blink-backend/internal/service/workspacememberservice"
	"blink-backend/internal/service/workspaceservice"
)

func TestGetProject(t *testing.T) {
	now := time.Now()
	validWorkspaceID := entity.WorkspaceID(uuid.New())
	validActorID := entity.UserID(uuid.New())
	validProjectID := entity.NewProjectID()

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
		Role:        entity.WorkspaceMemberRoleGuest,
		Status:      entity.WorkspaceMemberStatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	pausedMember := &entity.WorkspaceMember{
		ID:          entity.NewWorkspaceMemberID(),
		WorkspaceID: validWorkspaceID,
		UserID:      validActorID,
		Role:        entity.WorkspaceMemberRoleGuest,
		Status:      entity.WorkspaceMemberStatusPause,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	activeProject := &entity.Project{
		ID:          validProjectID,
		WorkspaceID: &validWorkspaceID,
		Name:        "Existing Project",
		Slug:        "existing-project",
		Status:      entity.ProjectStatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	pausedProject := &entity.Project{
		ID:          validProjectID,
		WorkspaceID: &validWorkspaceID,
		Name:        "Paused Project",
		Slug:        "paused-project",
		Status:      entity.ProjectStatusPause,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	tests := []struct {
		name       string
		actorID    entity.UserID
		wsID       entity.WorkspaceID
		projectID  entity.ProjectID
		setupMocks func(*mockWorkspaceService, *mockMemberService, *mockProjectService, *mockWorkspaceProjectService)
		wantErr    bool
		wantErrIs  error
		validate   func(t *testing.T, result *entity.Project)
	}{
		{
			name:      "successful get",
			actorID:   validActorID,
			wsID:      validWorkspaceID,
			projectID: validProjectID,
			setupMocks: func(wsSvc *mockWorkspaceService, memSvc *mockMemberService, projSvc *mockProjectService, _ *mockWorkspaceProjectService) {
				wsSvc.getWorkspaceByIDFn = func(_ context.Context, _ entity.WorkspaceID) (*entity.Workspace, error) {
					return activeWorkspace, nil
				}
				memSvc.getMemberByWorkspaceAndUserIDFn = func(_ context.Context, _ entity.WorkspaceID, _ entity.UserID) (*entity.WorkspaceMember, error) {
					return activeMember, nil
				}
				projSvc.getProjectByIDFn = func(_ context.Context, _ entity.ProjectID) (*entity.Project, error) {
					return activeProject, nil
				}
			},
			wantErr: false,
			validate: func(t *testing.T, result *entity.Project) {
				assert.Equal(t, validProjectID, result.ID)
				assert.Equal(t, &validWorkspaceID, result.WorkspaceID)
				assert.Equal(t, "Existing Project", result.Name)
				assert.Equal(t, entity.ProjectStatusActive, result.Status)
			},
		},
		{
			name:      "workspace not found",
			actorID:   validActorID,
			wsID:      validWorkspaceID,
			projectID: validProjectID,
			setupMocks: func(wsSvc *mockWorkspaceService, _ *mockMemberService, _ *mockProjectService, _ *mockWorkspaceProjectService) {
				wsSvc.getWorkspaceByIDFn = func(_ context.Context, _ entity.WorkspaceID) (*entity.Workspace, error) {
					return nil, workspaceservice.ErrWorkspaceNotFound
				}
			},
			wantErr:   true,
			wantErrIs: ErrWorkspaceNotFound,
		},
		{
			name:      "member not found",
			actorID:   validActorID,
			wsID:      validWorkspaceID,
			projectID: validProjectID,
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
			name:      "project not found",
			actorID:   validActorID,
			wsID:      validWorkspaceID,
			projectID: validProjectID,
			setupMocks: func(wsSvc *mockWorkspaceService, memSvc *mockMemberService, projSvc *mockProjectService, _ *mockWorkspaceProjectService) {
				wsSvc.getWorkspaceByIDFn = func(_ context.Context, _ entity.WorkspaceID) (*entity.Workspace, error) {
					return activeWorkspace, nil
				}
				memSvc.getMemberByWorkspaceAndUserIDFn = func(_ context.Context, _ entity.WorkspaceID, _ entity.UserID) (*entity.WorkspaceMember, error) {
					return activeMember, nil
				}
				projSvc.getProjectByIDFn = func(_ context.Context, _ entity.ProjectID) (*entity.Project, error) {
					return nil, projectservice.ErrProjectNotFound
				}
			},
			wantErr:   true,
			wantErrIs: ErrProjectNotFound,
		},
		{
			name:      "project failed to get",
			actorID:   validActorID,
			wsID:      validWorkspaceID,
			projectID: validProjectID,
			setupMocks: func(wsSvc *mockWorkspaceService, memSvc *mockMemberService, projSvc *mockProjectService, _ *mockWorkspaceProjectService) {
				wsSvc.getWorkspaceByIDFn = func(_ context.Context, _ entity.WorkspaceID) (*entity.Workspace, error) {
					return activeWorkspace, nil
				}
				memSvc.getMemberByWorkspaceAndUserIDFn = func(_ context.Context, _ entity.WorkspaceID, _ entity.UserID) (*entity.WorkspaceMember, error) {
					return activeMember, nil
				}
				projSvc.getProjectByIDFn = func(_ context.Context, _ entity.ProjectID) (*entity.Project, error) {
					return nil, errors.New("database connection failed")
				}
			},
			wantErr:   true,
			wantErrIs: ErrProjectFailedToGet,
		},
		{
			name:      "workspace inactive",
			actorID:   validActorID,
			wsID:      validWorkspaceID,
			projectID: validProjectID,
			setupMocks: func(wsSvc *mockWorkspaceService, memSvc *mockMemberService, projSvc *mockProjectService, _ *mockWorkspaceProjectService) {
				wsSvc.getWorkspaceByIDFn = func(_ context.Context, _ entity.WorkspaceID) (*entity.Workspace, error) {
					return pausedWorkspace, nil
				}
				memSvc.getMemberByWorkspaceAndUserIDFn = func(_ context.Context, _ entity.WorkspaceID, _ entity.UserID) (*entity.WorkspaceMember, error) {
					return activeMember, nil
				}
				projSvc.getProjectByIDFn = func(_ context.Context, _ entity.ProjectID) (*entity.Project, error) {
					return activeProject, nil
				}
			},
			wantErr:   true,
			wantErrIs: ErrWorkspaceInactive,
		},
		{
			name:      "member inactive",
			actorID:   validActorID,
			wsID:      validWorkspaceID,
			projectID: validProjectID,
			setupMocks: func(wsSvc *mockWorkspaceService, memSvc *mockMemberService, projSvc *mockProjectService, _ *mockWorkspaceProjectService) {
				wsSvc.getWorkspaceByIDFn = func(_ context.Context, _ entity.WorkspaceID) (*entity.Workspace, error) {
					return activeWorkspace, nil
				}
				memSvc.getMemberByWorkspaceAndUserIDFn = func(_ context.Context, _ entity.WorkspaceID, _ entity.UserID) (*entity.WorkspaceMember, error) {
					return pausedMember, nil
				}
				projSvc.getProjectByIDFn = func(_ context.Context, _ entity.ProjectID) (*entity.Project, error) {
					return activeProject, nil
				}
			},
			wantErr:   true,
			wantErrIs: ErrMemberInactive,
		},
		{
			name:      "project inactive",
			actorID:   validActorID,
			wsID:      validWorkspaceID,
			projectID: validProjectID,
			setupMocks: func(wsSvc *mockWorkspaceService, memSvc *mockMemberService, projSvc *mockProjectService, _ *mockWorkspaceProjectService) {
				wsSvc.getWorkspaceByIDFn = func(_ context.Context, _ entity.WorkspaceID) (*entity.Workspace, error) {
					return activeWorkspace, nil
				}
				memSvc.getMemberByWorkspaceAndUserIDFn = func(_ context.Context, _ entity.WorkspaceID, _ entity.UserID) (*entity.WorkspaceMember, error) {
					return activeMember, nil
				}
				projSvc.getProjectByIDFn = func(_ context.Context, _ entity.ProjectID) (*entity.Project, error) {
					return pausedProject, nil
				}
			},
			wantErr:   true,
			wantErrIs: ErrProjectInactive,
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
			result, err := uc.GetProject(context.Background(), tt.actorID, tt.wsID, tt.projectID)

			if tt.wantErr {
				require.Error(t, err)
				if tt.wantErrIs != nil {
					assert.ErrorIs(t, err, tt.wantErrIs)
				}
				assert.Nil(t, result)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, result)
			if tt.validate != nil {
				tt.validate(t, result)
			}
		})
	}
}
