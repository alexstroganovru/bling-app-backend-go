package slugify

import (
	"strings"
	"testing"
)

// TestGenerate verifies slug generation functionality
func TestGenerate(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		length   []int
		want     string
		validate bool // should result be validated
	}{
		{
			name:     "simple text",
			input:    "My Workspace",
			want:     "my-workspace",
			validate: true,
		},
		{
			name:     "with underscores",
			input:    "my_workspace_name",
			want:     "my-workspace-name",
			validate: true,
		},
		{
			name:     "with special characters",
			input:    "Hello World!!!",
			want:     "hello-world",
			validate: true,
		},
		{
			name:     "multiple spaces",
			input:    "My   New   Workspace",
			want:     "my-new-workspace",
			validate: true,
		},
		{
			name:     "leading and trailing spaces",
			input:    "  workspace  ",
			want:     "workspace",
			validate: true,
		},
		{
			name:     "mixed case",
			input:    "MyWorkSpace123",
			want:     "myworkspace123",
			validate: true,
		},
		{
			name:     "already valid slug",
			input:    "my-workspace",
			want:     "my-workspace",
			validate: true,
		},
		{
			name:     "numbers and hyphens",
			input:    "test-123-456",
			want:     "test-123-456",
			validate: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GenerateSlug(tt.input, tt.length...)
			if got != tt.want {
				t.Errorf("GenerateSlug() = %v, want %v", got, tt.want)
			}

			// ValidateSlug the result if needed
			if tt.validate {
				if err := ValidateSlug(got); err != nil {
					t.Errorf("Generated slug is invalid: %v", err)
				}
			}
		})
	}
}

// TestGenerateEmpty verifies slug generation with empty input
func TestGenerateEmpty(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		length []int
	}{
		{
			name:   "empty string default length",
			input:  "",
			length: nil,
		},
		{
			name:   "empty string custom length",
			input:  "",
			length: []int{10},
		},
		{
			name:   "whitespace only",
			input:  "   ",
			length: nil,
		},
		{
			name:   "special chars only",
			input:  "!@#$%^&*()",
			length: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GenerateSlug(tt.input, tt.length...)

			// Should generate random string
			if got == "" {
				t.Error("GenerateSlug() should not return empty string")
			}

			// Check length
			expectedLen := defaultRandomLength
			if len(tt.length) > 0 && tt.length[0] > 0 {
				expectedLen = tt.length[0]
			}

			if len(got) != expectedLen {
				t.Errorf("GenerateSlug() length = %d, want %d", len(got), expectedLen)
			}

			// Should be valid hex characters
			for _, c := range got {
				if !strings.ContainsRune("0123456789abcdef", c) {
					t.Errorf("GenerateSlug() contains non-hex character: %c", c)
				}
			}
		})
	}
}

// TestGenerateConsistency verifies slug generation consistency
func TestGenerateConsistency(t *testing.T) {
	input := "My Test Workspace"

	// GenerateSlug multiple times with same input
	result1 := GenerateSlug(input)
	result2 := GenerateSlug(input)
	result3 := GenerateSlug(input)

	// Should always produce same result for same input
	if result1 != result2 || result2 != result3 {
		t.Errorf("GenerateSlug() not consistent: %s, %s, %s", result1, result2, result3)
	}
}

// TestGenerateRandomness verifies slug generation randomness
func TestGenerateRandomness(t *testing.T) {
	// GenerateSlug multiple random slugs
	results := make(map[string]bool)

	for i := 0; i < 100; i++ {
		slug := GenerateSlug("")
		results[slug] = true
	}

	// Should generate unique values (at least 90% unique)
	if len(results) < 90 {
		t.Errorf("GenerateSlug() not random enough: only %d unique values out of 100", len(results))
	}
}

