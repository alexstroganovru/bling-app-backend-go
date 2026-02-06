package projectservice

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
		{"valid name", "My Project", false},
		{"valid with numbers", "Project 123", false},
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
			slug:    "my-project",
			wantErr: false,
		},
		{
			name:    "valid with numbers",
			slug:    "project-123",
			wantErr: false,
		},
		{
			name:    "minimum length (2 chars)",
			slug:    "ab",
			wantErr: false,
		},
		{
			name:    "max length (63 chars)",
			slug:    strings.Repeat("a", 63),
			wantErr: false,
		},

		// Invalid — length
		{
			name:    "too short (1 char)",
			slug:    "a",
			wantErr: true,
		},
		{
			name:    "too long (64 chars)",
			slug:    strings.Repeat("a", 64),
			wantErr: true,
		},

		// Invalid — format
		{
			name:    "starts with hyphen",
			slug:    "-project",
			wantErr: true,
		},
		{
			name:    "ends with hyphen",
			slug:    "project-",
			wantErr: true,
		},
		{
			name:    "contains underscore",
			slug:    "my_project",
			wantErr: true,
		},
		{
			name:    "uppercase is normalized to lowercase",
			slug:    "My-Project",
			wantErr: false,
		},
		{
			name:    "contains spaces",
			slug:    "my project",
			wantErr: true,
		},
		{
			name:    "empty string",
			slug:    "",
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
				t.Errorf("ValidateSlug(%q) error = %v, wantErr %v", tt.slug, err, tt.wantErr)
			}
		})
	}
}

func TestValidateSlugErrorTypes(t *testing.T) {
	err := ValidateSlug("a")
	if err != slugify.ErrInvalidSlugLength {
		t.Errorf("ValidateSlug(\"a\") = %v, want ErrInvalidSlugLength", err)
	}

	err = ValidateSlug("-invalid")
	if err != slugify.ErrInvalidSlug {
		t.Errorf("ValidateSlug(\"-invalid\") = %v, want ErrInvalidSlug", err)
	}

	err = ValidateSlug("550e8400-e29b-41d4-a716-446655440000")
	if err != slugify.ErrSlugCannotBeUUID {
		t.Errorf("ValidateSlug(uuid) = %v, want ErrSlugCannotBeUUID", err)
	}
}

func TestProjectSlugRequirements(t *testing.T) {
	req := projectSlugRequirements()

	if req.MinLength != 2 {
		t.Errorf("MinLength = %d, want 2", req.MinLength)
	}

	if req.MaxLength != 63 {
		t.Errorf("MaxLength = %d, want 63", req.MaxLength)
	}

	if req.AllowUUID {
		t.Error("AllowUUID should be false")
	}

	if req.ReservedSlugs != nil {
		t.Error("ReservedSlugs should be nil for projects")
	}
}

func TestValidateStatus(t *testing.T) {
	tests := []struct {
		name   string
		status entity.ProjectStatus
		want   bool
	}{
		// Valid statuses
		{"valid ACTIVE", entity.ProjectStatusActive, true},
		{"valid PAUSE", entity.ProjectStatusPause, true},
		{"valid STOP", entity.ProjectStatusStop, true},
		{"valid BAN", entity.ProjectStatusBan, true},

		// Invalid statuses
		{"empty", "", false},
		{"lowercase active", "active", false},
		{"unknown", "UNKNOWN", false},
		{"archived", "ARCHIVED", false},
		{"random string", "random-status", false},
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

func TestValidateStatus_AllValid(t *testing.T) {
	validStatuses := []entity.ProjectStatus{
		entity.ProjectStatusActive,
		entity.ProjectStatusPause,
		entity.ProjectStatusStop,
		entity.ProjectStatusBan,
	}

	for _, status := range validStatuses {
		if !ValidateStatus(status) {
			t.Errorf("ValidateStatus(%q) should return true", status)
		}
	}
}
