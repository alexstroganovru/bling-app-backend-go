package password

import (
	"errors"
	"strings"
	"unicode"
)

var (
	ErrPasswordTooShort    = errors.New("password must be at least 8 characters long")
	ErrPasswordNoUppercase = errors.New("password must contain at least one uppercase letter")
	ErrPasswordNoLowercase = errors.New("password must contain at least one lowercase letter")
	ErrPasswordNoNumber    = errors.New("password must contain at least one number")
)

type PasswordRequirements struct {
	MinLength        int
	RequireUppercase bool
	RequireLowercase bool
	RequireNumber    bool
}

// DefaultRequirements returns the default password requirements
// As specified in the feature requirements:
// - Minimum 8 characters
// - At least one uppercase letter
// - At least one lowercase letter
// - At least one number
func DefaultRequirements() PasswordRequirements {
	return PasswordRequirements{
		MinLength:        8,
		RequireUppercase: true,
		RequireLowercase: true,
		RequireNumber:    true,
	}
}

// ValidatePasswordStrength validates a password against the specified requirements
// Returns an error describing the first validation failure, or nil if valid
func ValidatePasswordStrength(password string, requirements PasswordRequirements) error {
	// Check minimum length
	if len(password) < requirements.MinLength {
		return ErrPasswordTooShort
	}

	// Track character types found
	hasUpper := false
	hasLower := false
	hasNumber := false

	for _, char := range password {
		if unicode.IsUpper(char) {
			hasUpper = true
		}
		if unicode.IsLower(char) {
			hasLower = true
		}
		if unicode.IsNumber(char) {
			hasNumber = true
		}
	}

	// Validate uppercase requirement
	if requirements.RequireUppercase && !hasUpper {
		return ErrPasswordNoUppercase
	}

	// Validate lowercase requirement
	if requirements.RequireLowercase && !hasLower {
		return ErrPasswordNoLowercase
	}

	// Validate number requirement
	if requirements.RequireNumber && !hasNumber {
		return ErrPasswordNoNumber
	}

	return nil
}

// ValidatePassword validates a password using default requirements
// This is a convenience function for the most common use case
func ValidatePassword(password string) error {
	return ValidatePasswordStrength(password, DefaultRequirements())
}

// GetPasswordValidationError returns a user-friendly error message
// for password validation failures
func GetPasswordValidationError(err error) string {
	if err == nil {
		return ""
	}

	switch err {
	case ErrPasswordTooShort:
		return "Password must be at least 8 characters long"
	case ErrPasswordNoUppercase:
		return "Password must contain at least one uppercase letter"
	case ErrPasswordNoLowercase:
		return "Password must contain at least one lowercase letter"
	case ErrPasswordNoNumber:
		return "Password must contain at least one number"
	default:
		return strings.TrimSpace(err.Error())
	}
}
