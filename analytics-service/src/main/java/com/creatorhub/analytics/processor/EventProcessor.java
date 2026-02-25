package com.creatorhub.analytics.processor;

import com.creatorhub.analytics.model.AnalyticsEvent;
import com.creatorhub.analytics.model.AggregatedMetrics;
import com.creatorhub.analytics.model.EventType;
import com.creatorhub.analytics.repository.MetricsRepository;
import com.creatorhub.analytics.websocket.WebSocketServer;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import java.time.Instant;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.Executors;
import java.util.concurrent.ScheduledExecutorService;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicLong;

/**
 * Processes analytics events and aggregates metrics in real-time
 */
public class EventProcessor {

    private static final Logger logger = LoggerFactory.getLogger(EventProcessor.class);

    private final MetricsRepository repository;
    private final WebSocketServer webSocketServer;
    private final int windowSizeSeconds;
    private final int flushIntervalMs;

    // In-memory aggregation maps (key: userId:contentId:platform)
    private final Map<String, AggregatedMetrics> metricsWindow;
    private final AtomicLong eventsProcessed;
    private final ScheduledExecutorService scheduler;

    public EventProcessor(MetricsRepository repository, WebSocketServer webSocketServer,
                         int windowSizeSeconds, int flushIntervalMs) {
        this.repository = repository;
        this.webSocketServer = webSocketServer;
        this.windowSizeSeconds = windowSizeSeconds;
        this.flushIntervalMs = flushIntervalMs;
        this.metricsWindow = new ConcurrentHashMap<>();
        this.eventsProcessed = new AtomicLong(0);
        this.scheduler = Executors.newScheduledThreadPool(1);
    }

    /**
     * Start the processor and flush scheduler
     */
    public void start() {
        logger.info("Starting EventProcessor with {}s window and {}ms flush interval",
                windowSizeSeconds, flushIntervalMs);

        // Schedule periodic flush of aggregated metrics
        scheduler.scheduleAtFixedRate(
                this::flushMetrics,
                flushIntervalMs,
                flushIntervalMs,
                TimeUnit.MILLISECONDS
        );

        logger.info("EventProcessor started");
    }

    /**
     * Process a single analytics event
     */
    public void process(AnalyticsEvent event) {
        try {
            String key = buildKey(event.getUserId(), event.getContentId(), event.getPlatform());

            // Get or create aggregated metrics for this key
            AggregatedMetrics metrics = metricsWindow.computeIfAbsent(key, k -> {
                AggregatedMetrics m = new AggregatedMetrics(
                        event.getUserId(),
                        event.getContentId(),
                        event.getPlatform()
                );
                m.setWindowStart(Instant.now());
                return m;
            });

            // Update metrics based on event type
            updateMetrics(metrics, event);

            eventsProcessed.incrementAndGet();

            // Log every 1000 events
            if (eventsProcessed.get() % 1000 == 0) {
                logger.debug("Processed {} events, active windows: {}",
                        eventsProcessed.get(), metricsWindow.size());
            }

        } catch (Exception e) {
            logger.error("Failed to process event: {}", event, e);
        }
    }

    /**
     * Update aggregated metrics based on event type
     */
    private void updateMetrics(AggregatedMetrics metrics, AnalyticsEvent event) {
        switch (event.getEventType()) {
            case VIEW:
                metrics.setTotalViews(metrics.getTotalViews() + 1);
                if (event.getMetricValue() != null) {
                    metrics.setImpressions(metrics.getImpressions() + event.getMetricValue());
                }
                break;

            case LIKE:
                metrics.setTotalLikes(metrics.getTotalLikes() + 1);
                break;

            case SHARE:
                metrics.setTotalShares(metrics.getTotalShares() + 1);
                break;

            case COMMENT:
                metrics.setTotalComments(metrics.getTotalComments() + 1);
                break;

            case YOUTUBE_WATCH_TIME:
                if (event.getMetricValue() != null) {
                    metrics.setWatchTimeSeconds(
                            metrics.getWatchTimeSeconds() + event.getMetricValue()
                    );
                }
                break;

            case CLICK:
                // Calculate CTR if impressions exist
                if (metrics.getImpressions() > 0) {
                    long clicks = (long) (metrics.getClickThroughRate() * metrics.getImpressions() / 100);
                    clicks += 1;
                    metrics.setClickThroughRate((double) clicks / metrics.getImpressions() * 100);
                }
                break;

            default:
                logger.debug("Unhandled event type: {}", event.getEventType());
                break;
        }

        // Recalculate engagement rate
        metrics.calculateEngagementRate();
    }

    /**
     * Flush aggregated metrics to storage and WebSocket clients
     */
    private void flushMetrics() {
        if (metricsWindow.isEmpty()) {
            return;
        }

        try {
            Instant now = Instant.now();
            int flushedCount = 0;

            for (Map.Entry<String, AggregatedMetrics> entry : metricsWindow.entrySet()) {
                AggregatedMetrics metrics = entry.getValue();

                // Check if window should be flushed (exceeded window size)
                long windowDuration = now.getEpochSecond() - metrics.getWindowStart().getEpochSecond();
                if (windowDuration >= windowSizeSeconds) {
                    metrics.setWindowEnd(now);

                    // Persist to database (async)
                    repository.saveMetrics(metrics);

                    // Broadcast to WebSocket clients (async)
                    webSocketServer.broadcastMetrics(metrics);

                    // Remove from window
                    metricsWindow.remove(entry.getKey());
                    flushedCount++;
                }
            }

            if (flushedCount > 0) {
                logger.info("Flushed {} metric windows. Active windows: {}",
                        flushedCount, metricsWindow.size());
            }

        } catch (Exception e) {
            logger.error("Failed to flush metrics", e);
        }
    }

    /**
     * Build unique key for aggregation
     */
    private String buildKey(String userId, String contentId, String platform) {
        return String.format("%s:%s:%s", userId, contentId, platform);
    }

    /**
     * Stop the processor
     */
    public void stop() {
        logger.info("Stopping EventProcessor...");
        scheduler.shutdown();

        try {
            if (!scheduler.awaitTermination(10, TimeUnit.SECONDS)) {
                scheduler.shutdownNow();
            }
        } catch (InterruptedException e) {
            scheduler.shutdownNow();
            Thread.currentThread().interrupt();
        }

        // Final flush
        flushMetrics();

        logger.info("EventProcessor stopped. Total events processed: {}", eventsProcessed.get());
    }

    /**
     * Get total events processed
     */
    public long getEventsProcessed() {
        return eventsProcessed.get();
    }

    /**
     * Get active window count
     */
    public int getActiveWindowCount() {
        return metricsWindow.size();
    }
}
