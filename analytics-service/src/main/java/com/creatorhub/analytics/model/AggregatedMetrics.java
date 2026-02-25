package com.creatorhub.analytics.model;

import com.fasterxml.jackson.annotation.JsonProperty;
import java.time.Instant;

/**
 * Aggregated metrics for real-time dashboards
 */
public class AggregatedMetrics {

    @JsonProperty("user_id")
    private String userId;

    @JsonProperty("content_id")
    private String contentId;

    @JsonProperty("platform")
    private String platform;

    @JsonProperty("window_start")
    private Instant windowStart;

    @JsonProperty("window_end")
    private Instant windowEnd;

    // Engagement Metrics
    @JsonProperty("total_views")
    private long totalViews;

    @JsonProperty("total_likes")
    private long totalLikes;

    @JsonProperty("total_shares")
    private long totalShares;

    @JsonProperty("total_comments")
    private long totalComments;

    // Performance Metrics
    @JsonProperty("engagement_rate")
    private double engagementRate;

    @JsonProperty("reach")
    private long reach;

    @JsonProperty("impressions")
    private long impressions;

    // Platform-Specific Metrics
    @JsonProperty("watch_time_seconds")
    private long watchTimeSeconds;

    @JsonProperty("completion_rate")
    private double completionRate;

    @JsonProperty("ctr")
    private double clickThroughRate;

    public AggregatedMetrics() {
    }

    public AggregatedMetrics(String userId, String contentId, String platform) {
        this.userId = userId;
        this.contentId = contentId;
        this.platform = platform;
        this.windowStart = Instant.now();
    }

    // Getters and Setters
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

    public String getPlatform() {
        return platform;
    }

    public void setPlatform(String platform) {
        this.platform = platform;
    }

    public Instant getWindowStart() {
        return windowStart;
    }

    public void setWindowStart(Instant windowStart) {
        this.windowStart = windowStart;
    }

    public Instant getWindowEnd() {
        return windowEnd;
    }

    public void setWindowEnd(Instant windowEnd) {
        this.windowEnd = windowEnd;
    }

    public long getTotalViews() {
        return totalViews;
    }

    public void setTotalViews(long totalViews) {
        this.totalViews = totalViews;
    }

    public long getTotalLikes() {
        return totalLikes;
    }

    public void setTotalLikes(long totalLikes) {
        this.totalLikes = totalLikes;
    }

    public long getTotalShares() {
        return totalShares;
    }

    public void setTotalShares(long totalShares) {
        this.totalShares = totalShares;
    }

    public long getTotalComments() {
        return totalComments;
    }

    public void setTotalComments(long totalComments) {
        this.totalComments = totalComments;
    }

    public double getEngagementRate() {
        return engagementRate;
    }

    public void setEngagementRate(double engagementRate) {
        this.engagementRate = engagementRate;
    }

    public long getReach() {
        return reach;
    }

    public void setReach(long reach) {
        this.reach = reach;
    }

    public long getImpressions() {
        return impressions;
    }

    public void setImpressions(long impressions) {
        this.impressions = impressions;
    }

    public long getWatchTimeSeconds() {
        return watchTimeSeconds;
    }

    public void setWatchTimeSeconds(long watchTimeSeconds) {
        this.watchTimeSeconds = watchTimeSeconds;
    }

    public double getCompletionRate() {
        return completionRate;
    }

    public void setCompletionRate(double completionRate) {
        this.completionRate = completionRate;
    }

    public double getClickThroughRate() {
        return clickThroughRate;
    }

    public void setClickThroughRate(double clickThroughRate) {
        this.clickThroughRate = clickThroughRate;
    }

    /**
     * Calculate engagement rate based on total views
     */
    public void calculateEngagementRate() {
        if (totalViews > 0) {
            long totalEngagements = totalLikes + totalShares + totalComments;
            this.engagementRate = (double) totalEngagements / totalViews * 100;
        }
    }

    @Override
    public String toString() {
        return "AggregatedMetrics{" +
                "userId='" + userId + '\'' +
                ", contentId='" + contentId + '\'' +
                ", platform='" + platform + '\'' +
                ", totalViews=" + totalViews +
                ", totalLikes=" + totalLikes +
                ", totalShares=" + totalShares +
                ", engagementRate=" + engagementRate +
                '}';
    }
}
