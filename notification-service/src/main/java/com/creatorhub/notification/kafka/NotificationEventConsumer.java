package com.creatorhub.notification.kafka;

import com.creatorhub.notification.dto.NotificationRequest;
import com.creatorhub.notification.service.NotificationService;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.kafka.annotation.KafkaListener;
import org.springframework.stereotype.Component;

/**
 * Kafka consumer for notification events
 */
@Slf4j
@Component
@RequiredArgsConstructor
public class NotificationEventConsumer {

    private final NotificationService notificationService;

    /**
     * Listen for user events (registration, login, etc.)
     */
    @KafkaListener(topics = "user.events", groupId = "notification-service")
    public void consumeUserEvent(String eventJson) {
        log.info("Received user event: {}", eventJson);
        // Parse and create notification based on event
        // This is a placeholder - actual implementation would parse the event
    }

    /**
     * Listen for content events (published, approved, etc.)
     */
    @KafkaListener(topics = "content.events", groupId = "notification-service")
    public void consumeContentEvent(String eventJson) {
        log.info("Received content event: {}", eventJson);
        // Parse and create notification based on event
    }

    /**
     * Listen for analytics events (milestones, reports, etc.)
     */
    @KafkaListener(topics = "analytics.events", groupId = "notification-service")
    public void consumeAnalyticsEvent(String eventJson) {
        log.info("Received analytics event: {}", eventJson);
        // Parse and create notification based on event
    }

    /**
     * Listen for direct notification requests
     */
    @KafkaListener(topics = "notification.requests", groupId = "notification-service")
    public void consumeNotificationRequest(NotificationRequest request) {
        log.info("Received notification request for user: {}", request.getUserId());
        try {
            notificationService.createNotification(request);
        } catch (Exception e) {
            log.error("Failed to process notification request", e);
        }
    }
}
