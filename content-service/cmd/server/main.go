package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/akhilsplendid/creatorhub/content-service/internal/cache"
	"github.com/akhilsplendid/creatorhub/content-service/internal/handlers"
	"github.com/akhilsplendid/creatorhub/content-service/internal/services"
	"github.com/gocql/gocql"
	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

func main() {
	// Initialize logger
	logger, err := zap.NewProduction()
	if err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	// Load configuration from environment
	config := loadConfig()

	logger.Info("Starting Content Service",
		zap.String("port", config.Port),
		zap.String("cassandra", config.CassandraHost),
		zap.String("redis", config.RedisAddr),
	)

	// Initialize Cassandra connection
	cassandraSession, err := initCassandra(config, logger)
	if err != nil {
		logger.Fatal("Failed to connect to Cassandra", zap.Error(err))
	}
	defer cassandraSession.Close()

	// Initialize three-tier cache
	cacheConfig := cache.CacheConfig{
		RedisAddr:      config.RedisAddr,
		RedisPassword:  config.RedisPassword,
		MemcachedAddrs: config.MemcachedAddrs,
	}

	threeCache, err := cache.NewThreeTierCache(cacheConfig, logger)
	if err != nil {
		logger.Fatal("Failed to initialize cache", zap.Error(err))
	}
	defer threeCache.Close()

	// Initialize services
	contentService := services.NewContentService(cassandraSession, threeCache, logger)

	// Initialize handlers
	contentHandler := handlers.NewContentHandler(contentService, logger)

	// Setup router
	router := mux.NewRouter()

	// Health check endpoints
	router.HandleFunc("/health", healthHandler).Methods("GET")
	router.HandleFunc("/ready", readyHandler(cassandraSession, threeCache)).Methods("GET")

	// Content API routes
	api := router.PathPrefix("/api/v1").Subrouter()

	// Content endpoints
	api.HandleFunc("/content", contentHandler.CreateContent).Methods("POST")
	api.HandleFunc("/content", contentHandler.ListContent).Methods("GET")
	api.HandleFunc("/content/{id}", contentHandler.GetContent).Methods("GET")
	api.HandleFunc("/content/{id}", contentHandler.UpdateContent).Methods("PUT")
	api.HandleFunc("/content/{id}", contentHandler.DeleteContent).Methods("DELETE")

	// Create HTTP server
	server := &http.Server{
		Addr:         ":" + config.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		logger.Info("Content Service listening", zap.String("port", config.Port))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Server failed to start", zap.Error(err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Fatal("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Server exited gracefully")
}

// Config holds application configuration
type Config struct {
	Port           string
	CassandraHost  string
	CassandraKeyspace string
	RedisAddr      string
	RedisPassword  string
	MemcachedAddrs []string
}

// loadConfig loads configuration from environment variables
func loadConfig() Config {
	return Config{
		Port:              getEnv("PORT", "8081"),
		CassandraHost:     getEnv("CASSANDRA_HOST", "localhost"),
		CassandraKeyspace: getEnv("CASSANDRA_KEYSPACE", "creatorhub"),
		RedisAddr:         getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:     getEnv("REDIS_PASSWORD", ""),
		MemcachedAddrs:    []string{getEnv("MEMCACHED_ADDR", "localhost:11211")},
	}
}

// initCassandra initializes Cassandra session
func initCassandra(config Config, logger *zap.Logger) (*gocql.Session, error) {
	cluster := gocql.NewCluster(config.CassandraHost)
	cluster.Keyspace = config.CassandraKeyspace
	cluster.Consistency = gocql.Quorum
	cluster.Timeout = 10 * time.Second
	cluster.ConnectTimeout = 10 * time.Second
	cluster.NumConns = 2

	session, err := cluster.CreateSession()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Cassandra: %w", err)
	}

	logger.Info("Successfully connected to Cassandra")
	return session, nil
}

// healthHandler returns basic health status
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy"}`))
}

// readyHandler checks if dependencies are ready
func readyHandler(cassandraSession *gocql.Session, cache *cache.ThreeTierCache) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Check Cassandra
		if err := cassandraSession.Query("SELECT now() FROM system.local").Exec(); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(`{"status":"not_ready","reason":"cassandra_unavailable"}`))
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ready"}`))
	}
}

// getEnv gets environment variable or returns default
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
