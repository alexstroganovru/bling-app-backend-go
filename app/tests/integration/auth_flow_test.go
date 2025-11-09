package integration

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"blink-backend/internal/handler/http/api/v1/models"
)

// AuthFlowTestSuite defines the integration test suite
type AuthFlowTestSuite struct {
	suite.Suite
	db      *sql.DB
	server  *httptest.Server
	baseURL string
}

// SetupSuite runs once before all tests
func (suite *AuthFlowTestSuite) SetupSuite() {
	// Note: In real implementation, this would:
	// 1. Connect to test database
	// 2. Run migrations
	// 3. Start test server

	suite.baseURL = "http://localhost:8080"
}

// TearDownSuite runs once after all tests
func (suite *AuthFlowTestSuite) TearDownSuite() {
	// Note: In real implementation, this would:
	// 1. Clean up test data
	// 2. Close database connections
	// 3. Shutdown test server
}

// SetupTest runs before each test
func (suite *AuthFlowTestSuite) SetupTest() {
	// Clean test data before each test
}

// TearDownTest runs after each test
func (suite *AuthFlowTestSuite) TearDownTest() {
	// Clean test data after each test
}

// TestCompleteRegistrationLoginFlow tests the complete user journey from registration to login
func (suite *AuthFlowTestSuite) TestCompleteRegistrationLoginFlow() {
	t := suite.T()

	username := fmt.Sprintf("testuser_%d", time.Now().Unix())
	password := "SecurePass123"

	// Step 1: Register new user
	registerReq := models.RegisterRequest{
		Username: username,
		Password: password,
	}

	registerBody, err := json.Marshal(registerReq)
	require.NoError(t, err)

	resp, err := http.Post(
		suite.baseURL+"/api/v1/auth/register",
		"application/json",
		bytes.NewBuffer(registerBody),
	)
	require.NoError(t, err)
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)

	assert.Equal(t, http.StatusCreated, resp.StatusCode, "registration should succeed")

	var registerResp models.AuthResponse
	err = json.NewDecoder(resp.Body).Decode(&registerResp)
	require.NoError(t, err)

	assert.NotEmpty(t, registerResp.UserId, "should receive user ID")
	assert.NotEmpty(t, registerResp.Token, "should receive JWT token")

	registrationToken := registerResp.Token
	UserId := registerResp.UserId

	// Step 2: Validate token from registration
	validateReq, err := http.NewRequest("GET", suite.baseURL+"/api/v1/auth/validate", nil)
	require.NoError(t, err)
	validateReq.Header.Set("Authorization", "Bearer "+registrationToken)

	client := &http.Client{}
	validateResp, err := client.Do(validateReq)
	require.NoError(t, err)
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(validateResp.Body)

	assert.Equal(t, http.StatusOK, validateResp.StatusCode, "token should be valid")

	// Step 3: Login with same credentials
	loginReq := models.LoginRequest{
		Username: username,
		Password: password,
	}

	loginBody, err := json.Marshal(loginReq)
	require.NoError(t, err)

	loginResp, err := http.Post(
		suite.baseURL+"/api/v1/auth/login",
		"application/json",
		bytes.NewBuffer(loginBody),
	)
	require.NoError(t, err)
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(loginResp.Body)

	assert.Equal(t, http.StatusOK, loginResp.StatusCode, "login should succeed")

	var loginAuthResp models.AuthResponse
	err = json.NewDecoder(loginResp.Body).Decode(&loginAuthResp)
	require.NoError(t, err)

	assert.Equal(t, UserId, loginAuthResp.UserId, "user ID should match registration")
	assert.NotEmpty(t, loginAuthResp.Token, "should receive new JWT token")
	assert.NotEqual(t, registrationToken, loginAuthResp.Token, "should receive different token")

	// Step 4: Logout
	logoutReq, err := http.NewRequest("POST", suite.baseURL+"/api/v1/auth/logout", nil)
	require.NoError(t, err)
	logoutReq.Header.Set("Authorization", "Bearer "+loginAuthResp.Token)

	logoutResp, err := client.Do(logoutReq)
	require.NoError(t, err)
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(logoutResp.Body)

	assert.Equal(t, http.StatusOK, logoutResp.StatusCode, "logout should succeed")
}

