package unit

import (
	"testing"

	"github.com/google/uuid"

	jwtpkg "blink-backend/pkg/jwt"
)

// BenchmarkGenerateToken benchmarks JWT token generation
func BenchmarkGenerateToken(b *testing.B) {
	userID := uuid.New()
	secret := "test-secret-key-minimum-32-characters-long"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = jwtpkg.GenerateToken(userID, 0, secret, 168)
	}
}

// BenchmarkValidateToken benchmarks JWT token validation
func BenchmarkValidateToken(b *testing.B) {
	userID := uuid.New()
	secret := "test-secret-key-minimum-32-characters-long"

	token, _, _ := jwtpkg.GenerateToken(userID, 0, secret, 168)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = jwtpkg.ValidateToken(token, secret)
	}
}

// BenchmarkValidateTokenInvalid benchmarks validation with invalid token
func BenchmarkValidateTokenInvalid(b *testing.B) {
	secret := "test-secret-key-minimum-32-characters-long"
	invalidToken := "invalid.jwt.token"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = jwtpkg.ValidateToken(invalidToken, secret)
	}
}

// BenchmarkParseToken benchmarks JWT token parsing without validation
func BenchmarkParseToken(b *testing.B) {
	userID := uuid.New()
	secret := "test-secret-key-minimum-32-characters-long"

	token, _, _ := jwtpkg.GenerateToken(userID, 0, secret, 168)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = jwtpkg.ParseToken(token, secret)
	}
}

// BenchmarkGenerateAndValidateToken benchmarks complete token lifecycle
func BenchmarkGenerateAndValidateToken(b *testing.B) {
	userID := uuid.New()
	secret := "test-secret-key-minimum-32-characters-long"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		token, _, _ := jwtpkg.GenerateToken(userID, 0, secret, 168)
		_, _ = jwtpkg.ValidateToken(token, secret)
	}
}
