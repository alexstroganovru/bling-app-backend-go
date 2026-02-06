package workspaceservice

import (
	"strings"
	"testing"

	"blink-backend/pkg/slugify"

	"blink-backend/internal/entity"
)

func TestValidateName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		// Valid inputs
		{"valid name", "My Workspace", false},
		{"valid with numbers", "Workspace 123", false},
		{"single character", "A", false},
		{"max length (255)", strings.Repeat("a", 255), false},

		// Invalid — empty/whitespace
		{"empty string", "", true},
		{"only spaces", "   ", true},
		{"only tabs", "\t\t", true},

		// Invalid — too long
		{"256 characters", strings.Repeat("a", 256), true},
		{"300 characters", strings.Repeat("b", 300), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateName(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateName(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestValidateName_ErrorTypes(t *testing.T) {
	err := ValidateName("")
	if err != ErrNameTooShort {
		t.Errorf("ValidateName(\"\") = %v, want ErrNameTooShort", err)
	}

	err = ValidateName(strings.Repeat("a", 256))
	if err != ErrNameTooLong {
		t.Errorf("ValidateName(256 chars) = %v, want ErrNameTooLong", err)
	}
}

func TestValidateSlug(t *testing.T) {
	tests := []struct {
		name    string
		slug    string
		wantErr bool
	}{
		// Valid slugs
		{
			name:    "valid slug",
			slug:    "my-workspace",
			wantErr: false,
		},
		{
			name:    "valid with numbers",
			slug:    "workspace-123",
			wantErr: false,
		},

		// Invalid format
		{
			name:    "too short",
			slug:    "a",
			wantErr: true,
		},
		{
			name:    "starts with hyphen",
			slug:    "-workspace",
			wantErr: true,
		},
		{
			name:    "contains underscore",
			slug:    "work_space",
			wantErr: true,
		},

		// Reserved slugs
		{
			name:    "reserved admin",
			slug:    "admin",
			wantErr: true,
		},
		{
			name:    "reserved api",
			slug:    "api",
			wantErr: true,
		},
		{
			name:    "reserved www",
			slug:    "www",
			wantErr: true,
		},
		{
			name:    "reserved dashboard",
			slug:    "dashboard",
			wantErr: true,
		},

		// UUID format
		{
			name:    "uuid format not allowed",
			slug:    "550e8400-e29b-41d4-a716-446655440000",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSlug(tt.slug)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateSlug() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestWorkspaceSlugRequirements(t *testing.T) {
	req := workspaceSlugRequirements()

	if req.MinLength != 2 {
		t.Errorf("MinLength = %d, want 2", req.MinLength)
	}

	if req.MaxLength != 63 {
		t.Errorf("MaxLength = %d, want 63", req.MaxLength)
	}

	if req.AllowUUID {
		t.Error("AllowUUID should be false")
	}

	if req.ReservedSlugs == nil {
		t.Error("ReservedSlugs should not be nil")
	}

	// Check some reserved slugs
	expectedReserved := []string{"admin", "api", "www", "auth", "login"}
	for _, slug := range expectedReserved {
		if !req.ReservedSlugs[slug] {
			t.Errorf("%s should be in reserved slugs", slug)
		}
	}
}

func TestWorkspaceReservedSlugs(t *testing.T) {
	reserved := workspaceReservedSlugs()

	if reserved == nil {
		t.Fatal("workspaceReservedSlugs() should not return nil")
	}

	// Test that common system slugs are reserved
	commonReserved := []string{
		"www", "api", "admin", "app", "auth",
		"login", "register", "dashboard", "settings",
		"static", "assets", "public", "cdn",
		"staging", "dev", "test",
	}

	for _, slug := range commonReserved {
		if !reserved[slug] {
			t.Errorf("%s should be in reserved slugs", slug)
		}
	}

	// Test that count matches expected
	if len(reserved) != len(commonReserved) {
		t.Errorf("Expected %d reserved slugs, got %d", len(commonReserved), len(reserved))
	}
}

func TestValidateSlugWithReservedError(t *testing.T) {
	err := ValidateSlug("admin")
	if err == nil {
		t.Error("ValidateSlug(admin) should return error")
	}

	if err != slugify.ErrReservedSlug {
		t.Errorf("Expected ErrReservedSlug, got %v", err)
	}
}

func TestValidateSlugWithInvalidFormat(t *testing.T) {
	err := ValidateSlug("-invalid")
	if err == nil {
		t.Error("ValidateSlug(-invalid) should return error")
	}

	if err != slugify.ErrInvalidSlug {
		t.Errorf("Expected ErrInvalidSlug, got %v", err)
	}
}

func TestValidateStatus(t *testing.T) {
	tests := []struct {
		name   string
		status entity.WorkspaceStatus
		want   bool
	}{
		// Valid statuses
		{
			name:   "valid ACTIVE status",
			status: entity.WorkspaceStatusActive,
			want:   true,
		},
		{
			name:   "valid PAUSE status",
			status: entity.WorkspaceStatusPause,
			want:   true,
		},
		{
			name:   "valid STOP status",
			status: entity.WorkspaceStatusStop,
			want:   true,
		},
		{
			name:   "valid BAN status",
			status: entity.WorkspaceStatusBan,
			want:   true,
		},

		// Invalid statuses
		{
			name:   "empty status",
			status: "",
			want:   false,
		},
		{
			name:   "lowercase active",
			status: "active",
			want:   false,
		},
		{
			name:   "unknown status",
			status: "UNKNOWN",
			want:   false,
		},
		{
			name:   "random string",
			status: "random-status",
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidateStatus(tt.status)
			if got != tt.want {
				t.Errorf("ValidateStatus(%q) = %v, want %v", tt.status, got, tt.want)
			}
		})
	}
}

func TestValidateStatus_AllValidStatuses(t *testing.T) {
	validStatuses := []entity.WorkspaceStatus{
		entity.WorkspaceStatusActive,
		entity.WorkspaceStatusPause,
		entity.WorkspaceStatusStop,
		entity.WorkspaceStatusBan,
	}

	for _, status := range validStatuses {
		if !ValidateStatus(status) {
			t.Errorf("ValidateStatus(%q) should return true for valid status", status)
		}
	}
}