// TestRateLimitingFlow tests the account lockout after failed attempts
func (suite *AuthFlowTestSuite) TestRateLimitingFlow() {
	t := suite.T()

	username := fmt.Sprintf("ratelimituser_%d", time.Now().Unix())
	password := "SecurePass123"

	// Step 1: Register user
	registerReq := models.RegisterRequest{
		Username: username,
		Password: password,
	}

	registerBody, err := json.Marshal(registerReq)
	require.NoError(t, err)

	resp, err := http.Post(
		suite.baseURL+"/api/v1/auth/register",
		"application/json",
		bytes.NewBuffer(registerBody),
	)
	require.NoError(t, err)
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)

	// Step 2: Attempt login with wrong password 5 times
	wrongLoginReq := models.LoginRequest{
		Username: username,
		Password: "WrongPassword123",
	}

	wrongBody, err := json.Marshal(wrongLoginReq)
	require.NoError(t, err)

	for i := 1; i <= 5; i++ {
		resp, err := http.Post(
			suite.baseURL+"/api/v1/auth/login",
			"application/json",
			bytes.NewBuffer(wrongBody),
		)
		require.NoError(t, err)
		defer func(Body io.ReadCloser) {
			_ = Body.Close()
		}(resp.Body)

		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode,
			fmt.Sprintf("attempt %d should fail with 401", i))
	}

	// Step 3: Attempt login with correct password (should be locked)
	correctLoginReq := models.LoginRequest{
		Username: username,
		Password: password,
	}

	correctBody, err := json.Marshal(correctLoginReq)
	require.NoError(t, err)

	resp, err = http.Post(
		suite.baseURL+"/api/v1/auth/login",
		"application/json",
		bytes.NewBuffer(correctBody),
	)
	require.NoError(t, err)
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)

	assert.Equal(t, http.StatusLocked, resp.StatusCode, "account should be locked")

	var errorResp models.ErrorResponse
	err = json.NewDecoder(resp.Body).Decode(&errorResp)
	require.NoError(t, err)

	assert.Contains(t, errorResp.Error, "locked", "error should mention account is locked")
}

// TestDuplicateUsernameFlow tests username uniqueness enforcement
func (suite *AuthFlowTestSuite) TestDuplicateUsernameFlow() {
	t := suite.T()

	username := fmt.Sprintf("duplicateuser_%d", time.Now().Unix())
	password := "SecurePass123"

	// Step 1: Register first user
	registerReq := models.RegisterRequest{
		Username: username,
		Password: password,
	}

	registerBody, err := json.Marshal(registerReq)
	require.NoError(t, err)

	resp, err := http.Post(
		suite.baseURL+"/api/v1/auth/register",
		"application/json",
		bytes.NewBuffer(registerBody),
	)
	require.NoError(t, err)
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)

	assert.Equal(t, http.StatusCreated, resp.StatusCode, "first registration should succeed")

	// Step 2: Attempt to register with same username
	resp, err = http.Post(
		suite.baseURL+"/api/v1/auth/register",
		"application/json",
		bytes.NewBuffer(registerBody),
	)
	require.NoError(t, err)
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)

	assert.Equal(t, http.StatusConflict, resp.StatusCode, "duplicate username should be rejected")

	var errorResp models.ErrorResponse
	err = json.NewDecoder(resp.Body).Decode(&errorResp)
	require.NoError(t, err)

	assert.Contains(t, errorResp.Error, "already exists", "error should mention duplicate")
}

