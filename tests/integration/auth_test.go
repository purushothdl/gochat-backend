package integration

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/purushothdl/gochat-backend/internal/config"
	"github.com/purushothdl/gochat-backend/internal/domain/auth"
	"github.com/purushothdl/gochat-backend/internal/infrastructure/email"
	"github.com/purushothdl/gochat-backend/internal/infrastructure/postgres"
	"github.com/purushothdl/gochat-backend/tests/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type AuthIntegrationTestSuite struct {
	db         *postgres.AuthRepository
	userRepo   *postgres.UserRepository
	passReset  *postgres.PasswordResetRepository
	email      *email.ResendService
	config     *config.Config
	service    *auth.Service
	cleanup    func()
}

func setupAuthIntegrationTest(t *testing.T) *AuthIntegrationTestSuite {
	t.Helper()
	
	ctx := context.Background()
	
	// Start PostgreSQL container
	testDB, err := NewTestDatabase(ctx)
	require.NoError(t, err, "Failed to start test database")
	
	// Skip tests if using mock database
	if testDB.IsMock {
		t.Skip("Skipping integration test - database not available")
	}
	
	// Run migrations
	err = testDB.RunMigrations()
	require.NoError(t, err, "Failed to run migrations")
	
	// Create repositories
	authRepo := postgres.NewAuthRepository(testDB.GetConnectionPool())
	userRepo := postgres.NewUserRepository(testDB.GetConnectionPool())
	passResetRepo := postgres.NewPasswordResetRepository(testDB.GetConnectionPool())
	
	// Create test configuration
	cfg := testutils.NewTestConfig()
	cfg.JWT.Secret = "test-secret-key-for-integration-tests"
	
	// Create email service with test configuration
	emailConfig := &config.ResendConfig{
		APIKey:    "test-api-key",
		FromEmail: "test@example.com",
		FromName:  "Test Service",
	}
	emailService := email.NewResendService(emailConfig)
	
	// Create auth service
	service := auth.NewService(authRepo, userRepo, passResetRepo, emailService, cfg, testutils.NewTestLogger(t))
	
	cleanup := func() {
		testDB.Cleanup(ctx)
	}
	
	return &AuthIntegrationTestSuite{
		db:        authRepo,
		userRepo:  userRepo,
		passReset: passResetRepo,
		email:     emailService,
		config:    cfg,
		service:   service,
		cleanup:   cleanup,
	}
}

func TestAuthService_UserRegistration(t *testing.T) {
	suite := setupAuthIntegrationTest(t)
	defer suite.cleanup()
	
	ctx := context.Background()
	
	// Create mock HTTP response writer for cookie setting
	w := httptest.NewRecorder()
	
	registerReq := auth.RegisterRequest{
		Email:    "test@example.com",
		Password: "SecurePassword123!",
		Name:     "John Doe",
	}
	
	authResponse, err := suite.service.Register(ctx, registerReq, w, "test-device", "192.168.1.1", "Test-Browser")
	require.NoError(t, err)
	
	assert.NotEmpty(t, authResponse.User.ID)
	assert.Equal(t, registerReq.Email, authResponse.User.Email)
	assert.Equal(t, registerReq.Name, authResponse.User.Name)
	assert.False(t, authResponse.User.IsVerified)
	assert.NotEmpty(t, authResponse.User.CreatedAt)
	
	assert.NotEmpty(t, authResponse.AccessToken)
	assert.NotEmpty(t, authResponse.ExpiresAt)
	
	// Verify user was actually created in database
	retrievedUser, err := suite.userRepo.GetByIDShared(ctx, authResponse.User.ID)
	require.NoError(t, err)
	assert.Equal(t, authResponse.User.ID, retrievedUser.ID)
	assert.Equal(t, authResponse.User.Email, retrievedUser.Email)
}

