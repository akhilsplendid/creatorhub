package com.creatorhub.analytics;

import com.creatorhub.analytics.config.ServiceConfig;
import com.creatorhub.analytics.kafka.AnalyticsEventConsumer;
import com.creatorhub.analytics.processor.EventProcessor;
import com.creatorhub.analytics.repository.MetricsRepository;
import com.creatorhub.analytics.websocket.WebSocketServer;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

/**
 * Main entry point for Analytics Service
 * Starts Kafka consumer, event processor, and WebSocket server
 */
public class AnalyticsServiceMain {

    private static final Logger logger = LoggerFactory.getLogger(AnalyticsServiceMain.class);

    private static volatile boolean running = true;

    public static void main(String[] args) {
        logger.info("Starting CreatorHub Analytics Service...");

        // Load configuration from environment
        ServiceConfig config = ServiceConfig.fromEnvironment();
        logConfiguration(config);

        // Initialize components
        MetricsRepository repository = null;
        WebSocketServer webSocketServer = null;
        EventProcessor eventProcessor = null;
        AnalyticsEventConsumer kafkaConsumer = null;

        try {
            // 1. Initialize repository (Cassandra + Redis)
            repository = new MetricsRepository(config);
            logger.info("MetricsRepository initialized");

            // 2. Start WebSocket server for real-time dashboards
            webSocketServer = new WebSocketServer(config);
            webSocketServer.start();
            logger.info("WebSocket server started on port {}", config.getWebsocketPort());

            // 3. Start event processor
            eventProcessor = new EventProcessor(
                    repository,
                    webSocketServer,
                    config.getWindowSizeSeconds(),
                    config.getFlushIntervalMs()
            );
            eventProcessor.start();
            logger.info("EventProcessor started");

            // 4. Start Kafka consumer
            kafkaConsumer = new AnalyticsEventConsumer(config, eventProcessor);
            kafkaConsumer.start();
            logger.info("Kafka consumer started");

            logger.info("=================================================");
            logger.info("Analytics Service is running!");
            logger.info("WebSocket endpoint: ws://localhost:{}/analytics", config.getWebsocketPort());
            logger.info("Kafka topic: {}", config.getAnalyticsTopic());
            logger.info("=================================================");

            // Register shutdown hook
            final MetricsRepository finalRepository = repository;
            final WebSocketServer finalWebSocketServer = webSocketServer;
            final EventProcessor finalEventProcessor = eventProcessor;
            final AnalyticsEventConsumer finalKafkaConsumer = kafkaConsumer;

            Runtime.getRuntime().addShutdownHook(new Thread(() -> {
                logger.info("Shutdown signal received");
                running = false;
                shutdown(finalKafkaConsumer, finalEventProcessor, finalWebSocketServer, finalRepository);
            }));

            // Keep main thread alive
            while (running) {
                Thread.sleep(1000);

                // Log stats every 30 seconds
                if (System.currentTimeMillis() % 30000 < 1000) {
                    logStats(eventProcessor, webSocketServer);
                }
            }

        } catch (Exception e) {
            logger.error("Fatal error in Analytics Service", e);
            shutdown(kafkaConsumer, eventProcessor, webSocketServer, repository);
            System.exit(1);
        }
    }

    /**
     * Log configuration on startup
     */
    private static void logConfiguration(ServiceConfig config) {
        logger.info("Configuration:");
        logger.info("  WebSocket Port: {}", config.getWebsocketPort());
        logger.info("  Kafka Bootstrap: {}", config.getKafkaBootstrapServers());
        logger.info("  Kafka Topic: {}", config.getAnalyticsTopic());
        logger.info("  Kafka Consumer Threads: {}", config.getKafkaConsumerThreads());
        logger.info("  Cassandra: {}:{}/{}", config.getCassandraHost(),
                config.getCassandraPort(), config.getCassandraKeyspace());
        logger.info("  Redis: {}:{}", config.getRedisHost(), config.getRedisPort());
        logger.info("  Window Size: {}s", config.getWindowSizeSeconds());
        logger.info("  Flush Interval: {}ms", config.getFlushIntervalMs());
    }

    /**
     * Log runtime statistics
     */
    private static void logStats(EventProcessor processor, WebSocketServer webSocketServer) {
        logger.info("Runtime Stats:");
        logger.info("  Events Processed: {}", processor.getEventsProcessed());
        logger.info("  Active Windows: {}", processor.getActiveWindowCount());
        logger.info("  WebSocket Clients: {}", webSocketServer.getConnectedClientCount());
    }

    /**
     * Graceful shutdown
     */
    private static void shutdown(AnalyticsEventConsumer kafkaConsumer,
                                EventProcessor eventProcessor,
                                WebSocketServer webSocketServer,
                                MetricsRepository repository) {
        logger.info("Initiating graceful shutdown...");

        // Stop in reverse order of startup
        if (kafkaConsumer != null) {
            kafkaConsumer.stop();
        }

        if (eventProcessor != null) {
            eventProcessor.stop();
        }

        if (webSocketServer != null) {
            webSocketServer.shutdown();
        }

        if (repository != null) {
            repository.close();
        }

        logger.info("Analytics Service shut down successfully");
    }
}
