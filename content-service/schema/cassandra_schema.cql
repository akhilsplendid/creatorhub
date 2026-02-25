-- CreatorHub Content Service - Cassandra Schema
-- Multi-tenant content management with time-series optimization

-- Keyspace configuration
CREATE KEYSPACE IF NOT EXISTS creatorhub
WITH replication = {
    'class': 'NetworkTopologyStrategy',
    'datacenter1': 3  -- 3 replicas for production
}
AND durable_writes = true;

USE creatorhub;

-- Content table (partition by user_id for multi-tenancy)
CREATE TABLE IF NOT EXISTS content (
    user_id UUID,
    content_id TIMEUUID,
    platform TEXT,  -- 'youtube', 'instagram', 'twitter', 'tiktok'
    content_type TEXT,  -- 'post', 'video', 'image', 'story'
    title TEXT,
    body TEXT,
    media_urls LIST<TEXT>,
    tags SET<TEXT>,
    status TEXT,  -- 'draft', 'scheduled', 'published', 'failed'
    scheduled_at TIMESTAMP,
    published_at TIMESTAMP,
    created_at TIMESTAMP,
    updated_at TIMESTAMP,
    metadata MAP<TEXT, TEXT>,
    PRIMARY KEY ((user_id), content_id)
) WITH CLUSTERING ORDER BY (content_id DESC)
AND comment = 'Main content storage table'
AND compaction = {
    'class': 'TimeWindowCompactionStrategy',
    'compaction_window_unit': 'DAYS',
    'compaction_window_size': 1
};

-- Index for querying by platform
CREATE INDEX IF NOT EXISTS content_platform_idx ON content (platform);

-- Index for querying by status
CREATE INDEX IF NOT EXISTS content_status_idx ON content (status);

-- Content by platform (materialized view for efficient platform queries)
CREATE MATERIALIZED VIEW IF NOT EXISTS content_by_platform AS
    SELECT user_id, platform, content_id, title, status, scheduled_at, created_at
    FROM content
    WHERE user_id IS NOT NULL
    AND platform IS NOT NULL
    AND content_id IS NOT NULL
    PRIMARY KEY ((user_id, platform), content_id)
WITH CLUSTERING ORDER BY (content_id DESC);

-- Scheduled content (materialized view for scheduling system)
CREATE MATERIALIZED VIEW IF NOT EXISTS content_scheduled AS
    SELECT user_id, scheduled_at, content_id, platform, title, status
    FROM content
    WHERE user_id IS NOT NULL
    AND scheduled_at IS NOT NULL
    AND content_id IS NOT NULL
    PRIMARY KEY ((user_id), scheduled_at, content_id)
WITH CLUSTERING ORDER BY (scheduled_at ASC, content_id DESC);

-- Content analytics (for tracking performance metrics)
CREATE TABLE IF NOT EXISTS content_analytics (
    content_id TIMEUUID,
    metric_type TEXT,  -- 'views', 'likes', 'shares', 'comments'
    timestamp TIMESTAMP,
    value COUNTER,
    PRIMARY KEY ((content_id, metric_type), timestamp)
) WITH CLUSTERING ORDER BY (timestamp DESC)
AND comment = 'Content performance metrics'
AND default_time_to_live = 7776000;  -- 90 days TTL

-- User content summary (for dashboard)
CREATE TABLE IF NOT EXISTS user_content_summary (
    user_id UUID,
    platform TEXT,
    total_posts COUNTER,
    total_scheduled COUNTER,
    total_published COUNTER,
    last_post_at TIMESTAMP,
    PRIMARY KEY ((user_id), platform)
) WITH comment = 'User content statistics per platform';

-- Content drafts (for auto-save functionality)
CREATE TABLE IF NOT EXISTS content_drafts (
    user_id UUID,
    draft_id TIMEUUID,
    title TEXT,
    body TEXT,
    media_urls LIST<TEXT>,
    tags SET<TEXT>,
    created_at TIMESTAMP,
    updated_at TIMESTAMP,
    PRIMARY KEY ((user_id), draft_id)
) WITH CLUSTERING ORDER BY (draft_id DESC)
AND default_time_to_live = 2592000;  -- 30 days TTL for drafts

-- Media metadata (for uploaded images/videos)
CREATE TABLE IF NOT EXISTS media (
    media_id UUID,
    user_id UUID,
    filename TEXT,
    file_size BIGINT,
    mime_type TEXT,
    storage_path TEXT,
    thumbnail_path TEXT,
    width INT,
    height INT,
    duration INT,  -- for videos (seconds)
    uploaded_at TIMESTAMP,
    metadata MAP<TEXT, TEXT>,
    PRIMARY KEY ((user_id), media_id)
) WITH CLUSTERING ORDER BY (media_id DESC)
AND comment = 'Media files metadata';

-- Batch operations table (for bulk scheduling)
CREATE TABLE IF NOT EXISTS batch_operations (
    batch_id UUID,
    user_id UUID,
    operation_type TEXT,  -- 'bulk_schedule', 'bulk_delete', 'bulk_update'
    status TEXT,  -- 'pending', 'in_progress', 'completed', 'failed'
    total_items INT,
    processed_items INT,
    failed_items INT,
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    error_log TEXT,
    PRIMARY KEY ((user_id), batch_id)
) WITH CLUSTERING ORDER BY (batch_id DESC);
