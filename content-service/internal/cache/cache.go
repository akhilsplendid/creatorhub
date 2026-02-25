package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/bradfitz/gomemcache/memcache"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// ThreeTierCache implements L1 (Redis) -> L2 (Memcached) -> L3 (Cassandra) caching
type ThreeTierCache struct {
	redis     *redis.Client
	memcached *memcache.Client
	logger    *zap.Logger
}

// CacheConfig holds cache configuration
type CacheConfig struct {
	RedisAddr      string
	RedisPassword  string
	MemcachedAddrs []string
}

// NewThreeTierCache creates a new three-tier cache instance
func NewThreeTierCache(config CacheConfig, logger *zap.Logger) (*ThreeTierCache, error) {
	// Initialize Redis (L1 cache)
	redisClient := redis.NewClient(&redis.Options{
		Addr:         config.RedisAddr,
		Password:     config.RedisPassword,
		DB:           0,
		PoolSize:     20,
		MinIdleConns: 5,
	})

	// Test Redis connection
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := redisClient.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	// Initialize Memcached (L2 cache)
	memcachedClient := memcache.New(config.MemcachedAddrs...)
	memcachedClient.Timeout = 100 * time.Millisecond
	memcachedClient.MaxIdleConns = 10

	// Test Memcached connection
	if err := memcachedClient.Ping(); err != nil {
		logger.Warn("Failed to connect to Memcached, continuing without L2 cache", zap.Error(err))
	}

	return &ThreeTierCache{
		redis:     redisClient,
		memcached: memcachedClient,
		logger:    logger,
	}, nil
}

// Get retrieves a value from cache (L1 -> L2 -> fallback to fetchFn)
func (c *ThreeTierCache) Get(ctx context.Context, key string, dest interface{}, fetchFn func() (interface{}, error)) error {
	// Try L1 cache (Redis) - Hot data, <1min TTL
	val, err := c.redis.Get(ctx, key).Bytes()
	if err == nil {
		c.logger.Debug("L1 cache hit (Redis)", zap.String("key", key))
		return json.Unmarshal(val, dest)
	}

	// Try L2 cache (Memcached) - Warm data, ~1hour TTL
	item, err := c.memcached.Get(key)
	if err == nil {
		c.logger.Debug("L2 cache hit (Memcached)", zap.String("key", key))

		// Promote to L1 cache
		go func() {
			_ = c.redis.Set(context.Background(), key, item.Value, 1*time.Minute).Err()
		}()

		return json.Unmarshal(item.Value, dest)
	}

	// Cache miss - fetch from source (L3: Cassandra)
	c.logger.Debug("Cache miss, fetching from source", zap.String("key", key))

	data, err := fetchFn()
	if err != nil {
		return fmt.Errorf("failed to fetch from source: %w", err)
	}

	// Store in cache (async)
	go c.setMultiTier(context.Background(), key, data)

	// Marshal data to destination
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	return json.Unmarshal(jsonData, dest)
}

// Set stores a value in all cache tiers
func (c *ThreeTierCache) Set(ctx context.Context, key string, value interface{}) error {
	return c.setMultiTier(ctx, key, value)
}

// setMultiTier stores value in both L1 and L2 caches
func (c *ThreeTierCache) setMultiTier(ctx context.Context, key string, value interface{}) error {
	jsonData, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	// Set in L1 cache (Redis) - 1 minute TTL for hot data
	if err := c.redis.Set(ctx, key, jsonData, 1*time.Minute).Err(); err != nil {
		c.logger.Error("Failed to set L1 cache", zap.Error(err), zap.String("key", key))
	}

	// Set in L2 cache (Memcached) - 1 hour TTL for warm data
	item := &memcache.Item{
		Key:        key,
		Value:      jsonData,
		Expiration: int32(3600), // 1 hour
	}

	if err := c.memcached.Set(item); err != nil {
		c.logger.Warn("Failed to set L2 cache", zap.Error(err), zap.String("key", key))
	}

	return nil
}

// Delete removes a value from all cache tiers
func (c *ThreeTierCache) Delete(ctx context.Context, key string) error {
	// Delete from L1 (Redis)
	if err := c.redis.Del(ctx, key).Err(); err != nil {
		c.logger.Error("Failed to delete from L1 cache", zap.Error(err), zap.String("key", key))
	}

	// Delete from L2 (Memcached)
	if err := c.memcached.Delete(key); err != nil && err != memcache.ErrCacheMiss {
		c.logger.Warn("Failed to delete from L2 cache", zap.Error(err), zap.String("key", key))
	}

	return nil
}

// DeletePattern removes all keys matching a pattern from Redis
func (c *ThreeTierCache) DeletePattern(ctx context.Context, pattern string) error {
	iter := c.redis.Scan(ctx, 0, pattern, 100).Iterator()

	for iter.Next(ctx) {
		if err := c.redis.Del(ctx, iter.Val()).Err(); err != nil {
			c.logger.Error("Failed to delete key", zap.Error(err), zap.String("key", iter.Val()))
		}
	}

	if err := iter.Err(); err != nil {
		return fmt.Errorf("scan error: %w", err)
	}

	return nil
}

// InvalidateUser invalidates all cache entries for a user
func (c *ThreeTierCache) InvalidateUser(ctx context.Context, userID string) error {
	pattern := fmt.Sprintf("content:user:%s:*", userID)
	return c.DeletePattern(ctx, pattern)
}

// InvalidateContent invalidates cache for specific content
func (c *ThreeTierCache) InvalidateContent(ctx context.Context, userID, contentID string) error {
	keys := []string{
		fmt.Sprintf("content:user:%s:content:%s", userID, contentID),
		fmt.Sprintf("content:user:%s:list", userID),
	}

	for _, key := range keys {
		if err := c.Delete(ctx, key); err != nil {
			c.logger.Error("Failed to invalidate content cache", zap.Error(err), zap.String("key", key))
		}
	}

	return nil
}

// Close closes all cache connections
func (c *ThreeTierCache) Close() error {
	if err := c.redis.Close(); err != nil {
		return err
	}
	return nil
}

// CacheKey generates a cache key for content
func CacheKey(userID, contentID string) string {
	return fmt.Sprintf("content:user:%s:content:%s", userID, contentID)
}

// CacheKeyList generates a cache key for content list
func CacheKeyList(userID string, platform, status string) string {
	return fmt.Sprintf("content:user:%s:list:%s:%s", userID, platform, status)
}
