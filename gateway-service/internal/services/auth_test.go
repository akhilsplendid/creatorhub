package services

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func setupTestAuthService() (*AuthService, *redis.Client) {
	// Create test Redis client (assumes Redis is running on localhost)
	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   1, // Use DB 1 for tests
	})

	logger, _ := zap.NewDevelopment()

	authService := NewAuthService(redisClient, "test-secret-key", logger)
	return authService, redisClient
}

func TestGenerateToken(t *testing.T) {
	authService, redisClient := setupTestAuthService()
	defer redisClient.Close()

	userID := "test-user-123"
	email := "test@example.com"

	token, err := authService.GenerateToken(userID, email)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	if token == "" {
		t.Error("Generated token is empty")
	}

	t.Logf("Generated token: %s", token[:20]+"...") // Log first 20 chars
}

func TestValidateToken(t *testing.T) {
	authService, redisClient := setupTestAuthService()
	defer redisClient.Close()

	userID := "test-user-123"
	email := "test@example.com"

	// Generate token
	token, err := authService.GenerateToken(userID, email)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	// Validate token
	claims, err := authService.ValidateToken(token)
	if err != nil {
		t.Fatalf("Failed to validate token: %v", err)
	}

	if claims.UserID != userID {
		t.Errorf("Expected UserID %s, got %s", userID, claims.UserID)
	}

	if claims.Email != email {
		t.Errorf("Expected Email %s, got %s", email, claims.Email)
	}
}

func TestValidateInvalidToken(t *testing.T) {
	authService, redisClient := setupTestAuthService()
	defer redisClient.Close()

	invalidToken := "invalid.token.string"

	_, err := authService.ValidateToken(invalidToken)
	if err == nil {
		t.Error("Expected error for invalid token, got nil")
	}
}

func TestRevokeToken(t *testing.T) {
	authService, redisClient := setupTestAuthService()
	defer redisClient.Close()
	defer redisClient.FlushDB(context.Background()) // Clean up after test

	userID := "test-user-123"
	email := "test@example.com"

	// Generate token
	token, err := authService.GenerateToken(userID, email)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	// Validate token (should work)
	_, err = authService.ValidateToken(token)
	if err != nil {
		t.Fatalf("Token should be valid before revocation: %v", err)
	}

	// Revoke token
	err = authService.RevokeToken(token, userID)
	if err != nil {
		t.Fatalf("Failed to revoke token: %v", err)
	}

	// Validate token again (should fail)
	_, err = authService.ValidateToken(token)
	if err == nil {
		t.Error("Expected error for revoked token, got nil")
	}
}

func TestHashPassword(t *testing.T) {
	authService, redisClient := setupTestAuthService()
	defer redisClient.Close()

	password := "secure-password-123"

	hash, err := authService.HashPassword(password)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	if hash == "" {
		t.Error("Hash is empty")
	}

	if hash == password {
		t.Error("Hash should not be same as password")
	}
}

func TestCheckPassword(t *testing.T) {
	authService, redisClient := setupTestAuthService()
	defer redisClient.Close()

	password := "secure-password-123"

	// Hash password
	hash, err := authService.HashPassword(password)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	// Check correct password
	if !authService.CheckPassword(password, hash) {
		t.Error("Password check failed for correct password")
	}

	// Check incorrect password
	if authService.CheckPassword("wrong-password", hash) {
		t.Error("Password check succeeded for incorrect password")
	}
}

func TestGenerateSessionID(t *testing.T) {
	authService, redisClient := setupTestAuthService()
	defer redisClient.Close()

	sessionID, err := authService.GenerateSessionID()
	if err != nil {
		t.Fatalf("Failed to generate session ID: %v", err)
	}

	if sessionID == "" {
		t.Error("Session ID is empty")
	}

	// Generate another session ID
	sessionID2, err := authService.GenerateSessionID()
	if err != nil {
		t.Fatalf("Failed to generate second session ID: %v", err)
	}

	// Session IDs should be different
	if sessionID == sessionID2 {
		t.Error("Session IDs should be unique")
	}
}

func TestSessionManagement(t *testing.T) {
	authService, redisClient := setupTestAuthService()
	defer redisClient.Close()
	defer redisClient.FlushDB(context.Background())

	sessionID := "test-session-123"
	userID := "test-user-123"

	// Store session
	err := authService.StoreSession(sessionID, userID, 1*time.Minute)
	if err != nil {
		t.Fatalf("Failed to store session: %v", err)
	}

	// Get session
	retrievedUserID, err := authService.GetSession(sessionID)
	if err != nil {
		t.Fatalf("Failed to get session: %v", err)
	}

	if retrievedUserID != userID {
		t.Errorf("Expected UserID %s, got %s", userID, retrievedUserID)
	}

	// Delete session
	err = authService.DeleteSession(sessionID)
	if err != nil {
		t.Fatalf("Failed to delete session: %v", err)
	}

	// Get session again (should fail)
	_, err = authService.GetSession(sessionID)
	if err == nil {
		t.Error("Expected error for deleted session, got nil")
	}
}

func TestRefreshToken(t *testing.T) {
	authService, redisClient := setupTestAuthService()
	defer redisClient.Close()
	defer redisClient.FlushDB(context.Background())

	userID := "test-user-123"
	email := "test@example.com"

	// Generate original token
	oldToken, err := authService.GenerateToken(userID, email)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	// Wait a bit to ensure different token generation time
	time.Sleep(1 * time.Second)

	// Refresh token
	newToken, err := authService.RefreshToken(oldToken)
	if err != nil {
		t.Fatalf("Failed to refresh token: %v", err)
	}

	if newToken == "" {
		t.Error("New token is empty")
	}

	// Tokens should be different (different issued-at timestamps)
	if newToken == oldToken {
		t.Error("New token should be different from old token")
	}

	// Validate new token
	claims, err := authService.ValidateToken(newToken)
	if err != nil {
		t.Fatalf("Failed to validate new token: %v", err)
	}

	if claims.UserID != userID {
		t.Errorf("Expected UserID %s, got %s", userID, claims.UserID)
	}

	// Old token should be revoked
	_, err = authService.ValidateToken(oldToken)
	if err == nil {
		t.Error("Expected old token to be revoked")
	}
}
