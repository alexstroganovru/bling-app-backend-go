package slugify

import (
	"regexp"
	"strings"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

func TestSlugifyProperties(t *testing.T) {
	properties := gopter.NewProperties(nil)

	// Property: Generated slug should always be valid (lowercase, alphanumeric, hyphens)
	properties.Property("generated slug is always valid format", prop.ForAll(
		func(input string) bool {
			slug := GenerateSlug(input)

			// If input results in empty slug (e.g. only special chars), it generates a random one
			// which should still be valid

			// Check lowercase
			if slug != strings.ToLower(slug) {
				return false
			}

			// Check allowed characters (alphanumeric and hyphens)
			match, _ := regexp.MatchString("^[a-z0-9-]+$", slug)
			return match
		},
		gen.AnyString(),
	))

	// Property: Generated slug should not contain spaces
	properties.Property("generated slug contains no spaces", prop.ForAll(
		func(input string) bool {
			slug := GenerateSlug(input)
			return !strings.Contains(slug, " ")
		},
		gen.AnyString(),
	))

	// Property: Idempotency - slugifying a slug should result in the same slug
	// Note: This is only true if the input was already a valid slug or close to it.
	// A better property might be that slugifying the output of GenerateSlug returns the same output.
	properties.Property("slug generation is idempotent on result", prop.ForAll(
		func(input string) bool {
			slug1 := GenerateSlug(input)
			slug2 := GenerateSlug(slug1)
			return slug1 == slug2
		},
		gen.AnyString(),
	))

	// Property: ValidateSlug should accept generated slugs (unless they are too short/long or reserved)
	// Note: GenerateSlug might produce slugs that are too short (e.g. 1 char) or too long,
	// or reserved. So we can't guarantee ValidateSlug(GenerateSlug(x)) is always nil.
	// However, we can check that if ValidateSlug returns nil, the format is definitely correct.

	// Property: ValidateSlug is case insensitive
	properties.Property("ValidateSlug is case insensitive", prop.ForAll(
		func(s string) bool {
			// If the lowercase version is valid, the original (mixed case) should also be valid
			// because ValidateSlug normalizes to lowercase.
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

	properties.TestingRun(t)
}

func TestValidateSlugProperties(t *testing.T) {
	properties := gopter.NewProperties(nil)

	// Property: Valid slugs should pass validation (within length limits)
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

			// Ensure it doesn't start/end with hyphen (though we stripped them above)
			// and is not reserved.
			if IsReserved(slug) {
				return true
			}

			return ValidateSlug(slug) == nil
		},
		gen.AlphaString(),
	))

	properties.TestingRun(t)
}
