package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/akhilsplendid/creatorhub/gateway-service/internal/handlers"
	"github.com/akhilsplendid/creatorhub/gateway-service/internal/middleware"
	"github.com/akhilsplendid/creatorhub/gateway-service/internal/services"
	"github.com/gorilla/mux"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func main() {
	// Initialize structured logger
	logger, err := zap.NewProduction()
	if err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	// Load configuration
	port := getEnv("PORT", "8080")
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	redisPassword := getEnv("REDIS_PASSWORD", "")
	jwtSecret := getEnv("JWT_SECRET", "your-secret-key-change-in-production")

	logger.Info("Starting Gateway Service",
		zap.String("port", port),
		zap.String("redis", redisAddr),
	)

	// Initialize Redis client
	redisClient := redis.NewClient(&redis.Options{
		Addr:         redisAddr,
		Password:     redisPassword,
		DB:           0,
		PoolSize:     10,
		MinIdleConns: 5,
	})

	// Test Redis connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := redisClient.Ping(ctx).Err(); err != nil {
		logger.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	logger.Info("Successfully connected to Redis")

	// Initialize services
	authService := services.NewAuthService(redisClient, jwtSecret, logger)

	// Initialize router
	router := mux.NewRouter()

	// Middleware
	router.Use(middleware.LoggingMiddleware(logger))
	router.Use(middleware.RequestIDMiddleware)
	router.Use(middleware.CORSMiddleware)

	// Public endpoints (no auth required)
	router.HandleFunc("/health", handlers.HealthHandler).Methods("GET")
	router.HandleFunc("/ready", handlers.ReadyHandler(redisClient)).Methods("GET")
	router.HandleFunc("/api/v1/auth/login", handlers.LoginHandler(authService)).Methods("POST")
	router.HandleFunc("/api/v1/auth/register", handlers.RegisterHandler(authService)).Methods("POST")

	// Protected endpoints (auth required)
	protected := router.PathPrefix("/api/v1").Subrouter()
	protected.Use(middleware.JWTAuthMiddleware(authService))
	protected.Use(middleware.RateLimitMiddleware(redisClient, 100)) // 100 req/min

	// User routes
	protected.HandleFunc("/users/me", handlers.GetCurrentUserHandler).Methods("GET")
	protected.HandleFunc("/auth/logout", handlers.LogoutHandler(authService)).Methods("POST")
	protected.HandleFunc("/auth/refresh", handlers.RefreshTokenHandler(authService)).Methods("POST")

	// Create HTTP server
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		logger.Info("Gateway Service listening", zap.String("port", port))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Server failed to start", zap.Error(err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Give outstanding requests 30s to complete
	ctx, cancel = context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Fatal("Server forced to shutdown", zap.Error(err))
	}

	// Close Redis connection
	if err := redisClient.Close(); err != nil {
		logger.Error("Error closing Redis connection", zap.Error(err))
	}

	logger.Info("Server exited gracefully")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
