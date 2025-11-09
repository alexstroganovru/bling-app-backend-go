package unit

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	jwtpkg "blink-backend/pkg/jwt"
)

// TestGenerateToken verifies JWT token generation
func TestGenerateToken(t *testing.T) {
	userID := uuid.New()
	tokenVersion := 0
	secret := "test-secret-key-minimum-32-characters-long"

	tests := []struct {
		name    string
		userID  uuid.UUID
		version int
		secret  string
		wantErr bool
	}{
		{
			name:    "valid token generation",
			userID:  userID,
			version: tokenVersion,
			secret:  secret,
			wantErr: false,
		},
		{
			name:    "empty user ID",
			userID:  uuid.Nil,
			version: tokenVersion,
			secret:  secret,
			wantErr: false, // UUID validation happens at business logic level
		},
		{
			name:    "negative token version",
			userID:  userID,
			version: -1,
			secret:  secret,
			wantErr: false, // Version validation happens at business logic level
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, expiresAt, err := jwtpkg.GenerateToken(tt.userID, tt.version, tt.secret, 168)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Empty(t, token)
				return
			}

			require.NoError(t, err)
			assert.NotEmpty(t, token)
			assert.True(t, expiresAt.After(time.Now()), "expiration should be in the future")

			// Verify token expiration is approximately 7 days from now
			expectedExpiry := time.Now().Add(7 * 24 * time.Hour)
			diff := expiresAt.Sub(expectedExpiry).Abs()
			assert.Less(t, diff, 5*time.Second, "expiration should be approximately 7 days from now")
		})
	}
}

// TestValidateToken verifies JWT token validation
func TestValidateToken(t *testing.T) {
	userID := uuid.New()
	tokenVersion := 0
	secret := "test-secret-key-minimum-32-characters-long"
	wrongSecret := "wrong-secret-key-minimum-32-characters-long"

	// Generate a valid token
	validToken, _, err := jwtpkg.GenerateToken(userID, tokenVersion, secret, 168)
	require.NoError(t, err)

	tests := []struct {
		name    string
		token   string
		secret  string
		wantErr bool
	}{
		{
			name:    "valid token",
			token:   validToken,
			secret:  secret,
			wantErr: false,
		},
		{
			name:    "invalid signature",
			token:   validToken,
			secret:  wrongSecret,
			wantErr: true,
		},
		{
			name:    "malformed token",
			token:   "invalid.token.format",
			secret:  secret,
			wantErr: true,
		},
		{
			name:    "empty token",
			token:   "",
			secret:  secret,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims, err := jwtpkg.ValidateToken(tt.token, tt.secret)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, claims)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, claims)
				assert.Equal(t, userID, claims.UserID)
				assert.Equal(t, tokenVersion, claims.TokenVersion)
			}
		})
	}
}

// TestParseToken verifies JWT token parsing without validation
func TestParseToken(t *testing.T) {
	userID := uuid.New()
	tokenVersion := 5
	secret := "test-secret-key-minimum-32-characters-long"

	// Generate a valid token
	validToken, _, err := jwtpkg.GenerateToken(userID, tokenVersion, secret, 168)
	require.NoError(t, err)

	tests := []struct {
		name    string
		token   string
		wantErr bool
	}{
		{
			name:    "valid token",
			token:   validToken,
			wantErr: false,
		},
		{
			name:    "malformed token",
			token:   "invalid.token",
			wantErr: true,
		},
		{
			name:    "empty token",
			token:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims, err := jwtpkg.ParseToken(tt.token, secret)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, claims)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, claims)
				assert.Equal(t, userID, claims.UserID)
				assert.Equal(t, tokenVersion, claims.TokenVersion)
			}
		})
	}
}

// TestExpiredToken verifies that expired tokens are rejected
func TestExpiredToken(t *testing.T) {
	userID := uuid.New()
	tokenVersion := 0
	secret := "test-secret-key-minimum-32-characters-long"

	// Create a token that expired 1 hour ago
	claims := &jwtpkg.CustomClaims{
		UserID:       userID,
		TokenVersion: tokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-8 * 24 * time.Hour)),
			NotBefore: jwt.NewNumericDate(time.Now().Add(-8 * 24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))
	require.NoError(t, err)

	// Validate expired token
	parsedClaims, err := jwtpkg.ValidateToken(tokenString, secret)
	assert.Error(t, err, "expired token should be rejected")
	assert.Nil(t, parsedClaims)
	assert.Contains(t, err.Error(), "expired")
}

// TestTokenVersionMismatch verifies token version checking
func TestTokenVersionMismatch(t *testing.T) {
	userID := uuid.New()
	secret := "test-secret-key-minimum-32-characters-long"

	// Generate token with version 0
	token0, _, err := jwtpkg.GenerateToken(userID, 0, secret, 168)
	require.NoError(t, err)

	// Parse token with version 0
	claims0, err := jwtpkg.ValidateToken(token0, secret)
	require.NoError(t, err)
	assert.Equal(t, 0, claims0.TokenVersion)

	// Generate token with version 1
	token1, _, err := jwtpkg.GenerateToken(userID, 1, secret, 168)
	require.NoError(t, err)

	// Parse token with version 1
	claims1, err := jwtpkg.ValidateToken(token1, secret)
	require.NoError(t, err)
	assert.Equal(t, 1, claims1.TokenVersion)

	// Verify versions are different
	assert.NotEqual(t, claims0.TokenVersion, claims1.TokenVersion)
}

// TestTokenClaimsStructure verifies JWT claims structure
func TestTokenClaimsStructure(t *testing.T) {
	userID := uuid.New()
	tokenVersion := 3
	secret := "test-secret-key-minimum-32-characters-long"

	token, expiresAt, err := jwtpkg.GenerateToken(userID, tokenVersion, secret, 168)
	require.NoError(t, err)

	claims, err := jwtpkg.ValidateToken(token, secret)
	require.NoError(t, err)

	// Verify all claims are present and correct
	assert.Equal(t, userID, claims.UserID, "user ID should match")
	assert.Equal(t, tokenVersion, claims.TokenVersion, "token version should match")

	// Verify standard JWT claims
	assert.NotNil(t, claims.ExpiresAt, "expiration should be set")
	assert.NotNil(t, claims.IssuedAt, "issued at should be set")
	assert.NotNil(t, claims.NotBefore, "not before should be set")

	// Verify expiration timestamp matches
	assert.WithinDuration(t, expiresAt, claims.ExpiresAt.Time, 1*time.Second)
}
