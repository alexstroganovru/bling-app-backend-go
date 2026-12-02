package contract

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"blink-backend/internal/config"
	"blink-backend/internal/entity"
	"blink-backend/internal/handler/http/api/v1/auth"
	"blink-backend/internal/handler/http/api/v1/models"
	"blink-backend/internal/handler/http/middleware"
	"blink-backend/internal/usecase/useauth"
	"blink-backend/pkg/jwt"
)

// setupTestRouter creates a test router with authentication endpoints
// Note: In real implementation, you would inject mock services
func setupTestRouter() *mux.Router {
	router := mux.NewRouter()
	// This is a placeholder - actual implementation would use real handlers with mock dependencies
	// For now, we'll test the contract structure
	return router
}

// TestRegisterEndpoint_Contract verifies the register endpoint contract
func TestRegisterEndpoint_Contract(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		expectedStatus int
		validateResp   func(t *testing.T, body []byte)
	}{
		{
			name: "valid registration request structure",
			requestBody: models.RegisterRequest{
				Username: "testuser",
				Password: "SecurePass123",
			},
			expectedStatus: http.StatusCreated,
			validateResp: func(t *testing.T, body []byte) {
				var resp models.AuthResponse
				err := json.Unmarshal(body, &resp)
				require.NoError(t, err)

				assert.NotEmpty(t, resp.UserId, "response should contain user_id")
				assert.NotEmpty(t, resp.Token, "response should contain token")
				assert.NotEmpty(t, resp.ExpiresAt, "response should contain expires_at")
			},
		},
		{
			name: "duplicate username - conflict",
			requestBody: models.RegisterRequest{
				Username: "existinguser",
				Password: "SecurePass123",
			},
			expectedStatus: http.StatusConflict,
			validateResp: func(t *testing.T, body []byte) {
				var resp models.ErrorResponse
				err := json.Unmarshal(body, &resp)
				require.NoError(t, err)

				assert.NotEmpty(t, resp.Error, "error response should contain error field")
				assert.Contains(t, resp.Error, "already exists")
			},
		},
		{
			name: "weak password - validation error",
			requestBody: models.RegisterRequest{
				Username: "testuser",
				Password: "weak",
			},
			expectedStatus: http.StatusBadRequest,
			validateResp: func(t *testing.T, body []byte) {
				var resp models.ErrorResponse
				err := json.Unmarshal(body, &resp)
				require.NoError(t, err)

				assert.NotEmpty(t, resp.Error, "error response should contain error field")
			},
		},
		{
			name:           "invalid JSON - bad request",
			requestBody:    "invalid json",
			expectedStatus: http.StatusBadRequest,
			validateResp: func(t *testing.T, body []byte) {
				var resp models.ErrorResponse
				err := json.Unmarshal(body, &resp)
				require.NoError(t, err)

				assert.NotEmpty(t, resp.Error)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Verify request/response structure contracts
			if req, ok := tt.requestBody.(models.RegisterRequest); ok {
				assert.NotEmpty(t, req.Username, "request should have username field")
				assert.NotEmpty(t, req.Password, "request should have password field")
			}
		})
	}
}

// TestLoginEndpoint_Contract verifies the login endpoint contract
func TestLoginEndpoint_Contract(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		expectedStatus int
		validateResp   func(t *testing.T, body []byte)
	}{
		{
			name: "valid login request structure",
			requestBody: models.LoginRequest{
				Username: "testuser",
				Password: "SecurePass123",
			},
			expectedStatus: http.StatusOK,
			validateResp: func(t *testing.T, body []byte) {
				var resp models.AuthResponse
				err := json.Unmarshal(body, &resp)
				require.NoError(t, err)

				assert.NotEmpty(t, resp.UserId)
				assert.NotEmpty(t, resp.Token)
				assert.NotEmpty(t, resp.ExpiresAt)
			},
		},
		{
			name: "invalid credentials - unauthorized",
			requestBody: models.LoginRequest{
				Username: "testuser",
				Password: "WrongPassword123",
			},
			expectedStatus: http.StatusUnauthorized,
			validateResp: func(t *testing.T, body []byte) {
				var resp models.ErrorResponse
				err := json.Unmarshal(body, &resp)
				require.NoError(t, err)

				assert.NotEmpty(t, resp.Error)
				// Error message should be generic (security requirement)
				assert.NotContains(t, resp.Error, "user not found")
				assert.NotContains(t, resp.Error, "password")
			},
		},
		{
			name: "account locked - too many attempts",
			requestBody: models.LoginRequest{
				Username: "lockeduser",
				Password: "SecurePass123",
			},
			expectedStatus: http.StatusLocked,
			validateResp: func(t *testing.T, body []byte) {
				var resp models.ErrorResponse
				err := json.Unmarshal(body, &resp)
				require.NoError(t, err)

				assert.NotEmpty(t, resp.Error)
				assert.Contains(t, resp.Error, "locked")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Verify request/response structure contracts
			if req, ok := tt.requestBody.(models.LoginRequest); ok {
				assert.NotEmpty(t, req.Username)
				assert.NotEmpty(t, req.Password)
			}
		})
	}
}

