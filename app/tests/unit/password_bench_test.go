package unit

import (
	"testing"

	"blink-backend/pkg/password"
)

// BenchmarkHashPassword benchmarks password hashing performance
func BenchmarkHashPassword(b *testing.B) {
	testPassword := "SecurePassword123"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = password.HashPassword(testPassword, 12)
	}
}

// BenchmarkHashPasswordCost10 benchmarks hashing with cost 10
func BenchmarkHashPasswordCost10(b *testing.B) {
	testPassword := "SecurePassword123"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = password.HashPassword(testPassword, 10)
	}
}

// BenchmarkHashPasswordCost14 benchmarks hashing with cost 14 (higher security, slower)
func BenchmarkHashPasswordCost14(b *testing.B) {
	testPassword := "SecurePassword123"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = password.HashPassword(testPassword, 14)
	}
}

// BenchmarkComparePassword benchmarks password comparison
func BenchmarkComparePassword(b *testing.B) {
	testPassword := "SecurePassword123"
	hash, _ := password.HashPassword(testPassword, 12)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = password.ComparePassword(hash, testPassword)
	}
}

// BenchmarkComparePasswordWrong benchmarks comparison with wrong password
func BenchmarkComparePasswordWrong(b *testing.B) {
	testPassword := "SecurePassword123"
	wrongPassword := "WrongPassword456"
	hash, _ := password.HashPassword(testPassword, 12)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = password.ComparePassword(hash, wrongPassword)
	}
}

// BenchmarkValidatePasswordStrength benchmarks password validation
func BenchmarkValidatePasswordStrength(b *testing.B) {
	testPassword := "SecurePassword123"
	requirements := password.DefaultRequirements()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = password.ValidatePasswordStrength(testPassword, requirements)
	}
}

// BenchmarkValidatePasswordStrengthComplex benchmarks validation with complex password
func BenchmarkValidatePasswordStrengthComplex(b *testing.B) {
	testPassword := "VeryC0mpl3x!P@ssw0rd#WithManyCharacters"
	requirements := password.DefaultRequirements()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = password.ValidatePasswordStrength(testPassword, requirements)
	}
}
