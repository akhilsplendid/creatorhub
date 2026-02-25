package com.creatorhub.notification.service;

import com.creatorhub.notification.dto.NotificationRequest;
import com.creatorhub.notification.dto.NotificationResponse;
import com.creatorhub.notification.model.Notification;
import com.creatorhub.notification.model.NotificationChannel;
import com.creatorhub.notification.model.NotificationStatus;
import com.creatorhub.notification.repository.NotificationRepository;
import com.fasterxml.jackson.databind.ObjectMapper;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.time.LocalDateTime;
import java.util.Map;
import java.util.UUID;

/**
 * Service for managing notifications
 */
@Slf4j
@Service
@RequiredArgsConstructor
public class NotificationService {

    private final NotificationRepository notificationRepository;
    private final EmailService emailService;
    private final WebSocketNotificationService webSocketService;
    private final ObjectMapper objectMapper;

    /**
     * Create and send a notification
     */
    @Transactional
    public NotificationResponse createNotification(NotificationRequest request) {
        log.info("Creating notification for user: {} with type: {}", request.getUserId(), request.getType());

        try {
            // Convert metadata to JSON string
            String metadataJson = null;
            if (request.getMetadata() != null) {
                metadataJson = objectMapper.writeValueAsString(request.getMetadata());
            }

            // Create notification entity
            Notification notification = Notification.builder()
                .userId(request.getUserId())
                .type(request.getType())
                .channel(request.getChannel())
                .title(request.getTitle())
                .message(request.getMessage())
                .metadata(metadataJson)
                .recipientEmail(request.getRecipientEmail())
                .templateName(request.getTemplateName())
                .scheduledFor(request.getScheduledFor())
                .expiresAt(request.getExpiresAt())
                .priority(request.getPriority())
                .status(NotificationStatus.PENDING)
                .build();

            notification = notificationRepository.save(notification);

            // Send notification based on channel
            sendNotification(notification);

            return mapToResponse(notification);
        } catch (Exception e) {
            log.error("Failed to create notification for user: {}", request.getUserId(), e);
            throw new RuntimeException("Failed to create notification: " + e.getMessage());
        }
    }

    /**
     * Send notification via appropriate channel
     */
    private void sendNotification(Notification notification) {
        try {
            switch (notification.getChannel()) {
                case EMAIL -> sendEmailNotification(notification);
                case IN_APP, WEBSOCKET -> sendWebSocketNotification(notification);
                case PUSH -> sendPushNotification(notification);
                case SMS -> sendSmsNotification(notification);
            }

            // Update status to SENT
            notification.setStatus(NotificationStatus.SENT);
            notification.setSentAt(LocalDateTime.now());
            notificationRepository.save(notification);

            log.info("Notification sent successfully: {}", notification.getId());
        } catch (Exception e) {
            log.error("Failed to send notification: {}", notification.getId(), e);

            // Update failure status
            notification.setStatus(NotificationStatus.FAILED);
            notification.setFailedAt(LocalDateTime.now());
            notification.setErrorMessage(e.getMessage());
            notification.setRetryCount(notification.getRetryCount() + 1);
            notificationRepository.save(notification);
        }
    }

    /**
     * Send email notification
     */
    private void sendEmailNotification(Notification notification) {
        if (notification.getTemplateName() != null && !notification.getTemplateName().isEmpty()) {
            // Send template email
            Map<String, Object> variables = parseMetadata(notification.getMetadata());
            emailService.sendTemplateEmail(
                notification.getRecipientEmail(),
                notification.getTitle(),
                notification.getTemplateName(),
                variables
            );
        } else {
            // Send simple email
            emailService.sendSimpleEmail(
                notification.getRecipientEmail(),
                notification.getTitle(),
                notification.getMessage()
            );
        }
    }

    /**
     * Send WebSocket notification
     */
    private void sendWebSocketNotification(Notification notification) {
        webSocketService.sendNotificationToUser(
            notification.getUserId().toString(),
            mapToResponse(notification)
        );
    }

    /**
     * Send push notification (placeholder)
     */
    private void sendPushNotification(Notification notification) {
        log.info("Push notification not yet implemented: {}", notification.getId());
        // TODO: Implement push notification via Firebase/APNs
    }

    /**
     * Send SMS notification (placeholder)
     */
    private void sendSmsNotification(Notification notification) {
        log.info("SMS notification not yet implemented: {}", notification.getId());
        // TODO: Implement SMS via Twilio/AWS SNS
    }

    /**
     * Get user notifications
     */
    public Page<NotificationResponse> getUserNotifications(UUID userId, Pageable pageable) {
        return notificationRepository.findByUserIdOrderByCreatedAtDesc(userId, pageable)
            .map(this::mapToResponse);
    }

    /**
     * Get unread notifications
     */
    public Page<NotificationResponse> getUnreadNotifications(UUID userId, Pageable pageable) {
        return notificationRepository.findUnreadByUserId(userId, pageable)
            .map(this::mapToResponse);
    }

    /**
     * Count unread notifications
     */
    public Long countUnread(UUID userId) {
        return notificationRepository.countUnreadByUserId(userId);
    }

    /**
     * Mark notification as read
     */
    @Transactional
    public void markAsRead(UUID notificationId) {
        notificationRepository.markAsRead(notificationId, LocalDateTime.now());
        log.info("Notification marked as read: {}", notificationId);
    }

    /**
     * Mark all user notifications as read
     */
    @Transactional
    public void markAllAsRead(UUID userId) {
        notificationRepository.markAllAsRead(userId, LocalDateTime.now());
        log.info("All notifications marked as read for user: {}", userId);
    }

    /**
     * Delete notification
     */
    @Transactional
    public void deleteNotification(UUID notificationId) {
        notificationRepository.deleteById(notificationId);
        log.info("Notification deleted: {}", notificationId);
    }

    /**
     * Parse metadata JSON to Map
     */
    private Map<String, Object> parseMetadata(String metadataJson) {
        try {
            if (metadataJson == null || metadataJson.isEmpty()) {
                return Map.of();
            }
            return objectMapper.readValue(metadataJson, Map.class);
        } catch (Exception e) {
            log.error("Failed to parse metadata JSON", e);
            return Map.of();
        }
    }

    /**
     * Map entity to response DTO
     */
    private NotificationResponse mapToResponse(Notification notification) {
        return NotificationResponse.builder()
            .id(notification.getId())
            .userId(notification.getUserId())
            .type(notification.getType())
            .channel(notification.getChannel())
            .title(notification.getTitle())
            .message(notification.getMessage())
            .status(notification.getStatus())
            .readAt(notification.getReadAt())
            .sentAt(notification.getSentAt())
            .createdAt(notification.getCreatedAt())
            .expiresAt(notification.getExpiresAt())
            .priority(notification.getPriority())
            .build();
    }
}
