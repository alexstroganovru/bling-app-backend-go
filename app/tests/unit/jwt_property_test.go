package unit

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"

	jwtpkg "blink-backend/pkg/jwt"
)

// TestJWTTokenProperty verifies JWT token generation and validation properties
func TestJWTTokenProperty(t *testing.T) {
	properties := gopter.NewProperties(nil)
	secret := "test-secret-key-minimum-32-characters-long"

	// Property: Any valid token should parse successfully
	properties.Property("valid tokens always parse", prop.ForAll(
		func(version int) bool {
			userID := uuid.New()

			token, _, err := jwtpkg.GenerateToken(userID, version, secret, 168)
			if err != nil {
				return false
			}
			_, err = jwtpkg.ParseToken(token, secret)
			return err == nil
		},
		gen.IntRange(0, 1000),
	))

	// Property: Token validation matches parsing for valid tokens
	properties.Property("validation matches parsing", prop.ForAll(
		func(version int) bool {
			userID := uuid.New()
			token, _, err := jwtpkg.GenerateToken(userID, version, secret, 168)
			if err != nil {
				return false
			}

			claims1, err1 := jwtpkg.ParseToken(token, secret)
			claims2, err2 := jwtpkg.ValidateToken(token, secret)

			if err1 != nil || err2 != nil {
				return false
			}

			return claims1.UserID == claims2.UserID &&
				claims1.TokenVersion == claims2.TokenVersion
		},
		gen.IntRange(0, 1000),
	))

	// Property: Token expiration time should be correct
	properties.Property("expiration time is accurate", prop.ForAll(
		func(hours int16) bool {
			if hours <= 0 {
				return true // Skip invalid hours
			}
			userID := uuid.New()

			beforeGen := time.Now()
			_, expiresAt, err := jwtpkg.GenerateToken(userID, 0, secret, int(hours))
			afterGen := time.Now()

			if err != nil {
				return false
			}

			expectedMin := beforeGen.Add(time.Duration(hours) * time.Hour)
			expectedMax := afterGen.Add(time.Duration(hours) * time.Hour)

			// ExpiresAt should be within the expected range
			return !expiresAt.Before(expectedMin) && !expiresAt.After(expectedMax)
		},
		gen.Int16Range(1, 1000),
	))

	// Property: Token version mismatch should be detectable
	properties.Property("token version mismatch detected", prop.ForAll(
		func(v1, v2 int) bool {
			if v1 == v2 {
				return true // Skip if versions match
			}
			userID := uuid.New()

			token, _, err := jwtpkg.GenerateToken(userID, v1, secret, 168)
			if err != nil {
				return false
			}

			claims, err := jwtpkg.ParseToken(token, secret)
			if err != nil {
				return false
			}

			// Claims should have v1, not v2
			return claims.TokenVersion == v1 && claims.TokenVersion != v2
		},
		gen.IntRange(0, 100),
		gen.IntRange(0, 100),
	))

	// Property: Tokens with different secrets should not validate
	properties.Property("different secrets fail validation", prop.ForAll(
		func(secretSuffix string) bool {
			if len(secretSuffix) == 0 {
				return true
			}
			userID := uuid.New()

			secret1 := secret
			secret2 := secret + secretSuffix

			_, _, err := jwtpkg.GenerateToken(userID, 0, secret1, 168)
			if err != nil {
				return false
			}

			token, _, _ := jwtpkg.GenerateToken(userID, 0, secret1, 168)

			// Should fail with different secret
			_, err = jwtpkg.ValidateToken(token, secret2)
			return err != nil
		},
		gen.AlphaString(),
	))

	// Property: User ID is preserved in token
	properties.Property("user ID is preserved in token", prop.ForAll(
		func(version int) bool {
			userID := uuid.New()

			token, _, err := jwtpkg.GenerateToken(userID, version, secret, 168)
			if err != nil {
				return false
			}

			claims, err := jwtpkg.ParseToken(token, secret)
			if err != nil {
				return false
			}

			return claims.UserID == userID &&
				claims.TokenVersion == version
		},
		gen.IntRange(0, 1000),
	))

	properties.TestingRun(t)
}

// TestJWTExpirationProperty verifies expiration behavior
func TestJWTExpirationProperty(t *testing.T) {
	properties := gopter.NewProperties(nil)
	secret := "test-secret-key-minimum-32-characters-long"

	// Property: Very short expiration times should still generate valid tokens
	properties.Property("short expiration tokens are valid initially", prop.ForAll(
		func(hours int16) bool {
			if hours <= 0 || hours > 1000 {
				return true
			}
			userID := uuid.New()

			token, _, err := jwtpkg.GenerateToken(userID, 0, secret, int(hours))
			if err != nil {
				return false
			}

			// Token should be valid immediately after generation
			_, err = jwtpkg.ValidateToken(token, secret)
			return err == nil
		},
		gen.Int16Range(1, 1000),
	))

	properties.TestingRun(t)
}

// TestJWTEdgeCasesProperty verifies edge case handling
func TestJWTEdgeCasesProperty(t *testing.T) {
	properties := gopter.NewProperties(nil)
	secret := "test-secret-key-minimum-32-characters-long"

	// Property: Empty/invalid tokens always fail parsing
	properties.Property("empty tokens fail parsing", prop.ForAll(
		func(invalidToken string) bool {
			_, err := jwtpkg.ParseToken(invalidToken, secret)
			return err != nil
		},
		gen.AlphaString(),
	))

	// Property: Malformed tokens fail validation
	properties.Property("malformed tokens fail validation", prop.ForAll(
		func(invalidToken string) bool {
			_, err := jwtpkg.ValidateToken(invalidToken, secret)
			return err != nil
		},
		gen.AlphaString(),
	))

	properties.TestingRun(t)
}

// Helper function
func containsTwoDots(s string) bool {
	count := 0
	for _, r := range s {
		if r == '.' {
			count++
			if count >= 2 {
				return true
			}
		}
	}
	return false
}
