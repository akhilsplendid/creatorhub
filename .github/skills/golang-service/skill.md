---
name: "Golang Microservice Development"
description: "Use this skill when developing Golang microservices for CreatorHub (Gateway, Content, AI services). Provides architecture patterns, performance optimization, and best practices for building scalable Go services."
---

# Golang Microservice Development Skill

## When to Use
- Building new Golang services (gateway-service, content-service, ai-service)
- Refactoring existing Go code
- Implementing REST APIs in Go
- Adding caching layers (Redis)
- Performance optimization

## Architecture Guidelines

### Project Structure
```
service-name/
├── cmd/
│   └── server/
│       └── main.go          # Entry point
├── internal/
│   ├── handlers/            # HTTP handlers
│   ├── middleware/          # Auth, logging, etc.
│   ├── models/              # Data models
│   ├── repository/          # Data access
│   └── services/            # Business logic
├── pkg/
│   └── utils/               # Shared utilities
├── go.mod
└── Dockerfile
```

### Mandatory Standards

1. **Error Handling**
   - NEVER ignore errors
   - Always wrap errors with context: `fmt.Errorf("failed to connect: %w", err)`
   - Use custom error types for business logic errors

2. **HTTP Handlers**
   - Use Gorilla Mux or Chi router
   - Always set proper status codes
   - Return JSON responses with consistent structure:
   ```go
   type Response struct {
       Success bool        `json:"success"`
       Data    interface{} `json:"data,omitempty"`
       Error   string      `json:"error,omitempty"`
   }
   ```

3. **Configuration**
   - Use environment variables
   - Provide sensible defaults
   - Never hardcode secrets

4. **Logging**
   - Use structured logging (zap or zerolog)
   - Include request IDs
   - Log at appropriate levels (DEBUG, INFO, WARN, ERROR)

5. **Performance**
   - Use connection pooling for databases
   - Implement graceful shutdown
   - Add health check endpoints (`/health`, `/ready`)
   - Use contexts for timeout management

## Redis Integration Pattern

```go
// Always use Redis with connection pooling
type RedisClient struct {
    client *redis.Client
}

func NewRedisClient() *RedisClient {
    rdb := redis.NewClient(&redis.Options{
        Addr:         os.Getenv("REDIS_ADDR"),
        Password:     os.Getenv("REDIS_PASSWORD"),
        DB:           0,
        PoolSize:     10,
        MinIdleConns: 5,
    })

    return &RedisClient{client: rdb}
}

// Cache-aside pattern
func (r *RedisClient) GetWithFallback(ctx context.Context, key string, fetchFn func() (interface{}, error)) (interface{}, error) {
    // Try cache first
    val, err := r.client.Get(ctx, key).Result()
    if err == nil {
        return val, nil
    }

    // Cache miss - fetch from source
    data, err := fetchFn()
    if err != nil {
        return nil, err
    }

    // Store in cache
    r.client.Set(ctx, key, data, 5*time.Minute)
    return data, nil
}
```

## Authentication Middleware Pattern

```go
func JWTAuthMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        tokenString := r.Header.Get("Authorization")
        if tokenString == "" {
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return
        }

        // Validate token (check Redis for revoked tokens)
        token, err := validateJWT(tokenString)
        if err != nil {
            http.Error(w, "Invalid token", http.StatusUnauthorized)
            return
        }

        // Add user context
        ctx := context.WithValue(r.Context(), "user", token.Claims)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

## Rate Limiting Pattern

```go
// Redis-based rate limiting
func RateLimitMiddleware(redisClient *redis.Client, limit int) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            key := "ratelimit:" + getUserID(r)

            count, err := redisClient.Incr(r.Context(), key).Result()
            if err != nil {
                http.Error(w, "Internal error", http.StatusInternalServerError)
                return
            }

            if count == 1 {
                redisClient.Expire(r.Context(), key, time.Minute)
            }

            if count > int64(limit) {
                http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
                return
            }

            next.ServeHTTP(w, r)
        })
    }
}
```

## Testing Requirements

1. **Unit Tests**
   - Minimum 80% coverage
   - Use table-driven tests
   - Mock external dependencies

2. **Integration Tests**
   - Test with real Redis (use testcontainers)
   - Test API endpoints end-to-end

3. **Benchmark Tests**
   - Benchmark critical paths
   - Target: <100ms p95 latency

## Performance Targets for CreatorHub

- **Gateway Service**: Handle 10K+ concurrent connections
- **Content Service**: <50ms response time with 95% cache hit rate
- **AI Service**: <2s response time for AI requests (with caching)

## Docker Best Practices

```dockerfile
# Multi-stage build
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/server .
EXPOSE 8080
CMD ["./server"]
```

## Common Mistakes to Avoid

1. ❌ Not handling context cancellation
2. ❌ Creating goroutines without cleanup
3. ❌ Not using connection pooling
4. ❌ Ignoring errors
5. ❌ Blocking in HTTP handlers
6. ❌ Not setting timeouts on HTTP clients
7. ❌ Hardcoding configuration

## Checklist Before Committing

- [ ] All errors are handled
- [ ] Tests pass with >80% coverage
- [ ] Docker builds successfully
- [ ] Health check endpoint exists
- [ ] Logging is structured
- [ ] Configuration uses env vars
- [ ] README is updated
- [ ] API is documented (OpenAPI/Swagger)
