package slugify

import (
	"crypto/rand"
	"encoding/hex"
	"regexp"
	"strings"
)

const defaultRandomLength = 5

// GenerateSlug converts a string to a URL-friendly slug
// If input is empty, generates a random string (default 5 characters)
// Optional length parameter sets the length of random string generation
func GenerateSlug(input string, length ...int) string {
	randomLength := defaultRandomLength
	if len(length) > 0 && length[0] > 0 {
		randomLength = length[0]
	}

	// If input is empty, generate random string
	if strings.TrimSpace(input) == "" {
		return GenerateRandomSlug(randomLength)
	}

	// Convert to lowercase
	slug := strings.ToLower(input)

	// Replace spaces and underscores with hyphens
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "_", "-")

	// Remove all non-alphanumeric characters except hyphens
	reg := regexp.MustCompile(`[^a-z0-9-]+`)
	slug = reg.ReplaceAllString(slug, "")

	// Replace multiple consecutive hyphens with a single hyphen
	reg = regexp.MustCompile(`-+`)
	slug = reg.ReplaceAllString(slug, "-")

	// Trim hyphens from the beginning and end
	slug = strings.Trim(slug, "-")

	// If after processing slug is empty, generate random string
	if slug == "" {
		return GenerateRandomSlug(randomLength)
	}

	return slug
}

// GenerateRandomSlug creates a random alphanumeric string of specified length
func GenerateRandomSlug(length ...int) string {
	randomLength := defaultRandomLength
	if len(length) > 0 && length[0] > 0 {
		randomLength = length[0]
	}

	bytes := make([]byte, (randomLength+1)/2)
	if _, err := rand.Read(bytes); err != nil {
		// Fallback to timestamp-based generation if crypto/rand fails
		return "slug-" + hex.EncodeToString([]byte{byte(randomLength)})
	}
	return hex.EncodeToString(bytes)[:randomLength]
}
