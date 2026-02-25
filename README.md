# CreatorHub - Multi-Platform Content Management SaaS

A comprehensive microservices-based SaaS platform for content creators to manage, track, and optimize their content across multiple platforms.

## Architecture Overview

CreatorHub is built using a modern microservices architecture with the following services.

### Services

1. **API Gateway** (Port 8080) - Spring Cloud Gateway with JWT authentication, rate limiting, and circuit breaker
2. **User Service** (Port 8083) - Authentication, authorization, and user management
3. **Content Service** (Port 8081) - Multi-platform content management
4. **Analytics Service** (Port 8082) - Real-time analytics with Kafka Streams
5. **Notification Service** (Port 8084) - Multi-channel notifications

## Quick Start

```bash
cd creatorhub
docker-compose up -d
```

Access services at http://localhost:8080 (API Gateway)

## Documentation

See individual service READMEs for detailed information:
- [User Service](./user-service/)
- [Content Service](./content-service/)  
- [Analytics Service](./analytics-service/)
- [Notification Service](./notification-service/)
- [API Gateway](./api-gateway/)

## Architecture Diagram

```
                    ┌─────────────────┐
                    │   API Gateway   │
                    │   Port: 8080    │
                    └────────┬────────┘
                             │
          ┌──────────────────┼──────────────────┐
          │                  │                  │
     ┌────▼────┐       ┌─────▼─────┐      ┌────▼────┐
     │  User   │       │  Content  │      │Analytics│
     │ Service │       │  Service  │      │ Service │
     │  :8083  │       │   :8081   │      │  :8082  │
     └────┬────┘       └─────┬─────┘      └────┬────┘
          │                  │                  │
     PostgreSQL           MongoDB          Cassandra
```

