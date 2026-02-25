package handlers

import (
	"net/http"

	"github.com/akhilsplendid/creatorhub/gateway-service/internal/middleware"
)

// UserResponse represents user information
type UserResponse struct {
	Success bool   `json:"success"`
	User    *User  `json:"user,omitempty"`
	Error   string `json:"error,omitempty"`
}

// User represents user data
type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

// GetCurrentUserHandler returns the current authenticated user's information
func GetCurrentUserHandler(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context (added by auth middleware)
	claims, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		respondJSON(w, http.StatusUnauthorized, UserResponse{
			Success: false,
			Error:   "Unauthorized",
		})
		return
	}

	// Return user information from JWT claims
	user := &User{
		ID:    claims.UserID,
		Email: claims.Email,
	}

	respondJSON(w, http.StatusOK, UserResponse{
		Success: true,
		User:    user,
	})
}
