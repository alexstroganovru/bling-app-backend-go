package userservice

import (
	"errors"
	"regexp"
	"unicode/utf8"

	"blink-backend/pkg/password"
)

var (
	// Username must be 3-50 characters, alphanumeric with underscores/hyphens
	usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
)

// ValidateUsername validates username format according to business rules
func ValidateUsername(username string) error {
	length := utf8.RuneCountInString(username)

	if length < 3 {
		return errors.New("username must be at least 3 characters")
	}

	if length > 50 {
		return errors.New("username must not exceed 50 characters")
	}

	if !usernameRegex.MatchString(username) {
		return errors.New("username can only contain letters, numbers, underscores, and hyphens")
	}

	return nil
}

// ValidatePassword validates password format according to business rules
func ValidatePassword(psw string) error {
	return password.ValidatePassword(psw)
}
