package com.creatorhub.analytics.model;

import com.fasterxml.jackson.annotation.JsonProperty;
import java.time.Instant;
import java.util.Map;
import java.util.UUID;

/**
 * Analytics event model for tracking content performance and user interactions
 */
public class AnalyticsEvent {

    @JsonProperty("event_id")
    private String eventId;

    @JsonProperty("user_id")
    private String userId;

    @JsonProperty("content_id")
    private String contentId;

    @JsonProperty("event_type")
    private EventType eventType;

    @JsonProperty("platform")
    private String platform;

    @JsonProperty("timestamp")
    private Instant timestamp;

    @JsonProperty("metric_name")
    private String metricName;

    @JsonProperty("metric_value")
    private Long metricValue;

    @JsonProperty("metadata")
    private Map<String, String> metadata;

    public AnalyticsEvent() {
        this.eventId = UUID.randomUUID().toString();
        this.timestamp = Instant.now();
    }

    public AnalyticsEvent(String userId, String contentId, EventType eventType,
                         String platform, String metricName, Long metricValue) {
        this();
        this.userId = userId;
        this.contentId = contentId;
        this.eventType = eventType;
        this.platform = platform;
        this.metricName = metricName;
        this.metricValue = metricValue;
    }

    // Getters and Setters
    public String getEventId() {
        return eventId;
    }

    public void setEventId(String eventId) {
        this.eventId = eventId;
    }

    public String getUserId() {
        return userId;
    }

    public void setUserId(String userId) {
        this.userId = userId;
    }

    public String getContentId() {
        return contentId;
    }

    public void setContentId(String contentId) {
        this.contentId = contentId;
    }

    public EventType getEventType() {
        return eventType;
    }

    public void setEventType(EventType eventType) {
        this.eventType = eventType;
    }

    public String getPlatform() {
        return platform;
    }

    public void setPlatform(String platform) {
        this.platform = platform;
    }

    public Instant getTimestamp() {
        return timestamp;
    }

    public void setTimestamp(Instant timestamp) {
        this.timestamp = timestamp;
    }

    public String getMetricName() {
        return metricName;
    }

    public void setMetricName(String metricName) {
        this.metricName = metricName;
    }

    public Long getMetricValue() {
        return metricValue;
    }

    public void setMetricValue(Long metricValue) {
        this.metricValue = metricValue;
    }

    public Map<String, String> getMetadata() {
        return metadata;
    }

    public void setMetadata(Map<String, String> metadata) {
        this.metadata = metadata;
    }

    @Override
    public String toString() {
        return "AnalyticsEvent{" +
                "eventId='" + eventId + '\'' +
                ", userId='" + userId + '\'' +
                ", contentId='" + contentId + '\'' +
                ", eventType=" + eventType +
                ", platform='" + platform + '\'' +
                ", timestamp=" + timestamp +
                ", metricName='" + metricName + '\'' +
                ", metricValue=" + metricValue +
                '}';
    }
}
