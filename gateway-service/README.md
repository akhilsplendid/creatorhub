# CreatorHub Gateway Service

API Gateway service for CreatorHub platform built with Go, providing authentication, rate limiting, and routing to microservices.

## Features

- **JWT Authentication**: Secure token-based authentication with Redis session management
- **Rate Limiting**: Redis-based rate limiting (100 requests/minute per user)
- **Session Management**: Redis-backed session storage with configurable TTL
- **Health Checks**: `/health` and `/ready` endpoints for monitoring
- **Structured Logging**: Using Zap for high-performance structured logging
- **CORS Support**: Configurable CORS middleware
- **Graceful Shutdown**: Proper cleanup of connections and resources
- **Request Tracing**: Unique request ID for each request

## Tech Stack

- **Language**: Go 1.21
- **Router**: Gorilla Mux
- **Cache**: Redis
- **Authentication**: JWT (golang-jwt/jwt/v5)
- **Password Hashing**: bcrypt
- **Logging**: Zap
- **Containerization**: Docker

## Project Structure

```
gateway-service/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── handlers/                # HTTP request handlers
│   │   ├── auth.go             # Authentication endpoints
│   │   ├── health.go           # Health check endpoints
│   │   └── user.go             # User endpoints
│   ├── middleware/              # HTTP middleware
│   │   ├── auth.go             # JWT authentication
│   │   ├── cors.go             # CORS handling
│   │   ├── logging.go          # Request logging
│   │   ├── ratelimit.go        # Rate limiting
│   │   └── requestid.go        # Request ID generation
│   └── services/                # Business logic
│       └── auth.go             # Authentication service
├── Dockerfile                   # Multi-stage Docker build
├── docker-compose.yml          # Local development setup
├── Makefile                    # Build and development commands
├── go.mod                      # Go module definition
└── README.md

```

## Getting Started

### Prerequisites

- Go 1.21+
- Redis 7+
- Docker (optional)

### Installation

1. **Clone the repository**:
   ```bash
   cd creatorhub/gateway-service
   ```

2. **Install dependencies**:
   ```bash
   make install
   # or
   go mod download
   ```

3. **Set up environment variables**:
   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

4. **Start Redis** (if not using Docker):
   ```bash
   redis-server
   ```

5. **Run the service**:
   ```bash
   make run
   # or
   go run ./cmd/server
   ```

### Using Docker

1. **Build and start all services**:
   ```bash
   make docker-up
   # or
   docker-compose up -d
   ```

2. **View logs**:
   ```bash
   make docker-logs
   # or
   docker-compose logs -f
   ```

3. **Stop services**:
   ```bash
   make docker-down
   # or
   docker-compose down
   ```

## API Documentation

### Base URL
```
http://localhost:8080
```

### Authentication

All protected endpoints require a JWT token in the `Authorization` header:
```
Authorization: Bearer <token>
```

### Endpoints

#### Health Checks

**GET /health**
- Description: Basic health check
- Response: `200 OK`
```json
{
  "status": "healthy"
}
```

**GET /ready**
- Description: Readiness check (includes Redis connectivity)
- Response: `200 OK` or `503 Service Unavailable`
```json
{
  "status": "ready"
}
```

#### Authentication

**POST /api/v1/auth/register**
- Description: Register a new user
- Body:
```json
{
  "email": "user@example.com",
  "password": "secure-password",
  "name": "John Doe"
}
```
- Response: `201 Created`
```json
{
  "success": true,
  "user_id": "uuid",
  "token": "jwt-token"
}
```

**POST /api/v1/auth/login**
- Description: Login with credentials
- Body:
```json
{
  "email": "user@example.com",
  "password": "secure-password"
}
```
- Response: `200 OK`
```json
{
  "success": true,
  "token": "jwt-token"
}
```

**POST /api/v1/auth/refresh**
- Description: Refresh JWT token
- Body:
```json
{
  "token": "old-jwt-token"
}
```
- Response: `200 OK`
```json
{
  "success": true,
  "token": "new-jwt-token"
}
```

**POST /api/v1/auth/logout** (Protected)
- Description: Logout and revoke token
- Headers: `Authorization: Bearer <token>`
- Response: `200 OK`
```json
{
  "success": true,
  "message": "Logged out successfully"
}
```

#### User Management

**GET /api/v1/users/me** (Protected)
- Description: Get current user information
- Headers: `Authorization: Bearer <token>`
- Response: `200 OK`
```json
{
  "success": true,
  "user": {
    "id": "uuid",
    "email": "user@example.com"
  }
}
```

## Configuration

Environment variables (see `.env.example`):

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | HTTP server port | `8080` |
| `REDIS_ADDR` | Redis server address | `localhost:6379` |
| `REDIS_PASSWORD` | Redis password | `` |
| `JWT_SECRET` | Secret key for JWT signing | Required |
| `CORS_ALLOWED_ORIGINS` | Comma-separated list of allowed origins | `*` |
| `ENVIRONMENT` | Environment (development/production) | `development` |

## Development

### Available Make Commands

```bash
make help              # Show all available commands
make install           # Install dependencies
make build             # Build the application
make run               # Run the application
make test              # Run tests with coverage
make test-coverage     # Generate HTML coverage report
make lint              # Run linter
make clean             # Clean build artifacts
make docker-build      # Build Docker image
make docker-up         # Start with docker-compose
make docker-down       # Stop docker-compose services
make docker-logs       # View docker-compose logs
make benchmark         # Run benchmarks
```

### Running Tests

```bash
# Run all tests
make test

# Run tests with coverage report
make test-coverage

# Run specific test
go test -v ./internal/services -run TestGenerateToken
```

### Code Structure Guidelines

1. **Handlers**: HTTP request/response handling only
2. **Middleware**: Request preprocessing and filtering
3. **Services**: Business logic and external integrations
4. **Models**: Data structures (when needed)

## Performance Targets

- **Response Time**: <50ms p95 for authentication endpoints
- **Throughput**: 10K+ concurrent connections
- **Rate Limit**: 100 requests/minute per user (configurable)
- **Token TTL**: 24 hours (configurable)

## Security

- Passwords hashed with bcrypt (cost factor: 10)
- JWT tokens stored in Redis for revocation
- Rate limiting to prevent abuse
- CORS protection
- Non-root Docker user
- Environment-based configuration (no hardcoded secrets)

## Monitoring

The service exposes:
- Health check endpoint: `/health`
- Readiness endpoint: `/ready`
- Structured logs with request IDs
- Response time logging
- Slow request warnings (>1s)

## Troubleshooting

### Redis Connection Failed
```
Error: Failed to connect to Redis
Solution: Ensure Redis is running on localhost:6379 or update REDIS_ADDR
```

### Port Already in Use
```
Error: bind: address already in use
Solution: Change PORT in .env or stop the process using port 8080
```

### JWT Token Invalid
```
Error: invalid or expired token
Solution: Token may be expired (24h TTL) or revoked. Login again to get new token
```

## Contributing

1. Follow Golang best practices
2. Add tests for new features
3. Update documentation
4. Run `make lint` before committing
5. Ensure `make test` passes

## License

MIT

## Contact

For questions or issues, please contact the CreatorHub team.