// TestValidateSlug verifies slug validation functionality
func TestValidateSlug(t *testing.T) {
	tests := []struct {
		name    string
		slug    string
		wantErr error
	}{
		// Valid slugs
		{
			name:    "valid slug lowercase",
			slug:    "my-workspace",
			wantErr: nil,
		},
		{
			name:    "valid slug with numbers",
			slug:    "workspace-123",
			wantErr: nil,
		},
		{
			name:    "valid slug alphanumeric",
			slug:    "abc123",
			wantErr: nil,
		},
		{
			name:    "valid slug minimum length",
			slug:    "ab",
			wantErr: nil,
		},
		{
			name:    "valid slug maximum length",
			slug:    "a123456789012345678901234567890123456789012345678901234567890bc",
			wantErr: nil,
		},

		// Invalid length
		{
			name:    "too short",
			slug:    "a",
			wantErr: ErrInvalidSlugLength,
		},
		{
			name:    "too long",
			slug:    "a1234567890123456789012345678901234567890123456789012345678901234",
			wantErr: ErrInvalidSlugLength,
		},

		// Invalid format
		{
			name:    "starts with hyphen",
			slug:    "-workspace",
			wantErr: ErrInvalidSlug,
		},
		{
			name:    "ends with hyphen",
			slug:    "workspace-",
			wantErr: ErrInvalidSlug,
		},
		{
			name:    "special characters",
			slug:    "work_space",
			wantErr: ErrInvalidSlug,
		},
		{
			name:    "spaces",
			slug:    "my workspace",
			wantErr: ErrInvalidSlug,
		},

		// Valid slugs (no reserved slugs in default requirements)
		{
			name:    "admin is valid with default requirements",
			slug:    "admin",
			wantErr: nil,
		},
		{
			name:    "api is valid with default requirements",
			slug:    "api",
			wantErr: nil,
		},
		{
			name:    "www is valid with default requirements",
			slug:    "www",
			wantErr: nil,
		},

		// UUID format
		{
			name:    "uuid format",
			slug:    "550e8400-e29b-41d4-a716-446655440000",
			wantErr: ErrSlugCannotBeUUID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSlug(tt.slug)
			if err != tt.wantErr {
				t.Errorf("ValidateSlug() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestIsReserved verifies reserved slug functionality
func TestIsReserved(t *testing.T) {
	tests := []struct {
		name string
		slug string
		want bool
	}{
		{
			name: "admin is not reserved in default requirements",
			slug: "admin",
			want: false,
		},
		{
			name: "API is not reserved in default requirements",
			slug: "API",
			want: false,
		},
		{
			name: "any slug is not reserved in default requirements",
			slug: "my-workspace",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsReserved(tt.slug); got != tt.want {
				t.Errorf("IsReserved() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestValidateSlugWithRequirements verifies slug validation with custom requirements
func TestValidateSlugWithRequirements(t *testing.T) {
	tests := []struct {
		name         string
		slug         string
		requirements Requirements
		wantErr      error
	}{
		{
			name: "custom min length",
			slug: "a",
			requirements: Requirements{
				MinLength:     1,
				MaxLength:     63,
				ReservedSlugs: nil,
				AllowUUID:     false,
			},
			wantErr: nil,
		},
		{
			name: "custom max length",
			slug: "very-long-slug-name-that-exceeds-normal-limits-but-should-pass",
			requirements: Requirements{
				MinLength:     2,
				MaxLength:     100,
				ReservedSlugs: nil,
				AllowUUID:     false,
			},
			wantErr: nil,
		},
		{
			name: "custom reserved slugs",
			slug: "custom-reserved",
			requirements: Requirements{
				MinLength: 2,
				MaxLength: 63,
				ReservedSlugs: map[string]bool{
					"custom-reserved": true,
				},
				AllowUUID: false,
			},
			wantErr: ErrReservedSlug,
		},
		{
			name: "allow UUID",
			slug: "550e8400-e29b-41d4-a716-446655440000",
			requirements: Requirements{
				MinLength:     2,
				MaxLength:     63,
				ReservedSlugs: nil,
				AllowUUID:     true,
			},
			wantErr: nil,
		},
		{
			name: "no reserved slugs",
			slug: "admin",
			requirements: Requirements{
				MinLength:     2,
				MaxLength:     63,
				ReservedSlugs: nil,
				AllowUUID:     false,
			},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSlugWithRequirements(tt.slug, tt.requirements)
			if err != tt.wantErr {
				t.Errorf("ValidateSlugWithRequirements() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestDefaultRequirements verifies default requirements
func TestDefaultRequirements(t *testing.T) {
	req := DefaultRequirements()

	if req.MinLength != 2 {
		t.Errorf("MinLength = %d, want 2", req.MinLength)
	}

	if req.MaxLength != 63 {
		t.Errorf("MaxLength = %d, want 63", req.MaxLength)
	}

	if req.AllowUUID != false {
		t.Errorf("AllowUUID = %v, want false", req.AllowUUID)
	}

	if req.ReservedSlugs != nil {
		t.Errorf("ReservedSlugs should be nil, got %v", req.ReservedSlugs)
	}
}