func TestAuthService_UserLogin(t *testing.T) {
	suite := setupAuthIntegrationTest(t)
	defer suite.cleanup()
	
	ctx := context.Background()
	
	// First register a user
	w := httptest.NewRecorder()
	registerReq := auth.RegisterRequest{
		Email:    "login@example.com",
		Password: "SecurePassword123!",
		Name:     "Jane Doe",
	}
	
	authResponse, err := suite.service.Register(ctx, registerReq, w, "test-device-123", "192.168.1.100", "Mozilla/5.0 Test Browser")
	require.NoError(t, err)
	
	// Now login with the same credentials
	loginW := httptest.NewRecorder()
	loginReq := auth.LoginRequest{
		Email:    registerReq.Email,
		Password: registerReq.Password,
	}
	
	loginResponse, err := suite.service.Login(ctx, loginReq, loginW, "test-device-123", "192.168.1.100", "Mozilla/5.0 Test Browser")
	require.NoError(t, err)
	
	assert.Equal(t, authResponse.User.ID, loginResponse.User.ID)
	assert.NotEmpty(t, loginResponse.AccessToken)
	assert.NotEmpty(t, loginResponse.ExpiresAt)
	
	// Verify refresh token was stored
	refreshTokens, err := suite.db.GetUserRefreshTokens(ctx, authResponse.User.ID)
	require.NoError(t, err)
	assert.Len(t, refreshTokens, 1)
	assert.Equal(t, "test-device-123", refreshTokens[0].DeviceInfo)
}

func TestAuthService_InvalidLogin(t *testing.T) {
	suite := setupAuthIntegrationTest(t)
	defer suite.cleanup()
	
	ctx := context.Background()
	
	w := httptest.NewRecorder()
	loginReq := auth.LoginRequest{
		Email:    "nonexistent@example.com",
		Password: "WrongPassword123!",
	}
	
	_, err := suite.service.Login(ctx, loginReq, w, "test-device-123", "192.168.1.100", "Test-Browser")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid credentials")
}

func TestAuthService_PasswordResetFlow(t *testing.T) {
	suite := setupAuthIntegrationTest(t)
	defer suite.cleanup()
	
	ctx := context.Background()
	
	// Register a user first
	w := httptest.NewRecorder()
	registerReq := auth.RegisterRequest{
		Email:    "reset@example.com",
		Password: "SecurePassword123!",
		Name:     "Reset User",
	}
	
	authResponse, err := suite.service.Register(ctx, registerReq, w, "reset-test-device", "192.168.1.100", "Test-Browser")
	require.NoError(t, err)
	
	// Request password reset
	err = suite.service.ForgotPassword(ctx, registerReq.Email)
	require.NoError(t, err)
	
	// Verify reset token was created (in real implementation, this would involve checking email)
	// For integration test, we'll check the database directly
	resetTokens, err := suite.passReset.GetValidTokensByEmail(ctx, registerReq.Email)
	require.NoError(t, err)
	assert.Len(t, resetTokens, 1)
	assert.Equal(t, authResponse.User.ID, resetTokens[0].UserID)
	
	// Reset password with the token
	err = suite.service.ResetPassword(ctx, resetTokens[0].Token, "NewSecurePassword456!")
	require.NoError(t, err)
	
	// Verify password was changed by trying to login with new password
	newLoginW := httptest.NewRecorder()
	loginReq := auth.LoginRequest{
		Email:    registerReq.Email,
		Password: "NewSecurePassword456!",
	}
	
	_, err = suite.service.Login(ctx, loginReq, newLoginW, "reset-test-device-2", "192.168.1.100", "Test-Browser")
	require.NoError(t, err)
	
	// Old password should not work
	oldLoginW := httptest.NewRecorder()
	oldLoginReq := auth.LoginRequest{
		Email:    registerReq.Email,
		Password: "SecurePassword123!",
	}
	
	_, err = suite.service.Login(ctx, oldLoginReq, oldLoginW, "reset-test-device-3", "192.168.1.100", "Test-Browser")
	assert.Error(t, err)
}

