# CreatorHub Content Service

Content management microservice with three-tier caching (Redis → Memcached → Cassandra) for CreatorHub SaaS platform.

## Features

- **Three-Tier Caching**: L1 (Redis 1min) → L2 (Memcached 1hr) → L3 (Cassandra permanent)
- **Multi-Platform Support**: YouTube, Instagram, Twitter, TikTok, LinkedIn
- **Content Scheduling**: Schedule content for future publishing
- **CRUD Operations**: Create, read, update, delete content
- **Pagination**: Efficient pagination with Cassandra page state
- **Health Checks**: `/health` and `/ready` endpoints

## Tech Stack

- **Language**: Golang 1.21
- **Database**: Apache Cassandra 4.1
- **L1 Cache**: Redis 7 (hot data, <1min TTL)
- **L2 Cache**: Memcached (warm data, ~1hr TTL)
- **Router**: Gorilla Mux
- **Logging**: Zap

## Architecture

```
┌──────────┐
│  Client  │
└────┬─────┘
     │
     ▼
┌─────────────────┐
│  Content API    │  (Golang + Mux)
└────┬────────────┘
     │
     ▼
┌─────────────────┐
│  L1: Redis      │  <-- Hot data (1min TTL)
└────┬────────────┘
     │ (miss)
     ▼
┌─────────────────┐
│  L2: Memcached  │  <-- Warm data (1hr TTL)
└────┬────────────┘
     │ (miss)
     ▼
┌─────────────────┐
│  L3: Cassandra  │  <-- Permanent storage
└─────────────────┘
```

## Project Structure

```
content-service/
├── cmd/
│   └── server/
│       └── main.go              # Entry point
├── internal/
│   ├── cache/
│   │   └── cache.go             # Three-tier cache implementation
│   ├── handlers/
│   │   └── content.go           # HTTP handlers
│   ├── models/
│   │   └── content.go           # Data models
│   └── services/
│       └── content.go           # Business logic
├── schema/
│   └── cassandra_schema.cql     # Cassandra schema
├── Dockerfile
├── docker-compose.yml
├── Makefile
└── README.md
```

## Getting Started

### Prerequisites

- Go 1.21+
- Docker & Docker Compose (for local development)

### Quick Start with Docker

1. **Start all services**:
   ```bash
   docker-compose up -d
   ```

2. **Initialize Cassandra schema**:
   ```bash
   docker exec -it creatorhub-cassandra cqlsh -f /schema/cassandra_schema.cql
   ```

3. **Verify services are running**:
   ```bash
   curl http://localhost:8081/health
   curl http://localhost:8081/ready
   ```

### Local Development

1. **Install dependencies**:
   ```bash
   go mod download
   ```

2. **Start dependencies** (Cassandra, Redis, Memcached):
   ```bash
   docker-compose up -d cassandra redis memcached
   ```

3. **Run the service**:
   ```bash
   export CASSANDRA_HOST=localhost
   export REDIS_ADDR=localhost:6379
   export MEMCACHED_ADDR=localhost:11211
   go run ./cmd/server
   ```

## API Documentation

### Base URL
```
http://localhost:8081/api/v1
```

### Endpoints

#### Create Content
```http
POST /api/v1/content
Content-Type: application/json

{
  "platform": "youtube",
  "content_type": "video",
  "title": "My awesome video",
  "body": "Video description",
  "media_urls": ["https://example.com/video.mp4"],
  "tags": ["tutorial", "golang"],
  "scheduled_at": "2025-01-10T15:00:00Z"
}
```

#### Get Content
```http
GET /api/v1/content/{id}
```

#### List Content
```http
GET /api/v1/content?platform=youtube&status=scheduled&page_state=...
```

#### Update Content
```http
PUT /api/v1/content/{id}
Content-Type: application/json

{
  "title": "Updated title",
  "status": "published"
}
```

#### Delete Content
```http
DELETE /api/v1/content/{id}
```

## Three-Tier Caching Strategy

### L1: Redis (Hot Data)
- **TTL**: 1 minute
- **Purpose**: Recently accessed content
- **Hit Rate**: ~60-70%

### L2: Memcached (Warm Data)
- **TTL**: 1 hour
- **Purpose**: Frequently accessed content
- **Hit Rate**: ~20-25%

### L3: Cassandra (Cold Storage)
- **TTL**: Permanent
- **Purpose**: All content
- **Hit Rate**: ~10-15% (cache miss)

### Cache Invalidation

- **On Create**: Invalidate user content list
- **On Update**: Invalidate specific content + user list
- **On Delete**: Invalidate specific content + user list

## Cassandra Schema

### Tables

- **content**: Main content storage (partitioned by user_id)
- **content_by_platform**: Materialized view for platform queries
- **content_scheduled**: Materialized view for scheduling
- **content_analytics**: Performance metrics (90 days TTL)
- **user_content_summary**: User statistics per platform
- **content_drafts**: Auto-saved drafts (30 days TTL)
- **media**: Uploaded media metadata
- **batch_operations**: Bulk operation tracking

## Performance Targets

- **Cache Hit Rate**: >95% (combined L1+L2+L3)
- **Response Time**: <50ms p95 (with cache hit)
- **Throughput**: 5K+ requests/second
- **Availability**: 99.9%

## Makefile Commands

```bash
make build          # Build the application
make run            # Run locally
make test           # Run tests
make docker-build   # Build Docker image
make docker-up      # Start with docker-compose
make docker-down    # Stop docker-compose
make schema-init    # Initialize Cassandra schema
make clean          # Clean build artifacts
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | HTTP server port | `8081` |
| `CASSANDRA_HOST` | Cassandra host | `localhost` |
| `CASSANDRA_KEYSPACE` | Cassandra keyspace | `creatorhub` |
| `REDIS_ADDR` | Redis address | `localhost:6379` |
| `REDIS_PASSWORD` | Redis password | `` |
| `MEMCACHED_ADDR` | Memcached address | `localhost:11211` |

## Monitoring

- **Health**: `GET /health` - Basic health check
- **Readiness**: `GET /ready` - Check Cassandra connectivity
- **Metrics**: Structured logging with Zap

## Troubleshooting

### Cassandra not ready
```bash
# Check Cassandra logs
docker logs creatorhub-cassandra

# Wait for Cassandra to start (takes ~60s)
docker-compose up -d cassandra
sleep 60
```

### Cache miss ratio high
- Check Redis/Memcached connectivity
- Verify TTL configuration
- Monitor cache eviction rates

## License

MIT
