package com.creatorhub.user.model;

/**
 * User account status
 */
public enum UserStatus {
    PENDING_VERIFICATION,  // Email not verified yet
    ACTIVE,                // Account is active and can be used
    SUSPENDED,             // Account temporarily suspended
    BANNED,                // Account permanently banned
    DELETED                // Account marked for deletion
}
