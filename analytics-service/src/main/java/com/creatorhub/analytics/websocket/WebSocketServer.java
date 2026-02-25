package com.creatorhub.analytics.websocket;

import com.creatorhub.analytics.config.ServiceConfig;
import com.creatorhub.analytics.model.AggregatedMetrics;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.datatype.jsr310.JavaTimeModule;
import io.netty.bootstrap.ServerBootstrap;
import io.netty.channel.*;
import io.netty.channel.nio.NioEventLoopGroup;
import io.netty.channel.socket.SocketChannel;
import io.netty.channel.socket.nio.NioServerSocketChannel;
import io.netty.handler.codec.http.HttpObjectAggregator;
import io.netty.handler.codec.http.HttpServerCodec;
import io.netty.handler.codec.http.websocketx.TextWebSocketFrame;
import io.netty.handler.codec.http.websocketx.WebSocketServerProtocolHandler;
import io.netty.handler.logging.LogLevel;
import io.netty.handler.logging.LoggingHandler;
import io.netty.util.concurrent.DefaultThreadFactory;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import java.util.Set;
import java.util.concurrent.ConcurrentHashMap;

/**
 * Netty-based WebSocket server for real-time analytics dashboards
 * Broadcasts aggregated metrics to connected clients
 */
public class WebSocketServer {

    private static final Logger logger = LoggerFactory.getLogger(WebSocketServer.class);

    private final ServiceConfig config;
    private final ObjectMapper objectMapper;
    private final Set<Channel> connectedChannels;

    private EventLoopGroup bossGroup;
    private EventLoopGroup workerGroup;
    private Channel serverChannel;

    public WebSocketServer(ServiceConfig config) {
        this.config = config;
        this.objectMapper = new ObjectMapper();
        this.objectMapper.registerModule(new JavaTimeModule());
        this.connectedChannels = ConcurrentHashMap.newKeySet();
    }

    /**
     * Start the WebSocket server
     */
    public void start() throws InterruptedException {
        bossGroup = new NioEventLoopGroup(config.getBossThreads(),
                new DefaultThreadFactory("ws-boss"));
        workerGroup = new NioEventLoopGroup(config.getWorkerThreads(),
                new DefaultThreadFactory("ws-worker"));

        try {
            ServerBootstrap bootstrap = new ServerBootstrap();
            bootstrap.group(bossGroup, workerGroup)
                    .channel(NioServerSocketChannel.class)
                    .handler(new LoggingHandler(LogLevel.INFO))
                    .childHandler(new ChannelInitializer<SocketChannel>() {
                        @Override
                        protected void initChannel(SocketChannel ch) {
                            ChannelPipeline pipeline = ch.pipeline();
                            pipeline.addLast(new HttpServerCodec());
                            pipeline.addLast(new HttpObjectAggregator(65536));
                            pipeline.addLast(new WebSocketServerProtocolHandler("/analytics", null, true));
                            pipeline.addLast(new WebSocketFrameHandler(connectedChannels));
                        }
                    })
                    .option(ChannelOption.SO_BACKLOG, 128)
                    .childOption(ChannelOption.SO_KEEPALIVE, true);

            // Bind and start to accept connections
            ChannelFuture future = bootstrap.bind(config.getWebsocketPort()).sync();
            serverChannel = future.channel();

            logger.info("WebSocket server started on port {}", config.getWebsocketPort());

        } catch (Exception e) {
            logger.error("Failed to start WebSocket server", e);
            shutdown();
            throw e;
        }
    }

    /**
     * Broadcast aggregated metrics to all connected clients
     */
    public void broadcastMetrics(AggregatedMetrics metrics) {
        if (connectedChannels.isEmpty()) {
            return;
        }

        try {
            String json = objectMapper.writeValueAsString(metrics);
            TextWebSocketFrame frame = new TextWebSocketFrame(json);

            int sentCount = 0;
            for (Channel channel : connectedChannels) {
                if (channel.isActive()) {
                    channel.writeAndFlush(frame.retain());
                    sentCount++;
                }
            }

            frame.release();

            logger.debug("Broadcast metrics to {} clients: {}", sentCount, metrics);

        } catch (Exception e) {
            logger.error("Failed to broadcast metrics", e);
        }
    }

    /**
     * Get count of connected clients
     */
    public int getConnectedClientCount() {
        return connectedChannels.size();
    }

    /**
     * Shutdown the WebSocket server
     */
    public void shutdown() {
        logger.info("Shutting down WebSocket server...");

        if (serverChannel != null) {
            serverChannel.close();
        }

        if (workerGroup != null) {
            workerGroup.shutdownGracefully();
        }

        if (bossGroup != null) {
            bossGroup.shutdownGracefully();
        }

        logger.info("WebSocket server shut down");
    }

    /**
     * Handler for WebSocket frames
     */
    private static class WebSocketFrameHandler extends SimpleChannelInboundHandler<TextWebSocketFrame> {

        private static final Logger logger = LoggerFactory.getLogger(WebSocketFrameHandler.class);
        private final Set<Channel> connectedChannels;

        public WebSocketFrameHandler(Set<Channel> connectedChannels) {
            this.connectedChannels = connectedChannels;
        }

        @Override
        public void handlerAdded(ChannelHandlerContext ctx) {
            connectedChannels.add(ctx.channel());
            logger.info("Client connected: {} (total: {})",
                    ctx.channel().remoteAddress(), connectedChannels.size());
        }

        @Override
        public void handlerRemoved(ChannelHandlerContext ctx) {
            connectedChannels.remove(ctx.channel());
            logger.info("Client disconnected: {} (total: {})",
                    ctx.channel().remoteAddress(), connectedChannels.size());
        }

        @Override
        protected void channelRead0(ChannelHandlerContext ctx, TextWebSocketFrame msg) {
            // Echo back for ping/pong or handle client commands
            String request = msg.text();
            logger.debug("Received from client: {}", request);

            if ("ping".equalsIgnoreCase(request)) {
                ctx.channel().writeAndFlush(new TextWebSocketFrame("pong"));
            }
        }

        @Override
        public void exceptionCaught(ChannelHandlerContext ctx, Throwable cause) {
            logger.error("WebSocket error: {}", ctx.channel().remoteAddress(), cause);
            ctx.close();
        }
    }
}
