package userservice

import (
	"strings"
	"testing"
)

func BenchmarkValidateUsername_Valid(b *testing.B) {
	username := "valid_user_123"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidateUsername(username)
	}
}

func BenchmarkValidateUsername_InvalidLength(b *testing.B) {
	username := "ab"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidateUsername(username)
	}
}

func BenchmarkValidateUsername_InvalidChars(b *testing.B) {
	username := "user@name"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidateUsername(username)
	}
}

func BenchmarkValidateUsername_MaxLength(b *testing.B) {
	username := strings.Repeat("a", 50)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidateUsername(username)
	}
}

func BenchmarkValidatePassword_Valid(b *testing.B) {
	password := "SecurePassword123"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidatePassword(password)
	}
}
