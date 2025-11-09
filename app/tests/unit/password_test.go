package unit

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"blink-backend/pkg/password"
)

// TestHashPassword verifies password hashing functionality
func TestHashPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{
			name:     "valid password",
			password: "SecurePass123",
			wantErr:  false,
		},
		{
			name:     "empty password",
			password: "",
			wantErr:  false, // bcrypt accepts empty passwords
		},
		{
			name:     "long password (72 chars - bcrypt limit)",
			password: "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*()",
			wantErr:  false,
		},
		{
			name:     "password exceeding bcrypt 72 byte limit",
			password: "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*()abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ",
			wantErr:  true, // bcrypt returns error for passwords > 72 bytes
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := password.HashPassword(tt.password, 12)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Empty(t, hash)
				return
			}

			require.NoError(t, err)
			assert.NotEmpty(t, hash)
			assert.NotEqual(t, tt.password, hash, "hash should not equal plaintext password")

			// Verify hash starts with bcrypt prefix
			assert.Contains(t, hash, "$2a$", "hash should start with bcrypt prefix")
		})
	}
}

// TestComparePassword verifies password comparison functionality
func TestComparePassword(t *testing.T) {
	plainPassword := "SecurePass123"
	hash, err := password.HashPassword(plainPassword, 12)
	require.NoError(t, err)

	tests := []struct {
		name     string
		hash     string
		password string
		wantErr  bool
	}{
		{
			name:     "correct password",
			hash:     hash,
			password: plainPassword,
			wantErr:  false,
		},
		{
			name:     "incorrect password",
			hash:     hash,
			password: "WrongPassword123",
			wantErr:  true,
		},
		{
			name:     "empty password",
			hash:     hash,
			password: "",
			wantErr:  true,
		},
		{
			name:     "invalid hash format",
			hash:     "invalid-hash",
			password: plainPassword,
			wantErr:  true,
		},
		{
			name:     "case sensitive password",
			hash:     hash,
			password: "securepass123", // lowercase
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := password.ComparePassword(tt.hash, tt.password)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestValidatePasswordStrength verifies password strength validation
func TestValidatePasswordStrength(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
		errMsg   string
	}{
		{
			name:     "valid password - mixed case and numbers",
			password: "SecurePass123",
			wantErr:  false,
		},
		{
			name:     "valid password - with special characters",
			password: "Secure@Pass123",
			wantErr:  false,
		},
		{
			name:     "too short - 7 characters",
			password: "Short1A",
			wantErr:  true,
			errMsg:   "at least 8 characters",
		},
		{
			name:     "exactly 8 characters - valid",
			password: "Valid123",
			wantErr:  false,
		},
		{
			name:     "no uppercase",
			password: "lowercase123",
			wantErr:  true,
			errMsg:   "uppercase",
		},
		{
			name:     "no lowercase",
			password: "UPPERCASE123",
			wantErr:  true,
			errMsg:   "lowercase",
		},
		{
			name:     "no numbers",
			password: "NoNumbersHere",
			wantErr:  true,
			errMsg:   "number",
		},
		{
			name:     "only letters",
			password: "OnlyLetters",
			wantErr:  true,
			errMsg:   "number",
		},
		{
			name:     "only numbers",
			password: "12345678",
			wantErr:  true,
			errMsg:   "uppercase",
		},
		{
			name:     "empty password",
			password: "",
			wantErr:  true,
			errMsg:   "at least 8 characters",
		},
		{
			name:     "unicode characters with requirements met",
			password: "Sécure123",
			wantErr:  false,
		},
	}

	requirements := password.DefaultRequirements()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := password.ValidatePasswordStrength(tt.password, requirements)

			if tt.wantErr {
				require.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestPasswordHashingConsistency verifies that the same password generates different hashes
func TestPasswordHashingConsistency(t *testing.T) {
	plainPassword := "TestPassword123"

	hash1, err1 := password.HashPassword(plainPassword, 12)
	require.NoError(t, err1)

	hash2, err2 := password.HashPassword(plainPassword, 12)
	require.NoError(t, err2)

	// Hashes should be different (bcrypt uses random salt)
	assert.NotEqual(t, hash1, hash2, "same password should generate different hashes due to random salt")

	// But both should validate correctly
	err := password.ComparePassword(hash1, plainPassword)
	assert.NoError(t, err)

	err = password.ComparePassword(hash2, plainPassword)
	assert.NoError(t, err)
}