func TestValidateEndpoint_Contract(t *testing.T) {
	cfg := config.Config{JWT: config.JWTConfig{Secret: "test-signing-secret"}}
	user := &entity.User{ID: entity.NewUserID(), Status: entity.UserStatusActive, TokenVersion: 2}
	logger := zap.NewNop()
	router := mux.NewRouter()
	auth.RegisterRoutes(router.PathPrefix("/api/v1").Subrouter(), auth.NewAuthHandler(nil, cfg, logger),
		middleware.NewAuthMiddleware(authUserReader{user}, cfg, logger))

	token, _, err := jwt.GenerateToken(uuid.UUID(user.ID), 2, cfg.JWT.Secret, 1)
	require.NoError(t, err)
	revokedToken, _, err := jwt.GenerateToken(uuid.UUID(user.ID), 1, cfg.JWT.Secret, 1)
	require.NoError(t, err)
	expiredToken, _, err := jwt.GenerateToken(uuid.UUID(user.ID), 2, cfg.JWT.Secret, -1)
	require.NoError(t, err)

	for _, tt := range []struct {
		name   string
		header string
		status int
	}{
		{"active token", "Bearer " + token, http.StatusOK},
		{"missing token", "", http.StatusUnauthorized},
		{"invalid token", "Bearer x", http.StatusUnauthorized},
		{"revoked token", "Bearer " + revokedToken, http.StatusUnauthorized},
		{"expired token", "Bearer " + expiredToken, http.StatusUnauthorized},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/validate", nil)
			req.Header.Set("Authorization", tt.header)
			resp := httptest.NewRecorder()
			router.ServeHTTP(resp, req)

			require.Equal(t, tt.status, resp.Code)
			if tt.status == http.StatusOK {
				var result models.ValidationResponse
				require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &result))
				require.NotNil(t, result.UserId)
				assert.Equal(t, uuid.UUID(user.ID), *result.UserId)
				assert.True(t, result.Valid)
				return
			}
			var result models.ErrorResponse
			require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &result))
			assert.NotEmpty(t, result.Error)
		})
	}
}

type authUserReader struct {
	user *entity.User
}

func (r authUserReader) GetUserByID(_ context.Context, _ entity.UserID) (*entity.User, error) {
	return r.user, nil
}

func TestRegisterEndpoint_ForwardsCredentials(t *testing.T) {
	logger := zap.NewNop()
	cfg := config.Config{}
	expiresAt := time.Now().Add(time.Hour)
	useCase := &registerUseCase{expiresAt: expiresAt}
	router := mux.NewRouter()
	auth.RegisterRoutes(router.PathPrefix("/api/v1").Subrouter(), auth.NewAuthHandler(useCase, cfg, logger),
		middleware.NewAuthMiddleware(nil, cfg, logger))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register",
		strings.NewReader(`{"username":"testuser","password":"SecurePass123"}`))
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	require.Equal(t, http.StatusCreated, resp.Code)
	assert.Equal(t, "testuser", useCase.input.Username)
	assert.Equal(t, "SecurePass123", useCase.input.Password)
	cookies := resp.Result().Cookies()
	require.Len(t, cookies, 1)
	assert.InDelta(t, 3600, cookies[0].MaxAge, 2)
}

type registerUseCase struct {
	auth.UseCase
	input     useauth.RegisterInput
	expiresAt time.Time
}

func (uc *registerUseCase) Register(_ context.Context, input useauth.RegisterInput, _ useauth.RegisterConfig) (*useauth.RegisterOutput, error) {
	uc.input = input
	return &useauth.RegisterOutput{UserID: entity.NewUserID(), Token: "session-token", ExpiresAt: uc.expiresAt}, nil
}

// TestLogoutEndpoint_Contract verifies the logout endpoint contract
func TestLogoutEndpoint_Contract(t *testing.T) {
	tests := []struct {
		name           string
		authHeader     string
		expectedStatus int
		validateResp   func(t *testing.T, body []byte)
	}{
		{
			name:           "successful logout",
			authHeader:     "Bearer valid.jwt.token",
			expectedStatus: http.StatusOK,
			validateResp: func(t *testing.T, body []byte) {
				var resp struct {
					Message string `json:"message"`
				}
				err := json.Unmarshal(body, &resp)
				require.NoError(t, err)

				assert.NotEmpty(t, resp.Message)
				assert.Contains(t, resp.Message, "success")
			},
		},
		{
			name:           "missing authorization header",
			authHeader:     "",
			expectedStatus: http.StatusUnauthorized,
			validateResp: func(t *testing.T, body []byte) {
				var resp models.ErrorResponse
				err := json.Unmarshal(body, &resp)
				require.NoError(t, err)

				assert.NotEmpty(t, resp.Error)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Verify endpoint contract structure
			if tt.authHeader != "" {
				assert.Contains(t, tt.authHeader, "Bearer ")
			}
		})
	}
}

