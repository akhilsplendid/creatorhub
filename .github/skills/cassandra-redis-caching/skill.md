---
name: "Three-Tier Caching Architecture"
description: "Use this skill when implementing the three-tier caching system (Redis → Memcached → Cassandra) for CreatorHub Content Service. Provides cache-aside patterns, invalidation strategies, and performance optimization."
---

# Three-Tier Caching Architecture Skill

## When to Use
- Implementing Content Service caching
- Optimizing database queries
- Debugging cache-related issues
- Performance tuning for high-throughput systems

## Architecture Overview

```
Request → Redis (L1) → Memcached (L2) → Cassandra (L3)
           ↓ 1min TTL    ↓ 1hour TTL      ↓ Permanent
         Hot Data      Warm Data        Cold Storage
```

## Mandatory Implementation Pattern

### Cache-Aside Strategy

```go
func GetContent(userID, contentID string) (*Content, error) {
    ctx := context.Background()
    cacheKey := fmt.Sprintf("content:%s:%s", userID, contentID)

    // L1: Redis (hot data - 1 minute TTL)
    if data, err := redisClient.Get(ctx, cacheKey).Result(); err == nil {
        return unmarshalContent(data), nil
    }

    // L2: Memcached (warm data - 1 hour TTL)
    if data, err := memcachedClient.Get(cacheKey); err == nil {
        // Warm up Redis
        redisClient.Set(ctx, cacheKey, data, 1*time.Minute)
        return unmarshalContent(data), nil
    }

    // L3: Cassandra (permanent storage)
    content, err := cassandraRepo.GetContent(userID, contentID)
    if err != nil {
        return nil, err
    }

    // Populate caches (async to not block response)
    go func() {
        data := marshalContent(content)
        redisClient.Set(context.Background(), cacheKey, data, 1*time.Minute)
        memcachedClient.Set(cacheKey, data, 3600) // 1 hour
    }()

    return content, nil
}
```

## Cache Invalidation Strategy

### Write-Through Pattern

```go
func UpdateContent(content *Content) error {
    ctx := context.Background()
    cacheKey := fmt.Sprintf("content:%s:%s", content.UserID, content.ID)

    // 1. Write to Cassandra first
    if err := cassandraRepo.Update(content); err != nil {
        return err
    }

    // 2. Invalidate caches (both layers)
    go func() {
        redisClient.Del(context.Background(), cacheKey)
        memcachedClient.Delete(cacheKey)
    }()

    return nil
}
```

### Cache Stampede Prevention

```go
type ContentCache struct {
    redis      *redis.Client
    memcached  *memcache.Client
    cassandra  *CassandraRepo
    locks      sync.Map
}

func (c *ContentCache) GetWithStampedePrevention(key string) (*Content, error) {
    // Check caches first (L1 → L2)
    if data := c.checkCaches(key); data != nil {
        return data, nil
    }

    // Acquire lock to prevent multiple goroutines fetching same data
    lock, _ := c.locks.LoadOrStore(key, &sync.Mutex{})
    mutex := lock.(*sync.Mutex)

    mutex.Lock()
    defer mutex.Unlock()

    // Double-check cache after acquiring lock
    if data := c.checkCaches(key); data != nil {
        return data, nil
    }

    // Fetch from Cassandra and populate caches
    return c.fetchAndCache(key)
}
```

## Cassandra Schema Design

### Content Table (Optimized for CreatorHub)

```cql
CREATE TABLE IF NOT EXISTS content (
    user_id UUID,
    content_id UUID,
    platform TEXT,                    -- youtube, instagram, twitter
    title TEXT,
    body TEXT,
    scheduled_at TIMESTAMP,
    published_at TIMESTAMP,
    tags SET<TEXT>,
    metadata MAP<TEXT, TEXT>,
    created_at TIMESTAMP,
    updated_at TIMESTAMP,
    PRIMARY KEY (user_id, content_id)
) WITH CLUSTERING ORDER BY (content_id DESC)
AND compaction = {'class': 'LeveledCompactionStrategy'}
AND gc_grace_seconds = 86400;

-- Index for platform queries
CREATE INDEX IF NOT EXISTS content_platform_idx
ON content (platform);

-- Index for scheduled content
CREATE INDEX IF NOT EXISTS content_scheduled_idx
ON content (scheduled_at);
```

