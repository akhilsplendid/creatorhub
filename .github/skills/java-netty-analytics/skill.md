---
name: "Java Netty High-Performance Analytics"
description: "Use this skill when building the Analytics Service with Java Netty + Kafka for CreatorHub. Provides patterns for 100K+ events/second processing, non-blocking I/O, multithreading, and JVM optimization."
---

# Java Netty High-Performance Analytics Skill

## When to Use
- Building Analytics Service (Java + Netty + Kafka)
- Performance tuning for high-throughput systems
- Implementing WebSocket real-time updates
- JVM optimization
- Multithreading for event processing

## Performance Targets

| Metric | Target |
|--------|--------|
| Concurrent Connections | 50K+ |
| Events/Second | 100K+ |
| Latency (p95) | <100ms |
| CPU Usage | <70% |
| Memory Usage | Stable (no leaks) |

## Netty HTTP Server Setup

### Mandatory Architecture

```java
public class AnalyticsServer {
    private final int port;
    private final EventLoopGroup bossGroup;
    private final EventLoopGroup workerGroup;

    public AnalyticsServer(int port) {
        this.port = port;
        // Boss group: Accept incoming connections
        this.bossGroup = new NioEventLoopGroup(1);
        // Worker group: Handle I/O operations (2x CPU cores)
        this.workerGroup = new NioEventLoopGroup(
            Runtime.getRuntime().availableProcessors() * 2
        );
    }

    public void start() throws InterruptedException {
        ServerBootstrap bootstrap = new ServerBootstrap()
            .group(bossGroup, workerGroup)
            .channel(NioServerSocketChannel.class)
            .childHandler(new ChannelInitializer<SocketChannel>() {
                @Override
                protected void initChannel(SocketChannel ch) {
                    ChannelPipeline pipeline = ch.pipeline();

                    // HTTP codec
                    pipeline.addLast(new HttpServerCodec());
                    pipeline.addLast(new HttpObjectAggregator(65536));

                    // Custom handlers
                    pipeline.addLast(new AuthHandler());
                    pipeline.addLast(new AnalyticsHandler(kafkaProducer));
                }
            })
            .option(ChannelOption.SO_BACKLOG, 128)
            .childOption(ChannelOption.SO_KEEPALIVE, true)
            .childOption(ChannelOption.TCP_NODELAY, true);

        ChannelFuture future = bootstrap.bind(port).sync();
        System.out.println("Server started on port " + port);
        future.channel().closeFuture().sync();
    }

    public void stop() {
        workerGroup.shutdownGracefully();
        bossGroup.shutdownGracefully();
    }
}
```

## Kafka Integration for Event Streaming

### Producer Configuration (High-Throughput)

```java
public class KafkaEventProducer {
    private final KafkaProducer<String, Event> producer;

    public KafkaEventProducer() {
        Properties props = new Properties();
        props.put(ProducerConfig.BOOTSTRAP_SERVERS_CONFIG, "localhost:9092");
        props.put(ProducerConfig.KEY_SERIALIZER_CLASS_CONFIG,
                  StringSerializer.class.getName());
        props.put(ProducerConfig.VALUE_SERIALIZER_CLASS_CONFIG,
                  JsonSerializer.class.getName());

        // Performance optimization
        props.put(ProducerConfig.ACKS_CONFIG, "1");           // Leader ack only
        props.put(ProducerConfig.BATCH_SIZE_CONFIG, 32768);   // 32KB batches
        props.put(ProducerConfig.LINGER_MS_CONFIG, 10);       // Wait 10ms
        props.put(ProducerConfig.COMPRESSION_TYPE_CONFIG, "snappy");
        props.put(ProducerConfig.BUFFER_MEMORY_CONFIG, 67108864); // 64MB buffer

        this.producer = new KafkaProducer<>(props);
    }

    public void sendEvent(Event event) {
        ProducerRecord<String, Event> record = new ProducerRecord<>(
            "analytics-events",
            event.getUserId(),
            event
        );

        // Async send with callback
        producer.send(record, (metadata, exception) -> {
            if (exception != null) {
                log.error("Failed to send event", exception);
                // Implement retry or dead letter queue
            } else {
                log.debug("Event sent to partition {} offset {}",
                         metadata.partition(), metadata.offset());
            }
        });
    }
}
```

### Consumer Configuration (High-Throughput)

