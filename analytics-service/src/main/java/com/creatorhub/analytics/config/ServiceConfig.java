package com.creatorhub.analytics.config;

import java.util.Properties;

/**
 * Configuration for Analytics Service
 */
public class ServiceConfig {

    // WebSocket Server Configuration
    private final int websocketPort;
    private final int bossThreads;
    private final int workerThreads;

    // Kafka Configuration
    private final String kafkaBootstrapServers;
    private final String kafkaGroupId;
    private final String analyticsTopic;
    private final int kafkaConsumerThreads;

    // Cassandra Configuration
    private final String cassandraHost;
    private final int cassandraPort;
    private final String cassandraKeyspace;
    private final String cassandraDatacenter;

    // Redis Configuration
    private final String redisHost;
    private final int redisPort;
    private final String redisPassword;
    private final int redisTtlSeconds;

    // Processing Configuration
    private final int windowSizeSeconds;
    private final int batchSize;
    private final int flushIntervalMs;

    private ServiceConfig(Builder builder) {
        this.websocketPort = builder.websocketPort;
        this.bossThreads = builder.bossThreads;
        this.workerThreads = builder.workerThreads;
        this.kafkaBootstrapServers = builder.kafkaBootstrapServers;
        this.kafkaGroupId = builder.kafkaGroupId;
        this.analyticsTopic = builder.analyticsTopic;
        this.kafkaConsumerThreads = builder.kafkaConsumerThreads;
        this.cassandraHost = builder.cassandraHost;
        this.cassandraPort = builder.cassandraPort;
        this.cassandraKeyspace = builder.cassandraKeyspace;
        this.cassandraDatacenter = builder.cassandraDatacenter;
        this.redisHost = builder.redisHost;
        this.redisPort = builder.redisPort;
        this.redisPassword = builder.redisPassword;
        this.redisTtlSeconds = builder.redisTtlSeconds;
        this.windowSizeSeconds = builder.windowSizeSeconds;
        this.batchSize = builder.batchSize;
        this.flushIntervalMs = builder.flushIntervalMs;
    }

    public static ServiceConfig fromEnvironment() {
        return new Builder()
                .websocketPort(getEnvInt("WEBSOCKET_PORT", 8082))
                .bossThreads(getEnvInt("BOSS_THREADS", 1))
                .workerThreads(getEnvInt("WORKER_THREADS", 4))
                .kafkaBootstrapServers(getEnv("KAFKA_BOOTSTRAP_SERVERS", "localhost:9092"))
                .kafkaGroupId(getEnv("KAFKA_GROUP_ID", "analytics-service"))
                .analyticsTopic(getEnv("ANALYTICS_TOPIC", "analytics.events"))
                .kafkaConsumerThreads(getEnvInt("KAFKA_CONSUMER_THREADS", 4))
                .cassandraHost(getEnv("CASSANDRA_HOST", "localhost"))
                .cassandraPort(getEnvInt("CASSANDRA_PORT", 9042))
                .cassandraKeyspace(getEnv("CASSANDRA_KEYSPACE", "creatorhub"))
                .cassandraDatacenter(getEnv("CASSANDRA_DATACENTER", "datacenter1"))
                .redisHost(getEnv("REDIS_HOST", "localhost"))
                .redisPort(getEnvInt("REDIS_PORT", 6379))
                .redisPassword(getEnv("REDIS_PASSWORD", ""))
                .redisTtlSeconds(getEnvInt("REDIS_TTL_SECONDS", 300))
                .windowSizeSeconds(getEnvInt("WINDOW_SIZE_SECONDS", 60))
                .batchSize(getEnvInt("BATCH_SIZE", 100))
                .flushIntervalMs(getEnvInt("FLUSH_INTERVAL_MS", 5000))
                .build();
    }

    private static String getEnv(String key, String defaultValue) {
        String value = System.getenv(key);
        return value != null ? value : defaultValue;
    }

    private static int getEnvInt(String key, int defaultValue) {
        String value = System.getenv(key);
        return value != null ? Integer.parseInt(value) : defaultValue;
    }

    public Properties getKafkaConsumerProperties() {
        Properties props = new Properties();
        props.put("bootstrap.servers", kafkaBootstrapServers);
        props.put("group.id", kafkaGroupId);
        props.put("enable.auto.commit", "true");
        props.put("auto.commit.interval.ms", "1000");
        props.put("key.deserializer", "org.apache.kafka.common.serialization.StringDeserializer");
        props.put("value.deserializer", "org.apache.kafka.common.serialization.StringDeserializer");
        props.put("max.poll.records", String.valueOf(batchSize));
        return props;
    }

