# Phase 4: User Service - IN PROGRESS 🚧

## Summary

Building a comprehensive User Service with JWT authentication, RBAC, and Spring Boot for CreatorHub platform.

## Completed So Far ✅

### 1. Project Setup
- [x] Maven POM with Spring Boot 3.2.1
- [x] Dependencies: Spring Security, JPA, PostgreSQL, Redis, JWT, Lombok
- [x] Package structure created
- [x] Application configuration (application.yml)

### 2. Data Models (JPA Entities)
- [x] **User** entity with full profile support
- [x] **Role** entity for RBAC
- [x] **Permission** entity for fine-grained access control
- [x] **RefreshToken** entity for JWT refresh mechanism
- [x] **UserStatus** enum (PENDING_VERIFICATION, ACTIVE, SUSPENDED, BANNED, DELETED)

### 3. DTOs (Data Transfer Objects)
- [x] RegisterRequest (with validation)
- [x] LoginRequest
- [x] AuthResponse (with nested UserDto)
- [x] RefreshTokenRequest

### 4. Repositories (Spring Data JPA)
- [x] UserRepository with custom queries
- [x] RoleRepository
- [x] RefreshTokenRepository with token management

### 5. Security Components
- [x] JwtTokenProvider (token generation and validation)
- [x] UserPrincipal (UserDetails implementation)

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│              User Service (Spring Boot)                 │
├─────────────────────────────────────────────────────────┤
│  Port: 8083                                            │
│  Context Path: /api                                     │
└────────┬────────────────────────────────────────────────┘
         │
         ▼