```java
public class KafkaEventConsumer {
    private final KafkaConsumer<String, Event> consumer;
    private final ExecutorService executorService;

    public KafkaEventConsumer() {
        Properties props = new Properties();
        props.put(ConsumerConfig.BOOTSTRAP_SERVERS_CONFIG, "localhost:9092");
        props.put(ConsumerConfig.GROUP_ID_CONFIG, "analytics-processor");
        props.put(ConsumerConfig.KEY_DESERIALIZER_CLASS_CONFIG,
                  StringDeserializer.class.getName());
        props.put(ConsumerConfig.VALUE_DESERIALIZER_CLASS_CONFIG,
                  JsonDeserializer.class.getName());

        // Performance tuning
        props.put(ConsumerConfig.FETCH_MIN_BYTES_CONFIG, 1024);
        props.put(ConsumerConfig.FETCH_MAX_WAIT_MS_CONFIG, 100);
        props.put(ConsumerConfig.MAX_POLL_RECORDS_CONFIG, 500);
        props.put(ConsumerConfig.AUTO_OFFSET_RESET_CONFIG, "earliest");

        this.consumer = new KafkaConsumer<>(props);
        this.executorService = Executors.newFixedThreadPool(
            Runtime.getRuntime().availableProcessors()
        );
    }

    public void start() {
        consumer.subscribe(Collections.singletonList("analytics-events"));

        while (true) {
            ConsumerRecords<String, Event> records = consumer.poll(
                Duration.ofMillis(100)
            );

            // Process records in parallel
            List<Future<?>> futures = new ArrayList<>();
            for (ConsumerRecord<String, Event> record : records) {
                futures.add(executorService.submit(() ->
                    processEvent(record.value())
                ));
            }

            // Wait for all processing to complete
            futures.forEach(future -> {
                try {
                    future.get();
                } catch (Exception e) {
                    log.error("Event processing failed", e);
                }
            });

            // Commit offsets after processing
            consumer.commitSync();
        }
    }

    private void processEvent(Event event) {
        // Business logic: aggregate, store, update real-time dashboards
    }
}
```

## WebSocket for Real-Time Updates

```java
public class WebSocketHandler extends SimpleChannelInboundHandler<WebSocketFrame> {
    private static final Set<Channel> channels =
        Collections.synchronizedSet(new HashSet<>());

    @Override
    public void channelActive(ChannelHandlerContext ctx) {
        channels.add(ctx.channel());
        log.info("WebSocket client connected: {}", ctx.channel().id());
    }

    @Override
    public void channelInactive(ChannelHandlerContext ctx) {
        channels.remove(ctx.channel());
        log.info("WebSocket client disconnected: {}", ctx.channel().id());
    }

    @Override
    protected void channelRead0(ChannelHandlerContext ctx,
                                WebSocketFrame frame) {
        if (frame instanceof TextWebSocketFrame) {
            String request = ((TextWebSocketFrame) frame).text();
            // Handle client requests
        }
    }

    // Broadcast to all clients
    public static void broadcast(String message) {
        TextWebSocketFrame frame = new TextWebSocketFrame(message);
        synchronized (channels) {
            for (Channel channel : channels) {
                if (channel.isActive()) {
                    channel.writeAndFlush(frame.copy());
                }
            }
        }
    }
}
```

## JVM Performance Tuning

### Mandatory JVM Flags

```bash
java -server \
  -Xms4g -Xmx4g \                    # Fixed heap size (prevents resizing)
  -XX:+UseG1GC \                      # G1 garbage collector
  -XX:MaxGCPauseMillis=200 \          # GC pause target
  -XX:G1HeapRegionSize=16m \          # Region size
  -XX:+UseStringDeduplication \       # Save memory on strings
  -XX:+ParallelRefProcEnabled \       # Parallel reference processing
  -XX:+UnlockExperimentalVMOptions \
  -XX:+AggressiveOpts \               # Enable optimizations
  -XX:+AlwaysPreTouch \               # Touch memory on startup
  -Dio.netty.allocator.type=pooled \  # Pooled buffers
  -Dio.netty.leakDetection.level=simple \
  -jar analytics-service.jar
```

### Netty-Specific Tuning