    // Getters
    public int getWebsocketPort() {
        return websocketPort;
    }

    public int getBossThreads() {
        return bossThreads;
    }

    public int getWorkerThreads() {
        return workerThreads;
    }

    public String getKafkaBootstrapServers() {
        return kafkaBootstrapServers;
    }

    public String getKafkaGroupId() {
        return kafkaGroupId;
    }

    public String getAnalyticsTopic() {
        return analyticsTopic;
    }

    public int getKafkaConsumerThreads() {
        return kafkaConsumerThreads;
    }

    public String getCassandraHost() {
        return cassandraHost;
    }

    public int getCassandraPort() {
        return cassandraPort;
    }

    public String getCassandraKeyspace() {
        return cassandraKeyspace;
    }

    public String getCassandraDatacenter() {
        return cassandraDatacenter;
    }

    public String getRedisHost() {
        return redisHost;
    }

    public int getRedisPort() {
        return redisPort;
    }

    public String getRedisPassword() {
        return redisPassword;
    }

    public int getRedisTtlSeconds() {
        return redisTtlSeconds;
    }

    public int getWindowSizeSeconds() {
        return windowSizeSeconds;
    }

    public int getBatchSize() {
        return batchSize;
    }

    public int getFlushIntervalMs() {
        return flushIntervalMs;
    }

    public static class Builder {
        private int websocketPort = 8082;
        private int bossThreads = 1;
        private int workerThreads = 4;
        private String kafkaBootstrapServers = "localhost:9092";
        private String kafkaGroupId = "analytics-service";
        private String analyticsTopic = "analytics.events";
        private int kafkaConsumerThreads = 4;
        private String cassandraHost = "localhost";
        private int cassandraPort = 9042;
        private String cassandraKeyspace = "creatorhub";
        private String cassandraDatacenter = "datacenter1";
        private String redisHost = "localhost";
        private int redisPort = 6379;
        private String redisPassword = "";
        private int redisTtlSeconds = 300;
        private int windowSizeSeconds = 60;
        private int batchSize = 100;
        private int flushIntervalMs = 5000;

        public Builder websocketPort(int websocketPort) {
            this.websocketPort = websocketPort;
            return this;
        }

        public Builder bossThreads(int bossThreads) {
            this.bossThreads = bossThreads;
            return this;
        }

        public Builder workerThreads(int workerThreads) {
            this.workerThreads = workerThreads;
            return this;
        }

        public Builder kafkaBootstrapServers(String kafkaBootstrapServers) {
            this.kafkaBootstrapServers = kafkaBootstrapServers;
            return this;
        }

        public Builder kafkaGroupId(String kafkaGroupId) {
            this.kafkaGroupId = kafkaGroupId;
            return this;
        }

        public Builder analyticsTopic(String analyticsTopic) {
            this.analyticsTopic = analyticsTopic;
            return this;
        }

        public Builder kafkaConsumerThreads(int kafkaConsumerThreads) {
            this.kafkaConsumerThreads = kafkaConsumerThreads;
            return this;
        }

        public Builder cassandraHost(String cassandraHost) {
            this.cassandraHost = cassandraHost;
            return this;
        }

        public Builder cassandraPort(int cassandraPort) {
            this.cassandraPort = cassandraPort;
            return this;
        }

        public Builder cassandraKeyspace(String cassandraKeyspace) {
            this.cassandraKeyspace = cassandraKeyspace;
            return this;
        }

        public Builder cassandraDatacenter(String cassandraDatacenter) {
            this.cassandraDatacenter = cassandraDatacenter;
            return this;
        }

        public Builder redisHost(String redisHost) {
            this.redisHost = redisHost;
            return this;
        }

        public Builder redisPort(int redisPort) {
            this.redisPort = redisPort;
            return this;
        }

        public Builder redisPassword(String redisPassword) {
            this.redisPassword = redisPassword;
            return this;
        }

        public Builder redisTtlSeconds(int redisTtlSeconds) {
            this.redisTtlSeconds = redisTtlSeconds;
            return this;
        }

        public Builder windowSizeSeconds(int windowSizeSeconds) {
            this.windowSizeSeconds = windowSizeSeconds;
            return this;
        }

        public Builder batchSize(int batchSize) {
            this.batchSize = batchSize;
            return this;
        }

        public Builder flushIntervalMs(int flushIntervalMs) {
            this.flushIntervalMs = flushIntervalMs;
            return this;
        }

        public ServiceConfig build() {
            return new ServiceConfig(this);
        }
    }
}
