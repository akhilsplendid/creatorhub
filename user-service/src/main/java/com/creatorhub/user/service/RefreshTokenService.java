package com.creatorhub.user.service;

import com.creatorhub.user.model.RefreshToken;
import com.creatorhub.user.model.User;
import com.creatorhub.user.repository.RefreshTokenRepository;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.time.LocalDateTime;
import java.util.Optional;
import java.util.UUID;

/**
 * Service for managing refresh tokens
 */
@Slf4j
@Service
@RequiredArgsConstructor
public class RefreshTokenService {

    private final RefreshTokenRepository refreshTokenRepository;

    @Value("${jwt.refresh-expiration-ms}")
    private long refreshTokenDurationMs;

    /**
     * Create refresh token for user
     */
    @Transactional
    public RefreshToken createRefreshToken(User user, String ipAddress, String userAgent) {
        log.debug("Creating refresh token for user: {}", user.getUsername());

        RefreshToken refreshToken = RefreshToken.builder()
                .user(user)
                .token(UUID.randomUUID().toString())
                .expiresAt(LocalDateTime.now().plusSeconds(refreshTokenDurationMs / 1000))
                .ipAddress(ipAddress)
                .userAgent(userAgent)
                .revoked(false)
                .build();

        return refreshTokenRepository.save(refreshToken);
    }

    /**
     * Find refresh token by token string
     */
    public Optional<RefreshToken> findByToken(String token) {
        return refreshTokenRepository.findByToken(token);
    }

    /**
     * Verify refresh token validity
     */
    public RefreshToken verifyExpiration(RefreshToken token) {
        if (token.isExpired()) {
            refreshTokenRepository.delete(token);
            throw new RuntimeException("Refresh token expired. Please login again.");
        }

        if (token.getRevoked()) {
            throw new RuntimeException("Refresh token has been revoked. Please login again.");
        }

        return token;
    }

    /**
     * Revoke all tokens for a user
     */
    @Transactional
    public void revokeAllUserTokens(User user) {
        log.debug("Revoking all tokens for user: {}", user.getUsername());
        refreshTokenRepository.revokeAllUserTokens(user);
    }

    /**
     * Delete expired tokens (cleanup job)
     */
    @Transactional
    public int deleteExpiredTokens() {
        log.info("Deleting expired refresh tokens");
        refreshTokenRepository.deleteExpiredTokens(LocalDateTime.now());
        return 0; // Could return count if needed
    }

    /**
     * Revoke specific token
     */
    @Transactional
    public void revokeToken(String token) {
        refreshTokenRepository.findByToken(token).ifPresent(rt -> {
            rt.setRevoked(true);
            refreshTokenRepository.save(rt);
            log.debug("Revoked refresh token: {}", token);
        });
    }
}
