package com.creatorhub.analytics.kafka;

import com.creatorhub.analytics.config.ServiceConfig;
import com.creatorhub.analytics.model.AnalyticsEvent;
import com.creatorhub.analytics.processor.EventProcessor;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.datatype.jsr310.JavaTimeModule;
import org.apache.kafka.clients.consumer.ConsumerRecord;
import org.apache.kafka.clients.consumer.ConsumerRecords;
import org.apache.kafka.clients.consumer.KafkaConsumer;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import java.time.Duration;
import java.util.Collections;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.atomic.AtomicBoolean;

/**
 * Kafka consumer for analytics events
 * Consumes events from Kafka topic and processes them in real-time
 */
public class AnalyticsEventConsumer {

    private static final Logger logger = LoggerFactory.getLogger(AnalyticsEventConsumer.class);

    private final ServiceConfig config;
    private final EventProcessor eventProcessor;
    private final ObjectMapper objectMapper;
    private final ExecutorService executorService;
    private final AtomicBoolean running;

    public AnalyticsEventConsumer(ServiceConfig config, EventProcessor eventProcessor) {
        this.config = config;
        this.eventProcessor = eventProcessor;
        this.objectMapper = new ObjectMapper();
        this.objectMapper.registerModule(new JavaTimeModule());
        this.executorService = Executors.newFixedThreadPool(config.getKafkaConsumerThreads());
        this.running = new AtomicBoolean(false);
    }

    /**
     * Start consuming events from Kafka
     */
    public void start() {
        if (running.compareAndSet(false, true)) {
            logger.info("Starting Kafka consumer for topic: {}", config.getAnalyticsTopic());

            for (int i = 0; i < config.getKafkaConsumerThreads(); i++) {
                final int consumerId = i;
                executorService.submit(() -> consumeEvents(consumerId));
            }

            logger.info("Started {} Kafka consumer threads", config.getKafkaConsumerThreads());
        }
    }

    /**
     * Consume events from Kafka in a dedicated thread
     */
    private void consumeEvents(int consumerId) {
        KafkaConsumer<String, String> consumer = new KafkaConsumer<>(config.getKafkaConsumerProperties());
        consumer.subscribe(Collections.singletonList(config.getAnalyticsTopic()));

        logger.info("Consumer-{} subscribed to topic: {}", consumerId, config.getAnalyticsTopic());

        long eventsProcessed = 0;
        long lastLogTime = System.currentTimeMillis();

        try {
            while (running.get()) {
                ConsumerRecords<String, String> records = consumer.poll(Duration.ofMillis(1000));

                if (!records.isEmpty()) {
                    for (ConsumerRecord<String, String> record : records) {
                        try {
                            AnalyticsEvent event = parseEvent(record.value());
                            eventProcessor.process(event);
                            eventsProcessed++;

                            // Log throughput every 10 seconds
                            long currentTime = System.currentTimeMillis();
                            if (currentTime - lastLogTime >= 10000) {
                                logger.info("Consumer-{} processed {} events (total: {})",
                                        consumerId, eventsProcessed, eventsProcessed);
                                lastLogTime = currentTime;
                            }

                        } catch (Exception e) {
                            logger.error("Consumer-{} failed to process event: {}", consumerId, record.value(), e);
                        }
                    }
                }
            }
        } catch (Exception e) {
            logger.error("Consumer-{} encountered fatal error", consumerId, e);
        } finally {
            consumer.close();
            logger.info("Consumer-{} shut down. Total events processed: {}", consumerId, eventsProcessed);
        }
    }

    /**
     * Parse JSON event from Kafka
     */
    private AnalyticsEvent parseEvent(String json) throws Exception {
        return objectMapper.readValue(json, AnalyticsEvent.class);
    }

    /**
     * Stop consuming events
     */
    public void stop() {
        if (running.compareAndSet(true, false)) {
            logger.info("Stopping Kafka consumer...");
            executorService.shutdown();
            logger.info("Kafka consumer stopped");
        }
    }

    /**
     * Check if consumer is running
     */
    public boolean isRunning() {
        return running.get();
    }
}
