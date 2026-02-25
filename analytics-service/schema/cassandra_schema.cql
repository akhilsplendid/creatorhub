-- Analytics Service Schema for CreatorHub
-- Stores aggregated metrics for content performance tracking

-- Create keyspace (if not exists)
CREATE KEYSPACE IF NOT EXISTS creatorhub
WITH replication = {
    'class': 'SimpleStrategy',
    'replication_factor': 1
};

USE creatorhub;

-- ============================================================================
-- Aggregated Metrics Table
-- Stores windowed aggregations of analytics events
-- ============================================================================
CREATE TABLE IF NOT EXISTS aggregated_metrics (
    metric_id UUID PRIMARY KEY,
    user_id UUID,
    content_id UUID,
    platform TEXT,  -- 'youtube', 'instagram', 'twitter', 'tiktok', 'linkedin'

    -- Time Window
    window_start TIMESTAMP,
    window_end TIMESTAMP,

    -- Engagement Metrics
    total_views BIGINT,
    total_likes BIGINT,
    total_shares BIGINT,
    total_comments BIGINT,

    -- Performance Metrics
    engagement_rate DOUBLE,
    reach BIGINT,
    impressions BIGINT,

    -- Platform-Specific Metrics
    watch_time_seconds BIGINT,
    completion_rate DOUBLE,
    ctr DOUBLE,  -- Click-through rate

    -- Metadata
    created_at TIMESTAMP
);

-- Secondary index for querying by user and time
CREATE INDEX IF NOT EXISTS idx_aggregated_metrics_user
ON aggregated_metrics (user_id);

CREATE INDEX IF NOT EXISTS idx_aggregated_metrics_content
ON aggregated_metrics (content_id);

-- ============================================================================
-- Analytics Events Table (for historical tracking)
-- Stores raw events for audit and re-processing
-- ============================================================================
CREATE TABLE IF NOT EXISTS analytics_events (
    event_id UUID,
    user_id UUID,
    content_id UUID,
    event_type TEXT,  -- 'VIEW', 'LIKE', 'SHARE', 'COMMENT', etc.
    platform TEXT,
    metric_name TEXT,
    metric_value BIGINT,
    timestamp TIMESTAMP,
    metadata MAP<TEXT, TEXT>,

    PRIMARY KEY ((user_id, content_id), timestamp, event_id)
) WITH CLUSTERING ORDER BY (timestamp DESC, event_id DESC)
  AND default_time_to_live = 7776000;  -- 90 days TTL

-- ============================================================================
-- User Analytics Summary
-- Materialized view for quick user-level aggregations
-- ============================================================================
CREATE MATERIALIZED VIEW IF NOT EXISTS user_analytics_summary AS
SELECT user_id, platform,
       SUM(total_views) as total_views,
       SUM(total_likes) as total_likes,
       SUM(total_shares) as total_shares,
       SUM(total_comments) as total_comments,
       AVG(engagement_rate) as avg_engagement_rate
FROM aggregated_metrics
WHERE user_id IS NOT NULL
  AND platform IS NOT NULL
  AND metric_id IS NOT NULL
PRIMARY KEY (user_id, platform);

-- ============================================================================
-- Platform Performance Table
-- Tracks performance by platform for content
-- ============================================================================
CREATE TABLE IF NOT EXISTS platform_performance (
    content_id UUID,
    platform TEXT,
    date DATE,

    -- Daily Aggregates
    views BIGINT,
    likes BIGINT,
    shares BIGINT,
    comments BIGINT,
    engagement_rate DOUBLE,

    -- Revenue (for future use)
    revenue_cents BIGINT,

    updated_at TIMESTAMP,

    PRIMARY KEY ((content_id, platform), date)
) WITH CLUSTERING ORDER BY (date DESC);

-- ============================================================================
-- Real-Time Counters
-- High-performance counters for live metrics
-- ============================================================================
CREATE TABLE IF NOT EXISTS real_time_counters (
    counter_key TEXT PRIMARY KEY,  -- Format: "user:{userId}:content:{contentId}:{metric}"
    counter_value COUNTER
);

-- ============================================================================
-- Top Content Table (Leaderboard)
-- Tracks top performing content by engagement
-- ============================================================================
CREATE TABLE IF NOT EXISTS top_content (
    period TEXT,  -- 'daily', 'weekly', 'monthly'
    platform TEXT,
    content_id UUID,
    user_id UUID,
    engagement_score DOUBLE,
    total_views BIGINT,
    rank INT,
    updated_at TIMESTAMP,

    PRIMARY KEY ((period, platform), engagement_score, content_id)
) WITH CLUSTERING ORDER BY (engagement_score DESC, content_id ASC)
  AND default_time_to_live = 2592000;  -- 30 days TTL

-- ============================================================================
-- Analytics Alerts
-- Stores threshold-based alerts (viral content, anomalies)
-- ============================================================================
CREATE TABLE IF NOT EXISTS analytics_alerts (
    alert_id TIMEUUID,
    user_id UUID,
    content_id UUID,
    alert_type TEXT,  -- 'VIRAL', 'SPIKE', 'DROP', 'ANOMALY'
    severity TEXT,    -- 'INFO', 'WARNING', 'CRITICAL'
    message TEXT,
    metric_name TEXT,
    threshold_value DOUBLE,
    actual_value DOUBLE,
    triggered_at TIMESTAMP,
    acknowledged BOOLEAN,

    PRIMARY KEY ((user_id), triggered_at, alert_id)
) WITH CLUSTERING ORDER BY (triggered_at DESC, alert_id DESC);

-- ============================================================================
-- Indexes for efficient querying
-- ============================================================================
CREATE INDEX IF NOT EXISTS idx_alerts_unacknowledged
ON analytics_alerts (acknowledged);

CREATE INDEX IF NOT EXISTS idx_platform_performance_date
ON platform_performance (date);

-- ============================================================================
-- Sample Data for Testing
-- ============================================================================

-- Insert sample aggregated metrics
INSERT INTO aggregated_metrics (
    metric_id, user_id, content_id, platform,
    window_start, window_end,
    total_views, total_likes, total_shares, total_comments,
    engagement_rate, reach, impressions,
    watch_time_seconds, completion_rate, ctr,
    created_at
) VALUES (
    uuid(),
    00000000-0000-0000-0000-000000000001,
    11111111-1111-1111-1111-111111111111,
    'youtube',
    toTimestamp(now()),
    toTimestamp(now()),
    1000, 50, 20, 15,
    8.5, 5000, 8000,
    15000, 75.5, 5.2,
    toTimestamp(now())
);

-- Success message
-- Schema initialization complete!
