package slugify

import (
	"errors"
	"regexp"
	"strings"
)

var (
	// slugRegex validates slug format (lowercase, alphanumeric, hyphens)
	slugRegex = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

	// uuidRegex identifies UUID format slugs (reserved for system use)
	uuidRegex = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

var (
	// ErrInvalidSlug indicates that the slug format is invalid
	ErrInvalidSlug = errors.New("invalid slug format")
	// ErrReservedSlug indicates that the slug is reserved
	ErrReservedSlug = errors.New("slug is reserved")
	// ErrSlugCannotBeUUID indicates that the slug cannot be a UUID
	ErrSlugCannotBeUUID = errors.New("slug cannot be a UUID")
	// ErrInvalidSlugLength indicates that the slug length is invalid
	ErrInvalidSlugLength = errors.New("slug must be 2-63 characters")
)

// Requirements defines slug validation requirements
type Requirements struct {
	MinLength     int
	MaxLength     int
	ReservedSlugs map[string]bool
	AllowUUID     bool
}

// DefaultRequirements returns the default slug validation requirements
// As specified in RFC 1123 subdomain standards:
// - Minimum 2 characters
// - Maximum 63 characters
// - No reserved slugs (should be defined at service level)
// - UUID format not allowed
func DefaultRequirements() Requirements {
	return Requirements{
		MinLength:     2,
		MaxLength:     63,
		ReservedSlugs: nil,
		AllowUUID:     false,
	}
}

// ValidateSlugWithRequirements validates a slug against the specified requirements
// Returns an error describing the first validation failure, or nil if valid
func ValidateSlugWithRequirements(slug string, requirements Requirements) error {
	// Convert to lowercase for consistent checking
	slug = strings.ToLower(slug)

	// Check length
	if len(slug) < requirements.MinLength || len(slug) > requirements.MaxLength {
		return ErrInvalidSlugLength
	}

	// Check format (lowercase letters, numbers, hyphens; must start/end with alphanumeric)
	if !slugRegex.MatchString(slug) {
		return ErrInvalidSlug
	}

	// Check if slug is reserved
	if requirements.ReservedSlugs != nil && requirements.ReservedSlugs[slug] {
		return ErrReservedSlug
	}

	// Check if slug matches UUID pattern (if not allowed)
	if !requirements.AllowUUID && uuidRegex.MatchString(slug) {
		return ErrSlugCannotBeUUID
	}

	return nil
}

// ValidateSlug validates a slug using default requirements
// This is a convenience function for the most common use case
func ValidateSlug(slug string) error {
	return ValidateSlugWithRequirements(slug, DefaultRequirements())
}

// IsReservedWithRequirements checks if a slug is in the specified reserved list
func IsReservedWithRequirements(slug string, requirements Requirements) bool {
	if requirements.ReservedSlugs == nil {
		return false
	}
	return requirements.ReservedSlugs[strings.ToLower(slug)]
}

// IsReserved checks if a slug is in the default reserved list
func IsReserved(slug string) bool {
	return IsReservedWithRequirements(slug, DefaultRequirements())
}
