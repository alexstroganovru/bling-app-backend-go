package projectservice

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

	// Property: ValidateSlug is case insensitive (normalizes to lowercase)
	properties.Property("ValidateSlug is case insensitive", prop.ForAll(
		func(s string) bool {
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
			if len(s) == 0 {
				return true
			}
			slug := strings.ToLower(s)
			reg := regexp.MustCompile(`[^a-z0-9]`)
			slug = reg.ReplaceAllString(slug, "")

			if len(slug) < 2 || len(slug) > 63 {
				return true
			}

			return ValidateSlug(slug) == nil
		},
		gen.AlphaString(),
	))

	// Property: Slugs with invalid characters should fail validation
	properties.Property("slugs with invalid characters fail validation", prop.ForAll(
		func(s string) bool {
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

	properties.TestingRun(t)
}

func TestProjectSlugRequirementsProperties(t *testing.T) {
	properties := gopter.NewProperties(nil)

	// Property: Requirements should be consistent
	properties.Property("requirements are consistent", prop.ForAll(
		func(dummy bool) bool {
			req := projectSlugRequirements()

			if req.MinLength <= 0 || req.MinLength >= req.MaxLength {
				return false
			}

			if req.MaxLength > 63 {
				return false
			}

			// Projects have no reserved slugs
			if req.ReservedSlugs != nil {
				return false
			}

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

	// Property: all defined statuses are valid
	properties.Property("all defined statuses are valid", prop.ForAll(
		func(dummy bool) bool {
			for _, status := range []entity.ProjectStatus{
				entity.ProjectStatusActive,
				entity.ProjectStatusPause,
				entity.ProjectStatusStop,
				entity.ProjectStatusBan,
			} {
				if !ValidateStatus(status) {
					return false
				}
			}
			return true
		},
		gen.Const(true),
	))

	// Property: random strings are invalid statuses
	properties.Property("random strings are invalid statuses", prop.ForAll(
		func(s string) bool {
			status := entity.ProjectStatus(s)
			for _, valid := range []entity.ProjectStatus{
				entity.ProjectStatusActive,
				entity.ProjectStatusPause,
				entity.ProjectStatusStop,
				entity.ProjectStatusBan,
			} {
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
			lowercaseStatuses := []entity.ProjectStatus{
				"active", "pause", "stop", "ban",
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

	// Property: empty status is invalid
	properties.Property("empty status is invalid", prop.ForAll(
		func(dummy bool) bool {
			return !ValidateStatus("")
		},
		gen.Const(true),
	))

	properties.TestingRun(t)
}