### Multi-Region Replication

```cql
-- Create keyspace with multi-DC replication
CREATE KEYSPACE IF NOT EXISTS creatorhub
WITH replication = {
    'class': 'NetworkTopologyStrategy',
    'datacenter1': 3,
    'datacenter2': 3
};
```

## Performance Targets

| Metric | Target | How to Achieve |
|--------|--------|----------------|
| Cache Hit Rate (L1) | >90% | Proper TTL tuning, hot data identification |
| Cache Hit Rate (L2) | >95% combined | Longer TTL for warm data |
| Response Time | <50ms p95 | Connection pooling, batch operations |
| Cassandra Writes | <10ms p95 | Proper partition key design |

## Redis Configuration

```go
redisClient := redis.NewClient(&redis.Options{
    Addr:         "localhost:6379",
    Password:     "",
    DB:           0,
    PoolSize:     100,              // High pool size for concurrency
    MinIdleConns: 20,                // Keep connections warm
    MaxRetries:   3,
    DialTimeout:  5 * time.Second,
    ReadTimeout:  3 * time.Second,
    WriteTimeout: 3 * time.Second,
    PoolTimeout:  4 * time.Second,
})
```

## Memcached Configuration

```go
memcachedClient := memcache.New("localhost:11211")
memcachedClient.MaxIdleConns = 50
memcachedClient.Timeout = 100 * time.Millisecond
```

## Cassandra Connection

```go
cluster := gocql.NewCluster("localhost")
cluster.Keyspace = "creatorhub"
cluster.Consistency = gocql.LocalQuorum  // Balance consistency/performance
cluster.NumConns = 2                      // Connections per host
cluster.PoolConfig.HostSelectionPolicy = gocql.TokenAwareHostPolicy(
    gocql.RoundRobinHostPolicy(),
)
session, err := cluster.CreateSession()
```

## Monitoring & Metrics

### Key Metrics to Track

```go
// Cache metrics
type CacheMetrics struct {
    L1Hits       int64
    L1Misses     int64
    L2Hits       int64
    L2Misses     int64
    CassandraHits int64
}

func (m *CacheMetrics) L1HitRate() float64 {
    total := m.L1Hits + m.L1Misses
    if total == 0 {
        return 0
    }
    return float64(m.L1Hits) / float64(total) * 100
}

func (m *CacheMetrics) CombinedHitRate() float64 {
    cacheHits := m.L1Hits + m.L2Hits
    total := cacheHits + m.CassandraHits
    if total == 0 {
        return 0
    }
    return float64(cacheHits) / float64(total) * 100
}
```

## Common Pitfalls to Avoid

1. ❌ **Cache Inconsistency**
   - Always invalidate cache AFTER successful database write
   - Use TTLs as safety net

2. ❌ **Cache Stampede**
   - Implement locking for expensive operations
   - Use probabilistic early expiration

3. ❌ **Large Cache Values**
   - Limit individual cache entries to <1MB
   - Use compression for large objects

4. ❌ **Ignoring Cache Failures**
   - Cache failures should NOT break functionality
   - Always fall back to database

5. ❌ **Wrong TTL Values**
   - L1 (Redis): 1-5 minutes for hot data
   - L2 (Memcached): 1 hour for warm data
   - Adjust based on access patterns

## Testing Requirements

```go
func TestThreeTierCache(t *testing.T) {
    // Test cache hit rates
    // Test cache invalidation
    // Test fallback to database
    // Test concurrent access
    // Benchmark performance
}
```

## Deployment Checklist

- [ ] Redis is configured with persistence (RDB + AOF)
- [ ] Memcached has sufficient memory allocation
- [ ] Cassandra replication factor ≥ 3
- [ ] Monitoring dashboards show cache metrics
- [ ] Alerts configured for low hit rates
- [ ] Cache warming strategy implemented
- [ ] Backup strategy for Cassandra

## Performance Optimization Tips

1. **Batch Operations**: Fetch multiple items in one request
2. **Pipeline Commands**: Use Redis pipelining
3. **Compression**: Compress large cache values
4. **Connection Pooling**: Reuse database connections
5. **Async Writes**: Don't block on cache population
