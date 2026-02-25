package com.creatorhub.notification.service;

import com.creatorhub.notification.dto.NotificationResponse;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.messaging.simp.SimpMessagingTemplate;
import org.springframework.stereotype.Service;

/**
 * Service for sending WebSocket notifications
 */
@Slf4j
@Service
@RequiredArgsConstructor
public class WebSocketNotificationService {

    private final SimpMessagingTemplate messagingTemplate;

    /**
     * Send notification to specific user
     */
    public void sendNotificationToUser(String userId, NotificationResponse notification) {
        try {
            messagingTemplate.convertAndSendToUser(
                userId,
                "/queue/notifications",
                notification
            );
            log.info("WebSocket notification sent to user: {}", userId);
        } catch (Exception e) {
            log.error("Failed to send WebSocket notification to user: {}", userId, e);
            throw new RuntimeException("Failed to send WebSocket notification: " + e.getMessage());
        }
    }

    /**
     * Broadcast notification to all users
     */
    public void broadcastNotification(NotificationResponse notification) {
        try {
            messagingTemplate.convertAndSend("/topic/notifications", notification);
            log.info("WebSocket notification broadcasted to all users");
        } catch (Exception e) {
            log.error("Failed to broadcast WebSocket notification", e);
            throw new RuntimeException("Failed to broadcast notification: " + e.getMessage());
        }
    }
}
