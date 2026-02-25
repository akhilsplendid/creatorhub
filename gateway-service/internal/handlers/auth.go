package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/akhilsplendid/creatorhub/gateway-service/internal/middleware"
	"github.com/akhilsplendid/creatorhub/gateway-service/internal/services"
	"github.com/google/uuid"
)

// LoginRequest represents login credentials
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginResponse represents login response with token
type LoginResponse struct {
	Success bool   `json:"success"`
	Token   string `json:"token,omitempty"`
	Error   string `json:"error,omitempty"`
}

// RegisterRequest represents registration data
type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

// RegisterResponse represents registration response
type RegisterResponse struct {
	Success bool   `json:"success"`
	UserID  string `json:"user_id,omitempty"`
	Token   string `json:"token,omitempty"`
	Error   string `json:"error,omitempty"`
}

// RefreshTokenRequest represents token refresh request
type RefreshTokenRequest struct {
	Token string `json:"token"`
}

// RefreshTokenResponse represents token refresh response
type RefreshTokenResponse struct {
	Success  bool   `json:"success"`
	NewToken string `json:"token,omitempty"`
	Error    string `json:"error,omitempty"`
}

// LoginHandler handles user login
func LoginHandler(authService *services.AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondJSON(w, http.StatusBadRequest, LoginResponse{
				Success: false,
				Error:   "Invalid request body",
			})
			return
		}

		// Validate input
		if req.Email == "" || req.Password == "" {
			respondJSON(w, http.StatusBadRequest, LoginResponse{
				Success: false,
				Error:   "Email and password are required",
			})
			return
		}

		// TODO: Verify credentials against database
		// For now, this is a placeholder - you'll need to implement user repository
		// For demo purposes, accepting any email/password and generating token
		userID := uuid.New().String()

		// Generate JWT token
		token, err := authService.GenerateToken(userID, req.Email)
		if err != nil {
			respondJSON(w, http.StatusInternalServerError, LoginResponse{
				Success: false,
				Error:   "Failed to generate token",
			})
			return
		}

		// Generate and store session
		sessionID, err := authService.GenerateSessionID()
		if err != nil {
			respondJSON(w, http.StatusInternalServerError, LoginResponse{
				Success: false,
				Error:   "Failed to create session",
			})
			return
		}

		if err := authService.StoreSession(sessionID, userID, 24*time.Hour); err != nil {
			// Log error but don't fail the login
		}

		respondJSON(w, http.StatusOK, LoginResponse{
			Success: true,
			Token:   token,
		})
	}
}

// RegisterHandler handles user registration
func RegisterHandler(authService *services.AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req RegisterRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondJSON(w, http.StatusBadRequest, RegisterResponse{
				Success: false,
				Error:   "Invalid request body",
			})
			return
		}

		// Validate input
		if req.Email == "" || req.Password == "" {
			respondJSON(w, http.StatusBadRequest, RegisterResponse{
				Success: false,
				Error:   "Email and password are required",
			})
			return
		}

		// Hash password
		passwordHash, err := authService.HashPassword(req.Password)
		if err != nil {
			respondJSON(w, http.StatusInternalServerError, RegisterResponse{
				Success: false,
				Error:   "Failed to process password",
			})
			return
		}

		// TODO: Save user to database
		// For now, this is a placeholder
		userID := uuid.New().String()
		_ = passwordHash // Will be saved to database

		// Generate token for auto-login after registration
		token, err := authService.GenerateToken(userID, req.Email)
		if err != nil {
			respondJSON(w, http.StatusInternalServerError, RegisterResponse{
				Success: false,
				Error:   "Failed to generate token",
			})
			return
		}

		respondJSON(w, http.StatusCreated, RegisterResponse{
			Success: true,
			UserID:  userID,
			Token:   token,
		})
	}
}

// LogoutHandler handles user logout
func LogoutHandler(authService *services.AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Get user from context (added by auth middleware)
		claims, ok := middleware.GetUserFromContext(r.Context())
		if !ok {
			respondJSON(w, http.StatusUnauthorized, map[string]interface{}{
				"success": false,
				"error":   "Unauthorized",
			})
			return
		}

		// Get token from header
		tokenString := extractToken(r)
		if tokenString == "" {
			respondJSON(w, http.StatusBadRequest, map[string]interface{}{
				"success": false,
				"error":   "No token provided",
			})
			return
		}

		// Revoke token
		if err := authService.RevokeToken(tokenString, claims.UserID); err != nil {
			respondJSON(w, http.StatusInternalServerError, map[string]interface{}{
				"success": false,
				"error":   "Failed to logout",
			})
			return
		}

		respondJSON(w, http.StatusOK, map[string]interface{}{
			"success": true,
			"message": "Logged out successfully",
		})
	}
}

// RefreshTokenHandler handles token refresh
func RefreshTokenHandler(authService *services.AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req RefreshTokenRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondJSON(w, http.StatusBadRequest, RefreshTokenResponse{
				Success: false,
				Error:   "Invalid request body",
			})
			return
		}

		// Refresh token
		newToken, err := authService.RefreshToken(req.Token)
		if err != nil {
			respondJSON(w, http.StatusUnauthorized, RefreshTokenResponse{
				Success: false,
				Error:   "Invalid or expired token",
			})
			return
		}

		respondJSON(w, http.StatusOK, RefreshTokenResponse{
			Success:  true,
			NewToken: newToken,
		})
	}
}

// extractToken extracts JWT token from Authorization header
func extractToken(r *http.Request) string {
	authHeader := r.Header.Get("Authorization")
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		return authHeader[7:]
	}
	return ""
}

// respondJSON is a helper to write JSON responses
func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}
