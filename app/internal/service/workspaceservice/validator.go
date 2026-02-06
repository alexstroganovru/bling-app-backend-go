package workspaceservice

import (
	"errors"
	"strings"

	"blink-backend/pkg/slugify"

	"blink-backend/internal/entity"
)

var (
	ErrNameTooShort = errors.New("workspace name must be at least 1 character")
	ErrNameTooLong  = errors.New("workspace name must be at most 255 characters")
)

// workspaceSlugRequirements returns validation requirements for workspace slugs
func workspaceSlugRequirements() slugify.Requirements {
	return slugify.Requirements{
		MinLength:     2,
		MaxLength:     63,
		ReservedSlugs: workspaceReservedSlugs(),
		AllowUUID:     false,
	}
}

// workspaceReservedSlugs returns the list of reserved slugs for workspaces
func workspaceReservedSlugs() map[string]bool {
	return map[string]bool{
		"www":       true,
		"api":       true,
		"admin":     true,
		"app":       true,
		"auth":      true,
		"login":     true,
		"register":  true,
		"dashboard": true,
		"settings":  true,
		"static":    true,
		"assets":    true,
		"public":    true,
		"cdn":       true,
		"staging":   true,
		"dev":       true,
		"test":      true,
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

// ValidateSlug validates a workspace slug according to RFC 1123 subdomain standards
func ValidateSlug(slug string) error {
	return slugify.ValidateSlugWithRequirements(slug, workspaceSlugRequirements())
}

// ValidateStatus checks if the status is one of the valid workspace statuses
func ValidateStatus(status entity.WorkspaceStatus) bool {
	validStatuses := []entity.WorkspaceStatus{
		entity.WorkspaceStatusActive,
		entity.WorkspaceStatusPause,
		entity.WorkspaceStatusStop,
		entity.WorkspaceStatusBan,
	}

	for _, validStatus := range validStatuses {
		if status == validStatus {
			return true
		}
	}
	return false
}
