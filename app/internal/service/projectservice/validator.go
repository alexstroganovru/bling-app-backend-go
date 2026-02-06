package projectservice

import (
	"errors"
	"strings"

	"blink-backend/pkg/slugify"

	"blink-backend/internal/entity"
)

var (
	ErrNameTooShort = errors.New("project name must be at least 1 character")
	ErrNameTooLong  = errors.New("project name must be at most 255 characters")
)

// validStatuses is a package-level map for O(1) status lookups
var validStatuses = map[entity.ProjectStatus]bool{
	entity.ProjectStatusActive: true,
	entity.ProjectStatusPause:  true,
	entity.ProjectStatusStop:   true,
	entity.ProjectStatusBan:    true,
}

// projectSlugRequirements returns validation requirements for project slugs
func projectSlugRequirements() slugify.Requirements {
	return slugify.Requirements{
		MinLength: 2,
		MaxLength: 63,
		AllowUUID: false,
	}
}

// ValidateName validates a project name
func ValidateName(name string) error {
	trimmed := strings.TrimSpace(name)
	if len(trimmed) < 1 {
		return ErrNameTooShort
	}
	if len(trimmed) > 255 {
		return ErrNameTooLong
	}
	return nil
}

// ValidateSlug validates a project slug
func ValidateSlug(slug string) error {
	return slugify.ValidateSlugWithRequirements(slug, projectSlugRequirements())
}

// ValidateStatus checks if the status is one of the valid project statuses
func ValidateStatus(status entity.ProjectStatus) bool {
	return validStatuses[status]
}
