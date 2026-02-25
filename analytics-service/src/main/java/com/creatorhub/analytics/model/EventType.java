package com.creatorhub.analytics.model;

/**
 * Types of analytics events tracked in the system
 */
public enum EventType {
    // Content Performance Events
    VIEW,
    LIKE,
    SHARE,
    COMMENT,
    CLICK,

    // Content Lifecycle Events
    PUBLISHED,
    SCHEDULED,
    DRAFT_SAVED,
    DELETED,

    // User Engagement Events
    SUBSCRIPTION,
    UNSUBSCRIPTION,
    FOLLOW,
    UNFOLLOW,

    // Platform-Specific Events
    YOUTUBE_WATCH_TIME,
    INSTAGRAM_STORY_VIEW,
    TWITTER_RETWEET,
    TIKTOK_COMPLETION_RATE,
    LINKEDIN_IMPRESSION,

    // System Events
    API_CALL,
    ERROR,
    CONVERSION
}
