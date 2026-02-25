package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/akhilsplendid/creatorhub/gateway-service/internal/services"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func setupTestHandler() (*services.AuthService, *redis.Client) {
	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   1, // Use DB 1 for tests
	})

	logger, _ := zap.NewDevelopment()
	authService := services.NewAuthService(redisClient, "test-secret-key", logger)

	return authService, redisClient
}

func TestLoginHandler(t *testing.T) {
	authService, redisClient := setupTestHandler()
	defer redisClient.Close()

	handler := LoginHandler(authService)

	tests := []struct {
		name           string
		body           LoginRequest
		expectedStatus int
		expectToken    bool
	}{
		{
			name: "Valid login",
			body: LoginRequest{
				Email:    "test@example.com",
				Password: "password123",
			},
			expectedStatus: http.StatusOK,
			expectToken:    true,
		},
		{
			name: "Missing email",
			body: LoginRequest{
				Email:    "",
				Password: "password123",
			},
			expectedStatus: http.StatusBadRequest,
			expectToken:    false,
		},
		{
			name: "Missing password",
			body: LoginRequest{
				Email:    "test@example.com",
				Password: "",
			},
			expectedStatus: http.StatusBadRequest,
			expectToken:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.body)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rr.Code)
			}

			var response LoginResponse
			json.NewDecoder(rr.Body).Decode(&response)

			if tt.expectToken && response.Token == "" {
				t.Error("Expected token in response, got empty string")
			}

			if !tt.expectToken && response.Token != "" {
				t.Error("Expected no token in response, got token")
			}
		})
	}
}

func TestRegisterHandler(t *testing.T) {
	authService, redisClient := setupTestHandler()
	defer redisClient.Close()

	handler := RegisterHandler(authService)

	tests := []struct {
		name           string
		body           RegisterRequest
		expectedStatus int
		expectToken    bool
	}{
		{
			name: "Valid registration",
			body: RegisterRequest{
				Email:    "newuser@example.com",
				Password: "password123",
				Name:     "Test User",
			},
			expectedStatus: http.StatusCreated,
			expectToken:    true,
		},
		{
			name: "Missing email",
			body: RegisterRequest{
				Email:    "",
				Password: "password123",
				Name:     "Test User",
			},
			expectedStatus: http.StatusBadRequest,
			expectToken:    false,
		},
		{
			name: "Missing password",
			body: RegisterRequest{
				Email:    "newuser@example.com",
				Password: "",
				Name:     "Test User",
			},
			expectedStatus: http.StatusBadRequest,
			expectToken:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.body)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rr.Code)
			}

			var response RegisterResponse
			json.NewDecoder(rr.Body).Decode(&response)

			if tt.expectToken && response.Token == "" {
				t.Error("Expected token in response, got empty string")
			}

			if !tt.expectToken && response.Token != "" {
				t.Error("Expected no token in response, got token")
			}
		})
	}
}

func TestRefreshTokenHandler(t *testing.T) {
	authService, redisClient := setupTestHandler()
	defer redisClient.Close()

	// Generate a valid token first
	token, err := authService.GenerateToken("test-user-123", "test@example.com")
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	handler := RefreshTokenHandler(authService)

	tests := []struct {
		name           string
		body           RefreshTokenRequest
		expectedStatus int
		expectNewToken bool
	}{
		{
			name: "Valid token refresh",
			body: RefreshTokenRequest{
				Token: token,
			},
			expectedStatus: http.StatusOK,
			expectNewToken: true,
		},
		{
			name: "Invalid token",
			body: RefreshTokenRequest{
				Token: "invalid.token.string",
			},
			expectedStatus: http.StatusUnauthorized,
			expectNewToken: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.body)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rr.Code)
			}

			var response RefreshTokenResponse
			json.NewDecoder(rr.Body).Decode(&response)

			if tt.expectNewToken && response.NewToken == "" {
				t.Error("Expected new token in response, got empty string")
			}

			if !tt.expectNewToken && response.NewToken != "" {
				t.Error("Expected no new token in response, got token")
			}
		})
	}
}

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()

	HealthHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, rr.Code)
	}

	var response HealthResponse
	json.NewDecoder(rr.Body).Decode(&response)

	if response.Status != "healthy" {
		t.Errorf("Expected status 'healthy', got '%s'", response.Status)
	}
}
