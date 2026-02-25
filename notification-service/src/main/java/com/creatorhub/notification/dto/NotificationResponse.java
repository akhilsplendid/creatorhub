package com.creatorhub.notification.dto;

import com.creatorhub.notification.model.NotificationChannel;
import com.creatorhub.notification.model.NotificationStatus;
import com.creatorhub.notification.model.NotificationType;
import com.fasterxml.jackson.annotation.JsonProperty;
import lombok.AllArgsConstructor;
import lombok.Builder;
import lombok.Data;
import lombok.NoArgsConstructor;

import java.time.LocalDateTime;
import java.util.UUID;

/**
 * DTO for notification responses
 */
@Data
@Builder
@NoArgsConstructor
@AllArgsConstructor
public class NotificationResponse {

    private UUID id;

    @JsonProperty("user_id")
    private UUID userId;

    private NotificationType type;

    private NotificationChannel channel;

    private String title;

    private String message;

    private NotificationStatus status;

    @JsonProperty("read_at")
    private LocalDateTime readAt;

    @JsonProperty("sent_at")
    private LocalDateTime sentAt;

    @JsonProperty("created_at")
    private LocalDateTime createdAt;

    @JsonProperty("expires_at")
    private LocalDateTime expiresAt;

    private Integer priority;
}
