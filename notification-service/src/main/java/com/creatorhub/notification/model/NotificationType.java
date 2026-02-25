package com.creatorhub.notification.model;

/**
 * Types of notifications supported by the system
 */
public enum NotificationType {
    // User-related notifications
    WELCOME,
    EMAIL_VERIFICATION,
    PASSWORD_RESET,
    ACCOUNT_LOCKED,

    // Content-related notifications
    CONTENT_PUBLISHED,
    CONTENT_APPROVED,
    CONTENT_REJECTED,
    NEW_COMMENT,
    COMMENT_REPLY,

    // Analytics notifications
    MILESTONE_REACHED,
    PERFORMANCE_REPORT,
    TREND_ALERT,

    // Engagement notifications
    NEW_FOLLOWER,
    NEW_LIKE,
    NEW_SHARE,
    MENTION,

    // System notifications
    MAINTENANCE_SCHEDULED,
    FEATURE_ANNOUNCEMENT,
    POLICY_UPDATE,

    // Custom notifications
    CUSTOM
}
