package com.creatorhub.notification.repository;

import com.creatorhub.notification.model.NotificationPreference;
import com.creatorhub.notification.model.NotificationType;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

import java.util.List;
import java.util.Optional;
import java.util.UUID;

/**
 * Repository for NotificationPreference entities
 */
@Repository
public interface NotificationPreferenceRepository extends JpaRepository<NotificationPreference, UUID> {

    /**
     * Find all preferences for a user
     */
    List<NotificationPreference> findByUserId(UUID userId);

    /**
     * Find specific preference for a user and notification type
     */
    Optional<NotificationPreference> findByUserIdAndNotificationType(
        UUID userId,
        NotificationType notificationType
    );

    /**
     * Check if user has email enabled for a notification type
     */
    boolean existsByUserIdAndNotificationTypeAndEmailEnabledTrue(
        UUID userId,
        NotificationType notificationType
    );
}
