package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

// RateLimitMiddleware implements Redis-based rate limiting
// limit: maximum number of requests per minute per user
func RateLimitMiddleware(redisClient *redis.Client, limit int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get user ID from context (for authenticated users)
			userID := "anonymous"
			if claims, ok := GetUserFromContext(r.Context()); ok {
				userID = claims.UserID
			} else {
				// Fall back to IP address for anonymous users
				userID = r.RemoteAddr
			}

			// Create rate limit key
			key := fmt.Sprintf("ratelimit:%s", userID)

			// Increment counter
			count, err := redisClient.Incr(r.Context(), key).Result()
			if err != nil {
				// If Redis fails, allow the request (fail open)
				next.ServeHTTP(w, r)
				return
			}

			// Set expiration on first request
			if count == 1 {
				redisClient.Expire(r.Context(), key, time.Minute)
			}

			// Check if limit exceeded
			if count > int64(limit) {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
				w.Header().Set("X-RateLimit-Remaining", "0")
				w.Header().Set("Retry-After", "60")
				w.WriteHeader(http.StatusTooManyRequests)
				w.Write([]byte(`{"error":"rate limit exceeded","retry_after_seconds":60}`))
				return
			}

			// Add rate limit headers
			remaining := limit - int(count)
			w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
			w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))

			next.ServeHTTP(w, r)
		})
	}
}

// AdvancedRateLimitMiddleware implements token bucket algorithm with burst capacity
func AdvancedRateLimitMiddleware(redisClient *redis.Client, refillRate int, burstCapacity int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID := "anonymous"
			if claims, ok := GetUserFromContext(r.Context()); ok {
				userID = claims.UserID
			} else {
				userID = r.RemoteAddr
			}

			key := fmt.Sprintf("ratelimit:bucket:%s", userID)
			timestampKey := fmt.Sprintf("ratelimit:timestamp:%s", userID)

			// Get current token count
			tokens, err := redisClient.Get(r.Context(), key).Int()
			if err == redis.Nil {
				// First request - initialize with full capacity
				tokens = burstCapacity
			} else if err != nil {
				// Redis error - fail open
				next.ServeHTTP(w, r)
				return
			}

			// Get last refill timestamp
			lastRefill, err := redisClient.Get(r.Context(), timestampKey).Int64()
			if err != nil {
				lastRefill = time.Now().Unix()
			}

			// Calculate tokens to add based on time elapsed
			now := time.Now().Unix()
			elapsed := now - lastRefill
			tokensToAdd := int(elapsed) * refillRate / 60 // refillRate per minute

			// Refill tokens (capped at burst capacity)
			tokens += tokensToAdd
			if tokens > burstCapacity {
				tokens = burstCapacity
			}

			// Check if we have tokens available
			if tokens < 1 {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", refillRate))
				w.Header().Set("X-RateLimit-Remaining", "0")
				w.WriteHeader(http.StatusTooManyRequests)
				w.Write([]byte(`{"error":"rate limit exceeded"}`))
				return
			}

			// Consume one token
			tokens--

			// Update Redis
			redisClient.Set(r.Context(), key, tokens, 5*time.Minute)
			redisClient.Set(r.Context(), timestampKey, now, 5*time.Minute)

			w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", refillRate))
			w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", tokens))

			next.ServeHTTP(w, r)
		})
	}
}
