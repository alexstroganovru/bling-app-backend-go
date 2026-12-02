package workspaceservice

import (
	"regexp"
	"strings"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"

	"blink-backend/internal/entity"
)

func TestValidateNameProperties(t *testing.T) {
	properties := gopter.NewProperties(nil)

	// Property: non-empty trimmed strings within length pass validation
	properties.Property("valid names pass validation", prop.ForAll(
		func(s string) bool {
			trimmed := strings.TrimSpace(s)
			if len(trimmed) >= 1 && len(trimmed) <= 255 {
				return ValidateName(s) == nil
			}
			return true
		},
		gen.AlphaString(),
	))

	// Property: empty or whitespace-only strings fail validation
	properties.Property("whitespace-only strings fail validation", prop.ForAll(
		func(n int) bool {
			if n <= 0 {
				return true
			}
			if n > 100 {
				n = 100
			}
			spaces := strings.Repeat(" ", n)
			return ValidateName(spaces) != nil
		},
		gen.IntRange(1, 100),
	))

	// Property: strings over 255 chars fail validation
	properties.Property("too long names fail validation", prop.ForAll(
		func(n int) bool {
			name := strings.Repeat("a", n)
			if n > 255 {
				return ValidateName(name) != nil
			}
			return true
		},
		gen.IntRange(256, 500),
	))

	properties.TestingRun(t)
}

func TestValidateSlugProperties(t *testing.T) {
	properties := gopter.NewProperties(nil)

	// Property: ValidateSlug is case insensitive
	properties.Property("ValidateSlug is case insensitive", prop.ForAll(
		func(s string) bool {
			// If the lowercase version is valid, the mixed case version should also be valid
			// because ValidateSlug should normalize to lowercase
			if ValidateSlug(strings.ToLower(s)) == nil {
				return ValidateSlug(s) == nil
			}
			return true
		},
		gen.AlphaString(),
	))

	// Property: ValidateSlug rejects spaces
	properties.Property("ValidateSlug rejects spaces", prop.ForAll(
		func(s string) bool {
			if !strings.Contains(s, " ") {
				return true
			}
			return ValidateSlug(s) != nil
		},
		gen.AnyString(),
	))

	// Property: Valid slugs within constraints should pass validation
	properties.Property("valid slugs pass validation", prop.ForAll(
		func(s string) bool {
			// Generate a valid slug component
			if len(s) == 0 {
				return true
			}
			slug := strings.ToLower(s)
			// Remove invalid chars to ensure we have a candidate for a valid slug
			reg := regexp.MustCompile(`[^a-z0-9]`)
			slug = reg.ReplaceAllString(slug, "")

			if len(slug) < 2 || len(slug) > 63 {
				return true // Skip if length is invalid
			}

			// Check if reserved
			reserved := workspaceReservedSlugs()
			if reserved[slug] {
				return true
			}

			return ValidateSlug(slug) == nil
		},
		gen.AlphaString(),
	))

	// Property: Slugs with invalid characters should fail validation
	properties.Property("slugs with invalid characters fail validation", prop.ForAll(
		func(s string) bool {
			// If the string contains invalid characters and is non-empty, it should fail
			invalidChars := regexp.MustCompile(`[^a-z0-9-]`)
			if invalidChars.MatchString(s) && len(s) > 0 {
				return ValidateSlug(s) != nil
			}
			return true
		},
		gen.AnyString(),
	))

	// Property: Too short slugs should fail validation
	properties.Property("too short slugs fail validation", prop.ForAll(
		func(s string) bool {
			if len(s) < 2 && len(s) > 0 {
				return ValidateSlug(s) != nil
			}
			return true
		},
		gen.RegexMatch("[a-z0-9-]"),
	))

	// Property: Too long slugs should fail validation
	properties.Property("too long slugs fail validation", prop.ForAll(
		func(s string) bool {
			if len(s) > 63 {
				return ValidateSlug(s) != nil
			}
			return true
		},
		gen.RegexMatch("[a-z0-9-]{64,100}"),
	))

	// Property: Reserved slugs should fail validation
	properties.Property("reserved slugs fail validation", prop.ForAll(
		func(dummy bool) bool {
			reserved := workspaceReservedSlugs()
			for slug := range reserved {
				if ValidateSlug(slug) == nil {
					return false
				}
			}
			return true
		},
		gen.Const(true),
	))

	properties.TestingRun(t)
}

func TestWorkspaceSlugRequirementsProperties(t *testing.T) {
	properties := gopter.NewProperties(nil)

	// Property: Requirements should be consistent
	properties.Property("requirements are consistent", prop.ForAll(
		func(dummy bool) bool {
			req := workspaceSlugRequirements()

			// MinLength should be positive and less than MaxLength
			if req.MinLength <= 0 || req.MinLength >= req.MaxLength {
				return false
			}

			// MaxLength should be reasonable (DNS limit is 63)
			if req.MaxLength > 63 {
				return false
			}

			// ReservedSlugs should not be nil
			if req.ReservedSlugs == nil {
				return false
			}

			// AllowUUID should be false for workspaces
			if req.AllowUUID {
				return false
			}

			return true
		},
		gen.Const(true),
	))

	properties.TestingRun(t)
}

func TestValidateStatusProperties(t *testing.T) {
	properties := gopter.NewProperties(nil)

	// Property: All defined statuses are valid
	properties.Property("all defined statuses are valid", prop.ForAll(
		func(dummy bool) bool {
			validStatuses := []entity.WorkspaceStatus{
				entity.WorkspaceStatusActive,
				entity.WorkspaceStatusPause,
				entity.WorkspaceStatusStop,
				entity.WorkspaceStatusBan,
			}

			for _, status := range validStatuses {
				if !ValidateStatus(status) {
					return false
				}
			}
			return true
		},
		gen.Const(true),
	))

	// Property: Random strings are invalid statuses
	properties.Property("random strings are invalid statuses", prop.ForAll(
		func(s string) bool {
			status := entity.WorkspaceStatus(s)

			// Skip if it happens to match a valid status
			validStatuses := []entity.WorkspaceStatus{
				entity.WorkspaceStatusActive,
				entity.WorkspaceStatusPause,
				entity.WorkspaceStatusStop,
				entity.WorkspaceStatusBan,
			}

			for _, valid := range validStatuses {
				if status == valid {
					return true
				}
			}

			return !ValidateStatus(status)
		},
		gen.AnyString(),
	))

	// Property: ValidateStatus is case sensitive
	properties.Property("ValidateStatus is case sensitive", prop.ForAll(
		func(dummy bool) bool {
			// Lowercase versions should be invalid
			lowercaseStatuses := []entity.WorkspaceStatus{
				"active",
				"pause",
				"stop",
				"ban",
			}

			for _, status := range lowercaseStatuses {
				if ValidateStatus(status) {
					return false
				}
			}
			return true
		},
		gen.Const(true),
	))

	// Property: Empty status is invalid
	properties.Property("empty status is invalid", prop.ForAll(
		func(dummy bool) bool {
			return !ValidateStatus("")
		},
		gen.Const(true),
	))

	properties.TestingRun(t)
}