// TestPasswordValidationFlow tests password strength requirements
func (suite *AuthFlowTestSuite) TestPasswordValidationFlow() {
	t := suite.T()

	testCases := []struct {
		name           string
		password       string
		expectedStatus int
	}{
		{"too short", "Short1", http.StatusBadRequest},
		{"no uppercase", "lowercase123", http.StatusBadRequest},
		{"no lowercase", "UPPERCASE123", http.StatusBadRequest},
		{"no numbers", "NoNumbersHere", http.StatusBadRequest},
		{"valid password", "ValidPass123", http.StatusCreated},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			username := fmt.Sprintf("passtest_%s_%d", tc.name, time.Now().UnixNano())

			registerReq := models.RegisterRequest{
				Username: username,
				Password: tc.password,
			}

			registerBody, err := json.Marshal(registerReq)
			require.NoError(t, err)

			resp, err := http.Post(
				suite.baseURL+"/api/v1/auth/register",
				"application/json",
				bytes.NewBuffer(registerBody),
			)
			require.NoError(t, err)
			defer func(Body io.ReadCloser) {
				_ = Body.Close()
			}(resp.Body)

			assert.Equal(t, tc.expectedStatus, resp.StatusCode)
		})
	}
}

// TestConcurrentSessions tests that multiple sessions can coexist
func (suite *AuthFlowTestSuite) TestConcurrentSessions() {
	t := suite.T()

	username := fmt.Sprintf("concurrent_%d", time.Now().Unix())
	password := "SecurePass123"

	// Register user
	registerReq := models.RegisterRequest{
		Username: username,
		Password: password,
	}

	registerBody, err := json.Marshal(registerReq)
	require.NoError(t, err)

	resp, err := http.Post(
		suite.baseURL+"/api/v1/auth/register",
		"application/json",
		bytes.NewBuffer(registerBody),
	)
	require.NoError(t, err)
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)

	// Login twice to get two different tokens
	loginReq := models.LoginRequest{
		Username: username,
		Password: password,
	}

	loginBody, err := json.Marshal(loginReq)
	require.NoError(t, err)

	// First login
	resp1, err := http.Post(
		suite.baseURL+"/api/v1/auth/login",
		"application/json",
		bytes.NewBuffer(loginBody),
	)
	require.NoError(t, err)
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp1.Body)

	var token1Resp models.AuthResponse
	err = json.NewDecoder(resp1.Body).Decode(&token1Resp)
	require.NoError(t, err)

	// Second login
	resp2, err := http.Post(
		suite.baseURL+"/api/v1/auth/login",
		"application/json",
		bytes.NewBuffer(loginBody),
	)
	require.NoError(t, err)
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp2.Body)

	var token2Resp models.AuthResponse
	err = json.NewDecoder(resp2.Body).Decode(&token2Resp)
	require.NoError(t, err)

	// Both tokens should be different
	assert.NotEqual(t, token1Resp.Token, token2Resp.Token, "tokens should be different")

	// Both tokens should be valid
	client := &http.Client{}

	// Validate token 1
	validateReq1, err := http.NewRequest("GET", suite.baseURL+"/api/v1/auth/validate", nil)
	require.NoError(t, err)
	validateReq1.Header.Set("Authorization", "Bearer "+token1Resp.Token)

	validateResp1, err := client.Do(validateReq1)
	require.NoError(t, err)
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(validateResp1.Body)

	assert.Equal(t, http.StatusOK, validateResp1.StatusCode, "token 1 should be valid")

	// Validate token 2
	validateReq2, err := http.NewRequest("GET", suite.baseURL+"/api/v1/auth/validate", nil)
	require.NoError(t, err)
	validateReq2.Header.Set("Authorization", "Bearer "+token2Resp.Token)

	validateResp2, err := client.Do(validateReq2)
	require.NoError(t, err)
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(validateResp2.Body)

	assert.Equal(t, http.StatusOK, validateResp2.StatusCode, "token 2 should be valid")
}

// TestInSuite runs the test suite
func TestAuthFlowIntegration(t *testing.T) {
	// Skip integration tests if not running in integration test mode
	if testing.Short() {
		t.Skip("Skipping integration tests in short mode")
	}

	suite.Run(t, new(AuthFlowTestSuite))
}
