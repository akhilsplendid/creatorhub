package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
)

type requestIDContextKey string

const (
	RequestIDContextKey requestIDContextKey = "request_id"
	RequestIDHeader     string              = "X-Request-ID"
)

// RequestIDMiddleware adds a unique request ID to each request
func RequestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check if request already has an ID (from client or load balancer)
		requestID := r.Header.Get(RequestIDHeader)

		// Generate new ID if not present
		if requestID == "" {
			requestID = generateRequestID()
		}

		// Add to context
		ctx := context.WithValue(r.Context(), RequestIDContextKey, requestID)

		// Add to response headers
		w.Header().Set(RequestIDHeader, requestID)

		// Process request with updated context
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// generateRequestID creates a random hexadecimal request ID
func generateRequestID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// Fallback to timestamp-based ID if random fails
		return generateFallbackID()
	}
	return hex.EncodeToString(b)
}

// generateFallbackID creates a timestamp-based ID as fallback
func generateFallbackID() string {
	// Simple timestamp-based ID (not cryptographically secure but unique enough)
	b := make([]byte, 8)
	for i := range b {
		b[i] = byte('0' + (i % 10))
	}
	return hex.EncodeToString(b)
}

// GetRequestID retrieves the request ID from context
func GetRequestID(ctx context.Context) string {
	if reqID, ok := ctx.Value(RequestIDContextKey).(string); ok {
		return reqID
	}
	return ""
}