┌─────────────────────────────────────────────────────────┐
│                    REST Controllers                     │
│  - AuthController (/auth/register, /auth/login)       │
│  - UserController (/users/*)                           │
└────────┬────────────────────────────────────────────────┘
         │
         ▼
┌─────────────────────────────────────────────────────────┐
│                Service Layer                            │
│  - AuthService (register, login, verify)               │
│  - UserService (CRUD, profile management)              │
│  - RefreshTokenService (token management)              │
└────────┬────────────────────────────────────────────────┘
         │
         ├──────────────┬──────────────┐
         ▼              ▼              ▼
   ┌──────────┐  ┌──────────┐  ┌──────────┐
   │PostgreSQL│  │  Redis   │  │  Email   │
   │  Users   │  │  Cache   │  │  SMTP    │
   └──────────┘  └──────────┘  └──────────┘
```

## Database Schema

### Users Table
```sql
- user_id (UUID, PK)
- username (VARCHAR(50), UNIQUE)
- email (VARCHAR(100), UNIQUE)
- password (VARCHAR(255), BCrypt hashed)
- first_name, last_name
- phone_number
- profile_image_url
- status (ENUM: PENDING_VERIFICATION, ACTIVE, etc.)
- email_verified (BOOLEAN)
- verification_token
- password_reset_token
- last_login
- failed_login_attempts
- account_locked_until
- created_at, updated_at, deleted_at
```

### Roles Table
```sql
- id (BIGINT, PK)
- name (VARCHAR(50), UNIQUE)  # ROLE_USER, ROLE_CREATOR, ROLE_ADMIN
- description
```

### Permissions Table
```sql
- id (BIGINT, PK)
- name (VARCHAR(100), UNIQUE)  # content:create, analytics:view, etc.
- description
- resource
- action
```

### Refresh Tokens Table
```sql
- id (BIGINT, PK)
- token (VARCHAR(255), UNIQUE)
- user_id (FK to users)
- expires_at
- revoked (BOOLEAN)
- ip_address
- user_agent
- created_at
```

## Features Implemented

### Authentication
- JWT-based stateless authentication
- Access tokens (1-hour expiry)
- Refresh tokens (7-day expiry)
- Password validation (strong password requirements)
- BCrypt password hashing

### Authorization (RBAC)
- Role-Based Access Control
- Fine-grained permissions
- User → Roles → Permissions hierarchy

### Security
- Account locking after failed attempts (5 attempts, 30-min lock)
- Email verification tokens
- Password reset tokens with expiry
- IP address and user agent tracking

## Remaining Tasks

### Critical (Required for MVP)
- [ ] Implement AuthService (register, login, refresh)
- [ ] Implement UserService (user management)
- [ ] Implement RefreshTokenService
- [ ] Create AuthController (REST endpoints)
- [ ] Create UserController
- [ ] Configure Spring Security
- [ ] Add JWT authentication filter
- [ ] Create Dockerfile
- [ ] Create docker-compose.yml
- [ ] Database initialization (roles, permissions)

### Nice-to-Have
- [ ] Email verification service
- [ ] Password reset flow
- [ ] User profile update endpoints
- [ ] Admin endpoints (user management)
- [ ] Audit logging
- [ ] Rate limiting
- [ ] Comprehensive tests

## Technologies

| Technology | Version | Purpose |
|------------|---------|---------|
| **Spring Boot** | 3.2.1 | Framework |
| **Spring Security** | 6.2.1 | Authentication & Authorization |
| **Spring Data JPA** | 3.2.1 | Database ORM |
| **PostgreSQL** | 15 | User data storage |
| **Redis** | 7 | Session cache |
| **JWT (jjwt)** | 0.12.5 | Token generation |
| **Lombok** | 1.18.30 | Code generation |
| **SpringDoc** | 2.3.0 | API documentation (Swagger) |

## Files Created (So Far)

```
user-service/
├── pom.xml                                  (Maven config)
├── src/main/
│   ├── java/com/creatorhub/user/
│   │   ├── model/
│   │   │   ├── User.java                    ✅
│   │   │   ├── UserStatus.java              ✅
│   │   │   ├── Role.java                    ✅
│   │   │   ├── Permission.java              ✅
│   │   │   └── RefreshToken.java            ✅
│   │   ├── dto/
│   │   │   ├── RegisterRequest.java         ✅
│   │   │   ├── LoginRequest.java            ✅
│   │   │   ├── AuthResponse.java            ✅
│   │   │   └── RefreshTokenRequest.java     ✅
│   │   ├── repository/
│   │   │   ├── UserRepository.java          ✅
│   │   │   ├── RoleRepository.java          ✅
│   │   │   └── RefreshTokenRepository.java  ✅
│   │   ├── security/
│   │   │   ├── JwtTokenProvider.java        ✅
│   │   │   └── UserPrincipal.java           ✅
│   │   ├── service/
│   │   │   ├── AuthService.java             ⏳ TODO
│   │   │   ├── UserService.java             ⏳ TODO
│   │   │   └── RefreshTokenService.java     ⏳ TODO
│   │   ├── controller/
│   │   │   ├── AuthController.java          ⏳ TODO
│   │   │   └── UserController.java          ⏳ TODO
│   │   ├── config/
│   │   │   └── SecurityConfig.java          ⏳ TODO
│   │   └── UserServiceApplication.java      ⏳ TODO
│   └── resources/
│       └── application.yml                  ✅
├── Dockerfile                               ⏳ TODO
├── docker-compose.yml                       ⏳ TODO
└── README.md                                ⏳ TODO

Total: ~15 files created, ~8 files remaining
```

## API Endpoints (Planned)

### Authentication
- `POST /api/auth/register` - Register new user
- `POST /api/auth/login` - Login with credentials
- `POST /api/auth/refresh` - Refresh access token
- `POST /api/auth/logout` - Logout (revoke tokens)
- `GET /api/auth/verify-email?token=xxx` - Verify email
- `POST /api/auth/forgot-password` - Request password reset
- `POST /api/auth/reset-password` - Reset password with token

### User Management
- `GET /api/users/me` - Get current user profile
- `PUT /api/users/me` - Update current user profile
- `PUT /api/users/me/password` - Change password
- `DELETE /api/users/me` - Delete account (soft delete)

### Admin (ROLE_ADMIN required)
- `GET /api/users` - List all users (paginated)
- `GET /api/users/{id}` - Get user by ID
- `PUT /api/users/{id}/status` - Update user status
- `DELETE /api/users/{id}` - Delete user

## Configuration (application.yml)

- **Server Port**: 8083
- **Context Path**: /api
- **JWT Expiry**: 1 hour (access), 7 days (refresh)
- **Account Lock**: 5 failed attempts, 30-minute duration
- **Token Expiry**: 24 hours (email verification), 1 hour (password reset)

## Next Steps

1. Complete service layer implementation
2. Create REST controllers
3. Configure Spring Security with JWT filter
4. Add Docker support
5. Test all endpoints
6. Deploy alongside other services

---

**Status**: 🚧 ~60% Complete - Core models and security components ready
**Next**: Implement services and controllers
