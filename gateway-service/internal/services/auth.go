package services

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	redis     *redis.Client
	jwtSecret []byte
	logger    *zap.Logger
}

// Claims represents JWT token claims (exported for use in middleware)
type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

func NewAuthService(redis *redis.Client, jwtSecret string, logger *zap.Logger) *AuthService {
	return &AuthService{
		redis:     redis,
		jwtSecret: []byte(jwtSecret),
		logger:    logger,
	}
}

// GenerateToken creates a new JWT token
func (s *AuthService) GenerateToken(userID, email string) (string, error) {
	expirationTime := time.Now().Add(24 * time.Hour)

	claims := &Claims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "creatorhub-gateway",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	// Store token in Redis with expiration
	ctx := context.Background()
	key := fmt.Sprintf("token:%s", userID)
	if err := s.redis.Set(ctx, key, tokenString, 24*time.Hour).Err(); err != nil {
		s.logger.Error("Failed to store token in Redis", zap.Error(err))
		// Don't fail if Redis fails - token is still valid
	}

	return tokenString, nil
}

// ValidateToken checks if a token is valid
func (s *AuthService) ValidateToken(tokenString string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.jwtSecret, nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	// Check if token is revoked in Redis
	ctx := context.Background()
	revokedKey := fmt.Sprintf("revoked:%s", tokenString)
	exists, err := s.redis.Exists(ctx, revokedKey).Result()
	if err != nil {
		s.logger.Error("Failed to check token revocation", zap.Error(err))
		// Continue anyway - Redis failure shouldn't block auth
	} else if exists > 0 {
		return nil, fmt.Errorf("token has been revoked")
	}

	return claims, nil
}

// RevokeToken adds a token to the revocation list
func (s *AuthService) RevokeToken(tokenString string, userID string) error {
	ctx := context.Background()

	// Add to revoked tokens set
	revokedKey := fmt.Sprintf("revoked:%s", tokenString)
	if err := s.redis.Set(ctx, revokedKey, userID, 24*time.Hour).Err(); err != nil {
		return fmt.Errorf("failed to revoke token: %w", err)
	}

	// Remove from active tokens
	tokenKey := fmt.Sprintf("token:%s", userID)
	if err := s.redis.Del(ctx, tokenKey).Err(); err != nil {
		s.logger.Error("Failed to delete active token", zap.Error(err))
	}

	return nil
}

// HashPassword creates a bcrypt hash of the password
func (s *AuthService) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}
	return string(hash), nil
}

// CheckPassword compares a password with its hash
func (s *AuthService) CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GenerateSessionID creates a random session ID
func (s *AuthService) GenerateSessionID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("failed to generate session ID: %w", err)
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// StoreSession stores user session in Redis
func (s *AuthService) StoreSession(sessionID, userID string, duration time.Duration) error {
	ctx := context.Background()
	key := fmt.Sprintf("session:%s", sessionID)

	if err := s.redis.Set(ctx, key, userID, duration).Err(); err != nil {
		return fmt.Errorf("failed to store session: %w", err)
	}

	return nil
}

// GetSession retrieves user ID from session
func (s *AuthService) GetSession(sessionID string) (string, error) {
	ctx := context.Background()
	key := fmt.Sprintf("session:%s", sessionID)

	userID, err := s.redis.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", fmt.Errorf("session not found")
	} else if err != nil {
		return "", fmt.Errorf("failed to get session: %w", err)
	}

	return userID, nil
}

// DeleteSession removes a session from Redis
func (s *AuthService) DeleteSession(sessionID string) error {
	ctx := context.Background()
	key := fmt.Sprintf("session:%s", sessionID)

	if err := s.redis.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}

	return nil
}

// RefreshToken generates a new token with extended expiration
func (s *AuthService) RefreshToken(oldToken string) (string, error) {
	// Validate old token
	claims, err := s.ValidateToken(oldToken)
	if err != nil {
		return "", fmt.Errorf("invalid token: %w", err)
	}

	// Generate new token
	newToken, err := s.GenerateToken(claims.UserID, claims.Email)
	if err != nil {
		return "", fmt.Errorf("failed to generate new token: %w", err)
	}

	// Optionally revoke old token
	if err := s.RevokeToken(oldToken, claims.UserID); err != nil {
		s.logger.Error("Failed to revoke old token during refresh", zap.Error(err))
		// Don't fail the refresh if revocation fails
	}

	return newToken, nil
}
