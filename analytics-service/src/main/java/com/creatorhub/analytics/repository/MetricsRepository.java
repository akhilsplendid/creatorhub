package com.creatorhub.analytics.repository;

import com.creatorhub.analytics.config.ServiceConfig;
import com.creatorhub.analytics.model.AggregatedMetrics;
import com.datastax.oss.driver.api.core.CqlSession;
import com.datastax.oss.driver.api.core.cql.BoundStatement;
import com.datastax.oss.driver.api.core.cql.PreparedStatement;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.datatype.jsr310.JavaTimeModule;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import redis.clients.jedis.Jedis;
import redis.clients.jedis.JedisPool;
import redis.clients.jedis.JedisPoolConfig;

import java.net.InetSocketAddress;
import java.time.Instant;
import java.util.UUID;
import java.util.concurrent.CompletableFuture;

/**
 * Repository for storing aggregated metrics
 * Uses Cassandra for permanent storage and Redis for caching
 */
public class MetricsRepository {

    private static final Logger logger = LoggerFactory.getLogger(MetricsRepository.class);

    private final CqlSession cassandraSession;
    private final JedisPool redisPool;
    private final ObjectMapper objectMapper;
    private final int redisTtlSeconds;

    private PreparedStatement insertMetricsStmt;

    public MetricsRepository(ServiceConfig config) {
        this.cassandraSession = createCassandraSession(config);
        this.redisPool = createRedisPool(config);
        this.objectMapper = new ObjectMapper();
        this.objectMapper.registerModule(new JavaTimeModule());
        this.redisTtlSeconds = config.getRedisTtlSeconds();

        prepareStatements();
    }

    /**
     * Create Cassandra session
     */
    private CqlSession createCassandraSession(ServiceConfig config) {
        logger.info("Connecting to Cassandra at {}:{}", config.getCassandraHost(), config.getCassandraPort());

        return CqlSession.builder()
                .addContactPoint(new InetSocketAddress(config.getCassandraHost(), config.getCassandraPort()))
                .withLocalDatacenter(config.getCassandraDatacenter())
                .withKeyspace(config.getCassandraKeyspace())
                .build();
    }

    /**
     * Create Redis connection pool
     */
    private JedisPool createRedisPool(ServiceConfig config) {
        logger.info("Connecting to Redis at {}:{}", config.getRedisHost(), config.getRedisPort());

        JedisPoolConfig poolConfig = new JedisPoolConfig();
        poolConfig.setMaxTotal(20);
        poolConfig.setMaxIdle(10);
        poolConfig.setMinIdle(5);

        if (config.getRedisPassword() != null && !config.getRedisPassword().isEmpty()) {
            return new JedisPool(poolConfig, config.getRedisHost(), config.getRedisPort(),
                    2000, config.getRedisPassword());
        } else {
            return new JedisPool(poolConfig, config.getRedisHost(), config.getRedisPort());
        }
    }

    /**
     * Prepare Cassandra statements
     */
    private void prepareStatements() {
        String insertMetrics = """
                INSERT INTO aggregated_metrics (
                    metric_id, user_id, content_id, platform,
                    window_start, window_end,
                    total_views, total_likes, total_shares, total_comments,
                    engagement_rate, reach, impressions,
                    watch_time_seconds, completion_rate, ctr,
                    created_at
                ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
                """;

        insertMetricsStmt = cassandraSession.prepare(insertMetrics);
        logger.info("Cassandra prepared statements ready");
    }

    /**
     * Save aggregated metrics to Cassandra and Redis (async)
     */
    public CompletableFuture<Void> saveMetrics(AggregatedMetrics metrics) {
        return CompletableFuture.runAsync(() -> {
            try {
                // Save to Cassandra
                saveToCassandra(metrics);

                // Cache in Redis
                cacheInRedis(metrics);

            } catch (Exception e) {
                logger.error("Failed to save metrics: {}", metrics, e);
            }
        });
    }

    /**
     * Save metrics to Cassandra
     */
    private void saveToCassandra(AggregatedMetrics metrics) {
        try {
            UUID metricId = UUID.randomUUID();
            UUID userId = UUID.fromString(metrics.getUserId());
            UUID contentId = UUID.fromString(metrics.getContentId());

            BoundStatement bound = insertMetricsStmt.bind(
                    metricId,
                    userId,
                    contentId,
                    metrics.getPlatform(),
                    metrics.getWindowStart(),
                    metrics.getWindowEnd(),
                    metrics.getTotalViews(),
                    metrics.getTotalLikes(),
                    metrics.getTotalShares(),
                    metrics.getTotalComments(),
                    metrics.getEngagementRate(),
                    metrics.getReach(),
                    metrics.getImpressions(),
                    metrics.getWatchTimeSeconds(),
                    metrics.getCompletionRate(),
                    metrics.getClickThroughRate(),
                    Instant.now()
            );

            cassandraSession.execute(bound);
            logger.debug("Saved metrics to Cassandra: {}", metrics);

        } catch (Exception e) {
            logger.error("Failed to save to Cassandra: {}", metrics, e);
            throw e;
        }
    }

    /**
     * Cache metrics in Redis
     */
    private void cacheInRedis(AggregatedMetrics metrics) {
        try (Jedis jedis = redisPool.getResource()) {
            String key = String.format("metrics:%s:%s:%s",
                    metrics.getUserId(), metrics.getContentId(), metrics.getPlatform());

            String json = objectMapper.writeValueAsString(metrics);
            jedis.setex(key, redisTtlSeconds, json);

            logger.debug("Cached metrics in Redis: {}", key);

        } catch (Exception e) {
            logger.error("Failed to cache in Redis: {}", metrics, e);
            // Don't throw - caching is non-critical
        }
    }

    /**
     * Get metrics from Redis cache
     */
    public AggregatedMetrics getFromCache(String userId, String contentId, String platform) {
        try (Jedis jedis = redisPool.getResource()) {
            String key = String.format("metrics:%s:%s:%s", userId, contentId, platform);
            String json = jedis.get(key);

            if (json != null) {
                return objectMapper.readValue(json, AggregatedMetrics.class);
            }

        } catch (Exception e) {
            logger.error("Failed to get from Redis cache", e);
        }

        return null;
    }

    /**
     * Close connections
     */
    public void close() {
        logger.info("Closing MetricsRepository connections...");

        if (cassandraSession != null) {
            cassandraSession.close();
        }

        if (redisPool != null) {
            redisPool.close();
        }

        logger.info("MetricsRepository connections closed");
    }
}
