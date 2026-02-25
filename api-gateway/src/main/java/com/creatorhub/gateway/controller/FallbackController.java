package com.creatorhub.gateway.controller;

import lombok.extern.slf4j.Slf4j;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import java.util.HashMap;
import java.util.Map;

/**
 * Fallback controller for circuit breaker
 */
@Slf4j
@RestController
@RequestMapping("/fallback")
public class FallbackController {

    @GetMapping("/user-service")
    public ResponseEntity<Map<String, String>> userServiceFallback() {
        log.warn("User Service is currently unavailable - circuit breaker triggered");

        Map<String, String> response = new HashMap<>();
        response.put("error", "User Service is temporarily unavailable");
        response.put("message", "Please try again later");
        response.put("status", "503");

        return ResponseEntity.status(HttpStatus.SERVICE_UNAVAILABLE).body(response);
    }

    @GetMapping("/content-service")
    public ResponseEntity<Map<String, String>> contentServiceFallback() {
        log.warn("Content Service is currently unavailable - circuit breaker triggered");

        Map<String, String> response = new HashMap<>();
        response.put("error", "Content Service is temporarily unavailable");
        response.put("message", "Please try again later");
        response.put("status", "503");

        return ResponseEntity.status(HttpStatus.SERVICE_UNAVAILABLE).body(response);
    }

    @GetMapping("/analytics-service")
    public ResponseEntity<Map<String, String>> analyticsServiceFallback() {
        log.warn("Analytics Service is currently unavailable - circuit breaker triggered");

        Map<String, String> response = new HashMap<>();
        response.put("error", "Analytics Service is temporarily unavailable");
        response.put("message", "Please try again later");
        response.put("status", "503");

        return ResponseEntity.status(HttpStatus.SERVICE_UNAVAILABLE).body(response);
    }

    @GetMapping("/notification-service")
    public ResponseEntity<Map<String, String>> notificationServiceFallback() {
        log.warn("Notification Service is currently unavailable - circuit breaker triggered");

        Map<String, String> response = new HashMap<>();
        response.put("error", "Notification Service is temporarily unavailable");
        response.put("message", "Please try again later");
        response.put("status", "503");

        return ResponseEntity.status(HttpStatus.SERVICE_UNAVAILABLE).body(response);
    }
}
