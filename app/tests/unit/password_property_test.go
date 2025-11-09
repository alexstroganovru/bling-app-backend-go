package unit

import (
	"strings"
	"testing"
	"unicode"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"

	"blink-backend/pkg/password"
)

// TestPasswordHashingProperty verifies that hashing is consistent and deterministic
func TestPasswordHashingProperty(t *testing.T) {
	// Use fewer iterations and lower cost for faster tests
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 20
	properties := gopter.NewProperties(parameters)

	// Property: Any valid password should hash successfully (using lower cost for speed)
	properties.Property("hashing succeeds for valid passwords", prop.ForAll(
		func(pwd string) bool {
			_, err := password.HashPassword(pwd, 10) // Use cost 10 for faster tests
			return err == nil
		},
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) >= 1 && len(s) <= 72
		}),
	))

	// Property: Hash of same password should always verify correctly
	properties.Property("hash verification is consistent", prop.ForAll(
		func(pwd string) bool {
			hash, err := password.HashPassword(pwd, 10) // Use cost 10 for faster tests
			if err != nil {
				return false
			}
			return password.ComparePassword(hash, pwd) == nil
		},
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) >= 1 && len(s) <= 72
		}),
	))

	// Property: Hash of same password twice should produce different hashes (salt randomization)
	properties.Property("hashes are salted (non-deterministic)", prop.ForAll(
		func(pwd string) bool {
			hash1, err1 := password.HashPassword(pwd, 10) // Use cost 10 for faster tests
			hash2, err2 := password.HashPassword(pwd, 10)
			if err1 != nil || err2 != nil {
				return false
			}
			return hash1 != hash2 // Different salts should produce different hashes
		},
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) >= 1 && len(s) <= 72
		}),
	))

	// Property: Wrong password should never verify
	properties.Property("wrong password never verifies", prop.ForAll(
		func(pwd1, pwd2 string) bool {
			if pwd1 == pwd2 {
				return true // Skip if passwords are same
			}
			hash, err := password.HashPassword(pwd1, 10) // Use cost 10 for faster tests
			if err != nil {
				return false
			}
			return password.ComparePassword(hash, pwd2) != nil
		},
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) >= 1 && len(s) <= 72
		}),
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) >= 1 && len(s) <= 72
		}),
	))

	properties.TestingRun(t)
}

// TestPasswordValidationProperty verifies validation rules
func TestPasswordValidationProperty(t *testing.T) {
	properties := gopter.NewProperties(nil)
	requirements := password.DefaultRequirements()

	// Property: Password with all character types should be valid if long enough
	properties.Property("passwords with all char types are valid", prop.ForAll(
		func(length uint8) bool {
			if length < 8 {
				return true // Skip too short
			}
			// Generate password with all required character types
			pwd := generatePasswordWithAllTypes(int(length))
			err := password.ValidatePasswordStrength(pwd, requirements)
			return err == nil
		},
		gen.UInt8Range(8, 100),
	))

	// Property: Very short passwords always fail
	properties.Property("short passwords always fail", prop.ForAll(
		func(length uint) bool {
			pwd := strings.Repeat("a", int(length)%8) // Generate short password
			if len(pwd) >= 8 || len(pwd) == 0 {
				return true // Skip valid length or empty
			}
			err := password.ValidatePasswordStrength(pwd, requirements)
			return err != nil && strings.Contains(err.Error(), "at least 8 characters")
		},
		gen.UIntRange(1, 7),
	))

	// Property: Passwords without uppercase always fail
	properties.Property("passwords without uppercase fail", prop.ForAll(
		func(pwd string) bool {
			// Use only ASCII lowercase and digits
			pwd = strings.ToLower(pwd)
			if !hasDigit(pwd) {
				pwd = pwd + "1" // Add digit
			}
			if len(pwd) < 8 {
				pwd = pwd + strings.Repeat("a", 8-len(pwd)) // Pad to minimum length
			}
			err := password.ValidatePasswordStrength(pwd, requirements)
			return err != nil && strings.Contains(err.Error(), "uppercase letter")
		},
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) >= 1 && len(s) <= 50
		}),
	))

	properties.TestingRun(t)
}

// Helper functions

func generatePasswordWithAllTypes(length int) string {
	if length < 8 {
		length = 8
	}
	// Start with one of each required type
	pwd := "Aa1" // Uppercase, lowercase, digit
	// Fill rest with mixed characters
	chars := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	for i := len(pwd); i < length; i++ {
		pwd += string(chars[i%len(chars)])
	}
	return pwd
}

func hasDigit(s string) bool {
	for _, r := range s {
		if unicode.IsDigit(r) {
			return true
		}
	}
	return false
}