```java
// Connection pooling
bootstrap.option(ChannelOption.SO_BACKLOG, 1024)
         .option(ChannelOption.ALLOCATOR, PooledByteBufAllocator.DEFAULT)
         .childOption(ChannelOption.SO_KEEPALIVE, true)
         .childOption(ChannelOption.TCP_NODELAY, true)
         .childOption(ChannelOption.ALLOCATOR, PooledByteBufAllocator.DEFAULT)
         .childOption(ChannelOption.WRITE_BUFFER_WATER_MARK,
                     new WriteBufferWaterMark(8 * 1024, 32 * 1024));
```

## Multithreading Best Practices

### Thread Pool Configuration

```java
// For CPU-bound tasks
ExecutorService cpuBound = new ThreadPoolExecutor(
    Runtime.getRuntime().availableProcessors(),
    Runtime.getRuntime().availableProcessors() * 2,
    60L, TimeUnit.SECONDS,
    new LinkedBlockingQueue<>(1000),
    new ThreadPoolExecutor.CallerRunsPolicy()
);

// For I/O-bound tasks (database, external APIs)
ExecutorService ioBound = new ThreadPoolExecutor(
    50,  // More threads for I/O
    200,
    60L, TimeUnit.SECONDS,
    new LinkedBlockingQueue<>(5000),
    new ThreadPoolExecutor.CallerRunsPolicy()
);
```

## Performance Monitoring

```java
@Component
public class PerformanceMetrics {
    private final MeterRegistry meterRegistry;

    public PerformanceMetrics(MeterRegistry registry) {
        this.meterRegistry = registry;
    }

    public void recordEvent(String eventType, long processingTimeMs) {
        // Count events
        meterRegistry.counter("events.processed",
            "type", eventType).increment();

        // Record processing time
        meterRegistry.timer("events.processing.time",
            "type", eventType).record(processingTimeMs, TimeUnit.MILLISECONDS);
    }

    public void recordKafkaLag(long lag) {
        meterRegistry.gauge("kafka.consumer.lag", lag);
    }
}
```

## Testing Strategy

### Load Testing

```java
@Test
public void testHighThroughput() throws Exception {
    int totalEvents = 100_000;
    int concurrency = 100;

    ExecutorService executor = Executors.newFixedThreadPool(concurrency);
    CountDownLatch latch = new CountDownLatch(totalEvents);

    long startTime = System.currentTimeMillis();

    for (int i = 0; i < totalEvents; i++) {
        executor.submit(() -> {
            try {
                sendEvent(createRandomEvent());
            } finally {
                latch.countDown();
            }
        });
    }

    latch.await();
    long duration = System.currentTimeMillis() - startTime;

    double throughput = (totalEvents * 1000.0) / duration;
    System.out.printf("Throughput: %.2f events/second%n", throughput);

    // Assert throughput > 100K events/second
    assertThat(throughput).isGreaterThan(100_000);
}
```

## Common Mistakes to Avoid

1. ❌ **Blocking I/O in Netty Handlers**
   - Use EventExecutorGroup for blocking operations
   - Never call `Thread.sleep()` in handler

2. ❌ **Not Releasing ByteBuf**
   - Always call `ReferenceCountUtil.release(msg)`
   - Use `SimpleChannelInboundHandler` for automatic release

3. ❌ **Large Object Allocations**
   - Use object pooling
   - Reuse buffers

4. ❌ **Synchronous Kafka Operations**
   - Always use async send with callbacks
   - Batch records when possible

5. ❌ **Ignoring Backpressure**
   - Monitor queue sizes
   - Implement circuit breakers

## Deployment Checklist

- [ ] JVM flags optimized for production
- [ ] Connection pools configured
- [ ] Kafka topics created with proper partitions
- [ ] Monitoring/metrics enabled (Prometheus)
- [ ] Load testing passed (100K+ events/sec)
- [ ] Memory leak detection (no leaks)
- [ ] Graceful shutdown implemented
- [ ] Error handling and retry logic
- [ ] Circuit breakers configured
- [ ] Logging at appropriate levels

## Performance Troubleshooting

| Symptom | Likely Cause | Solution |
|---------|--------------|----------|
| High CPU | Too many threads | Reduce thread pool size |
| High Memory | ByteBuf leaks | Enable leak detection |
| Slow Responses | Blocking calls | Move to async/non-blocking |
| Low Throughput | Small batches | Increase Kafka batch size |
| GC Pauses | Heap too small | Increase heap, tune GC |