func TestAuthService_TokenRefresh(t *testing.T) {
	suite := setupAuthIntegrationTest(t)
	defer suite.cleanup()
	
	ctx := context.Background()
	
	// Register and login user
	w := httptest.NewRecorder()
	registerReq := auth.RegisterRequest{
		Email:    "refresh@example.com",
		Password: "SecurePassword123!",
		Name:     "Refresh User",
	}
	
	authResponse, err := suite.service.Register(ctx, registerReq, w, "refresh-test-device", "192.168.1.100", "Test-Browser")
	require.NoError(t, err)
	
	// Get refresh token from cookies (simulating what would happen in real app)
	cookies := w.Result().Cookies()
	var refreshToken string
	for _, cookie := range cookies {
		if cookie.Name == "refresh_token" {
			refreshToken = cookie.Value
			break
		}
	}
	require.NotEmpty(t, refreshToken)
	
	// Refresh the access token
	newTokens, err := suite.service.RefreshAccessToken(ctx, refreshToken, "refresh-test-device", "192.168.1.100", "Test-Browser")
	require.NoError(t, err)
	
	assert.NotEmpty(t, newTokens.AccessToken)
	assert.NotEqual(t, authResponse.AccessToken, newTokens.AccessToken)
	
	// Old refresh token should be invalidated (this will depend on the implementation)
	// For now, just verify we got a new access token
	assert.True(t, newTokens.ExpiresAt.After(time.Now()))
}

func TestAuthService_DeviceManagement(t *testing.T) {
	suite := setupAuthIntegrationTest(t)
	defer suite.cleanup()
	
	ctx := context.Background()
	
	// Register user
	w := httptest.NewRecorder()
	registerReq := auth.RegisterRequest{
		Email:    "devices@example.com",
		Password: "SecurePassword123!",
		Name:     "Multi Device User",
	}
	
	authResponse, err := suite.service.Register(ctx, registerReq, w, "initial-device", "192.168.1.100", "Test-Browser")
	require.NoError(t, err)
	
	// Login from multiple devices
	devices := []string{"device-1", "device-2", "device-3"}
	
	for _, deviceID := range devices {
		deviceW := httptest.NewRecorder()
		loginReq := auth.LoginRequest{
			Email:    registerReq.Email,
			Password: registerReq.Password,
		}
		
		_, err := suite.service.Login(ctx, loginReq, deviceW, deviceID, "192.168.1.100", "Test-Browser")
		require.NoError(t, err)
	}
	
	// Verify all devices are registered
	storedTokens, err := suite.db.GetUserRefreshTokens(ctx, authResponse.User.ID)
	require.NoError(t, err)
	assert.Len(t, storedTokens, 4) // Initial device + 3 new devices
	
	// Logout from one device using the service method
	err = suite.service.LogoutDevice(ctx, authResponse.User.ID, storedTokens[0].ID)
	require.NoError(t, err)
	
	// Verify device was logged out
	storedTokens, err = suite.db.GetUserRefreshTokens(ctx, authResponse.User.ID)
	require.NoError(t, err)
	assert.Len(t, storedTokens, 3)
	
	// Verify the correct device was removed
	for _, token := range storedTokens {
		assert.NotEqual(t, "initial-device", token.DeviceInfo)
	}
}

func TestAuthService_DuplicateEmail(t *testing.T) {
	suite := setupAuthIntegrationTest(t)
	defer suite.cleanup()
	
	ctx := context.Background()
	
	registerReq := auth.RegisterRequest{
		Email:    "duplicate@example.com",
		Password: "SecurePassword123!",
		Name:     "First User",
	}
	
	// Register first user
	w1 := httptest.NewRecorder()
	_, err := suite.service.Register(ctx, registerReq, w1, "device-1", "192.168.1.100", "Test-Browser")
	require.NoError(t, err)
	
	// Try to register with same email
	w2 := httptest.NewRecorder()
	_, err = suite.service.Register(ctx, registerReq, w2, "device-2", "192.168.1.100", "Test-Browser")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}