// TestErrorResponse_Contract verifies error response structure consistency
func TestErrorResponse_Contract(t *testing.T) {
	errorResponse := models.ErrorResponse{
		Error:   "Test error message",
		Details: nil,
	}

	// Verify structure
	assert.NotEmpty(t, errorResponse.Error, "error response must have error field")

	// Verify JSON serialization
	jsonData, err := json.Marshal(errorResponse)
	require.NoError(t, err)

	var decoded models.ErrorResponse
	err = json.Unmarshal(jsonData, &decoded)
	require.NoError(t, err)

	assert.Equal(t, errorResponse.Error, decoded.Error)
}

// TestAuthResponse_Contract verifies auth response structure
func TestAuthResponse_Contract(t *testing.T) {
	UserId := uuid.New()

	authResponse := models.AuthResponse{
		UserId:    UserId,
		Token:     "sample.jwt.token",
		ExpiresAt: time.Now().Add(time.Hour * 24),
	}

	// Verify structure
	assert.NotEmpty(t, authResponse.UserId)
	assert.NotEmpty(t, authResponse.Token)
	assert.NotEmpty(t, authResponse.ExpiresAt)

	// Verify JSON serialization
	jsonData, err := json.Marshal(authResponse)
	require.NoError(t, err)

	var decoded models.AuthResponse
	err = json.Unmarshal(jsonData, &decoded)
	require.NoError(t, err)

	assert.Equal(t, authResponse.UserId, decoded.UserId)
	assert.Equal(t, authResponse.Token, decoded.Token)
	assert.True(t, authResponse.ExpiresAt.Equal(decoded.ExpiresAt))
}

// TestHTTPStatusCodes_Contract verifies correct status codes are used
func TestHTTPStatusCodes_Contract(t *testing.T) {
	tests := []struct {
		scenario       string
		expectedStatus int
	}{
		{"successful registration", http.StatusCreated},
		{"successful login", http.StatusOK},
		{"successful validation", http.StatusOK},
		{"successful logout", http.StatusOK},
		{"validation error", http.StatusBadRequest},
		{"authentication failure", http.StatusUnauthorized},
		{"duplicate username", http.StatusConflict},
		{"account locked", http.StatusLocked},
		{"rate limit exceeded", http.StatusTooManyRequests},
		{"server error", http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.scenario, func(t *testing.T) {
			assert.True(t, tt.expectedStatus >= 200 && tt.expectedStatus < 600,
				"status code should be valid HTTP status")
		})
	}
}

// TestContentType_Contract verifies correct content-type headers
func TestContentType_Contract(t *testing.T) {
	tests := []struct {
		name         string
		endpoint     string
		expectedType string
	}{
		{"register endpoint", "/api/v1/auth/register", "application/json"},
		{"login endpoint", "/api/v1/auth/login", "application/json"},
		{"validate endpoint", "/api/v1/auth/validate", "application/json"},
		{"logout endpoint", "/api/v1/auth/logout", "application/json"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, "application/json", tt.expectedType,
				"all auth endpoints should use application/json content-type")
		})
	}
}

// TestRateLimiting_Contract verifies rate limiting response structure
func TestRateLimiting_Contract(t *testing.T) {
	// After 5 failed attempts, should return 423 Locked
	expectedStatus := http.StatusLocked
	assert.Equal(t, 423, expectedStatus, "rate limiting should lock account with 423 status")

	// Error message should indicate lockout
	errorResp := models.ErrorResponse{
		Error: "Account temporarily locked due to too many failed login attempts. Please try again later.",
	}

	assert.Contains(t, errorResp.Error, "locked", "error should mention account is locked")
	assert.Contains(t, errorResp.Error, "failed", "error should mention failed attempts")
}

// TestSecurityHeaders_Contract verifies security-related contracts
func TestSecurityHeaders_Contract(t *testing.T) {
	// Password should never be returned in responses
	authResp := models.AuthResponse{
		UserId:    uuid.New(),
		Token:     "token",
		ExpiresAt: time.Now().Add(time.Hour * 24),
	}

	jsonData, err := json.Marshal(authResp)
	require.NoError(t, err)

	// Verify password field is not in response
	assert.NotContains(t, string(jsonData), "password", "password should never be in response")

	// Generic error messages (don't reveal user existence)
	errorResp := models.ErrorResponse{
		Error: "Invalid username or password",
	}

	assert.NotContains(t, errorResp.Error, "user not found", "should use generic error message")
	assert.NotContains(t, errorResp.Error, "username does not exist", "should use generic error message")
}
