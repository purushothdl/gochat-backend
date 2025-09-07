# GoChat Server - Project Documentation

## Project Overview

**GoChat Server** is a production-ready, real-time chat application backend built with Go, featuring WebSocket support, Redis Pub/Sub, PostgreSQL, and comprehensive authentication.

**Status**: Portfolio Project - Active Development  
**Architecture**: Clean Architecture with DDD principles  
**Current Version**: 1.0.0-dev  

## Key Features

### Core Functionality
- ✅ Real-time Messaging (WebSocket + Redis Pub/Sub)
- ✅ Multi-room Support (Direct, Private, Public)
- ✅ User Management & Authentication
- ✅ Message Persistence (PostgreSQL)
- ✅ File Uploads (AWS S3 + Background Processing)

### Security (Current State)
- ✅ JWT Authentication (Access + Refresh tokens)
- ✅ Bcrypt Password Hashing (Cost 12)
- ✅ Input Validation (go-playground/validator)
- ✅ CORS Protection
- ✅ Rate Limiting (Redis-based, configurable limits)
  - **Auth Endpoints**: 5 requests/minute
  - **Password Reset**: 3 requests/minute
  - **GET Requests**: 100 requests/minute  
  - **POST/PUT/DELETE**: 50 requests/minute
  - **Default**: 200 requests/minute
- ✅ Security Headers (CSP, HSTS, X-Frame-Options, etc.)
- ✅ Secure WebSocket Origin Check
- ✅ Environment-based Security Configuration
- ❌ Token Revocation (PENDING)
- ❌ Account Lockout (PENDING)

## Technology Stack

- **Backend**: Go 1.24+ with Chi router
- **Database**: PostgreSQL with pgx driver
- **Cache/Messaging**: Redis for presence & Pub/Sub
- **File Storage**: AWS S3 for profile images
- **Email**: Resend.com for transactional emails
- **Image Processing**: Imaging library for optimization

## Sprint 1: Security Hardening

### 🎯 Sprint Goals
- [x] Implement rate limiting for all endpoints
- [x] Add security headers middleware
- [x] Generate secure JWT secret
- [x] Fix WebSocket origin check
- [x] Create project documentation
- [ ] Set up basic testing infrastructure

### 📋 Current Sprint Tasks

#### ✅ COMPLETED
- [x] Create project documentation file
- [x] Implement rate limiting middleware (Redis-based)
- [x] Generate secure JWT secret (256-bit hex)
- [x] Add security headers middleware (CSP, HSTS, etc.)
- [x] Fix WebSocket origin check with configurable origins
- [x] Add environment-specific security configurations

#### PENDING
- [ ] Create basic test structure
- [ ] Write unit tests for security middleware
- [ ] Add integration tests for rate limiting

## Decisions Log

### Architecture Decisions
- **Clean Architecture**: Chosen for maintainability and testability
- **Domain-Driven Design**: Separate domains for auth, users, messages, rooms
- **Dependency Injection**: Manual DI container for explicit dependency management
- **Separate WebSocket Server**: Independent scaling for real-time features

### Technology Decisions
- **Chi Router**: Lightweight and fast HTTP router
- **pgx**: Modern PostgreSQL driver with connection pooling
- **Redis Pub/Sub**: Horizontal scaling for real-time messaging
- **JWT with Device Management**: Enhanced security with device tracking
- **AWS S3**: Scalable file storage with background processing

### Security Decisions
- **Bcrypt with Cost 12**: Strong password hashing
- **SHA-256 for Refresh Tokens**: Secure token storage
- **Environment-based Configuration**: No hardcoded secrets
- **Rate Limiting**: Redis-based for distributed environments

## Configuration

### Environment Variables
```bash
# Server
PORT=8080
ENV=development

# Database
DATABASE_URL=postgresql://user:password@localhost:5432/gochat

# Redis
REDIS_URL=redis://localhost:6379

# JWT (NEW - Secure)
JWT_SECRET=your-generated-secure-secret-here
JWT_EXPIRY=15m
REFRESH_TOKEN_EXPIRY=168h

# AWS
AWS_REGION=us-east-1
AWS_ACCESS_KEY_ID=your-access-key
AWS_SECRET_ACCESS_KEY=your-secret-key
AWS_S3_BUCKET=your-bucket-name

# Email
RESEND_API_KEY=your-resend-api-key
RESEND_FROM_EMAIL=noreply@yourdomain.com

# Security
BCRYPT_COST=12
MAX_DEVICES_PER_USER=5
RATE_LIMIT_ENABLED=true
WEBSOCKET_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:5173,ws://localhost:8081

# Upload
UPLOAD_MAX_FILE_SIZE=5242880
UPLOAD_ALLOWED_TYPES=jpeg,jpg,png,webp,gif
```

## Security Considerations

### Current Security Status
- **Authentication**: ✅ Implemented (JWT + Device Management)
- **Password Security**: ✅ Implemented (Bcrypt cost 12)
- **Input Validation**: ✅ Implemented (go-playground/validator)
- **Rate Limiting**: ✅ Implemented (Redis-based, configurable)
- **Security Headers**: ✅ Implemented (CSP, HSTS, X-Frame-Options)
- **Token Revocation**: ❌ MISSING (High Priority)
- **WebSocket Security**: ✅ Implemented (Configurable origin check)
- **Environment-based Config**: ✅ Implemented

### Production Security Requirements
- [x] Rate limiting on all authentication endpoints
- [x] Security headers (CSP, HSTS, X-Frame-Options)
- [ ] HTTPS enforcement
- [ ] Token revocation mechanism
- [ ] Account lockout after failed attempts
- [ ] IP-based blocking for suspicious activity
- [ ] Audit logging for security events

## Deployment Notes

### Development Setup
```bash
# One-command setup
make dev-setup

# Manual setup
make migrate-up
make run
make run-websocket
```

### Production Build
```bash
# Build optimized binaries
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/server cmd/server/main.go
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/websocket cmd/websocket/main.go
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/migrate cmd/migrate/main.go
```

### Production Deployment
- [ ] Set up reverse proxy (Nginx/Caddy)
- [ ] Configure SSL certificates
- [ ] Set up monitoring and logging
- [ ] Configure health checks
- [ ] Set up backup strategy
- [ ] Implement CI/CD pipeline

## Testing Strategy

### Current Status
- **Test Coverage**: 0% (No tests yet)
- **Test Framework**: TBD (testing package)
- **Integration Tests**: TBD
- **E2E Tests**: TBD

### Testing Plan
- [ ] Unit tests for domain services
- [ ] Integration tests for repositories
- [ ] HTTP endpoint tests
- [ ] WebSocket connection tests
- [ ] Load testing for concurrent users
- [ ] Security testing (penetration testing)

## Performance Considerations

### Current Optimizations
- ✅ Database connection pooling
- ✅ Redis Pub/Sub for horizontal scaling
- ✅ Background job processing
- ✅ Image upload optimization

### Future Optimizations
- [ ] Database query optimization
- [ ] Caching strategy for frequently accessed data
- [ ] Message compression for WebSocket
- [ ] CDN for static assets
- [ ] Database read replicas

## Monitoring & Observability

### Current Status
- ✅ Structured logging (slog)
- ✅ Health check endpoints
- ❌ Metrics collection
- ❌ Error tracking
- ❌ Performance monitoring

### Planned Additions
- [ ] Prometheus metrics
- [ ] Grafana dashboards
- [ ] Error tracking (Sentry)
- [ ] Distributed tracing
- [ ] Log aggregation

## Known Issues & Technical Debt

### High Priority
- [ ] No test coverage (0% - Critical)
- [ ] Token revocation mechanism missing
- [ ] Account lockout not implemented
- [ ] No audit logging for security events

### Medium Priority
- [ ] Error handling consistency
- [ ] Database query optimization
- [ ] Configuration validation
- [ ] Documentation gaps (API reference, architecture diagrams)

### Low Priority
- [ ] Code duplication in some handlers
- [ ] Large dependency injection container
- [ ] Missing API versioning strategy
- [ ] Performance monitoring not implemented

## Future Enhancements

### Short Term (Next Sprint)
- [x] Implement rate limiting ✅
- [x] Add security headers ✅
- [ ] Create comprehensive test suite (IN PROGRESS)
- [ ] Add API documentation (Swagger)

### Medium Term (Next Month)
- [ ] Push notifications
- [ ] Message reactions
- [ ] Typing indicators
- [ ] Message threading

### Long Term (Next Quarter)
- [ ] Video/Audio calling
- [ ] Screen sharing
- [ ] File sharing beyond images
- [ ] End-to-end encryption

## Contributing

### Development Workflow
1. Create feature branch from `main`
2. Implement changes with tests
3. Run linting and formatting
4. Submit pull request for review
5. Merge after approval

### Code Quality Standards
- Follow Go formatting standards (`go fmt`)
- Use conventional commits
- Write comprehensive tests
- Document public APIs
- Follow security best practices

### Branch Naming
- `feature/feature-name`
- `bugfix/bug-description`
- `hotfix/critical-fix`
- `docs/documentation-update`

## Contact Information

**Developer**: [Your Name]  
**Email**: [your.email@example.com]  
**GitHub**: [your-github-username]  
**Portfolio**: [your-portfolio-url]

## License

This project is licensed under the MIT License - see the LICENSE file for details.

---

**Last Updated**: September 7, 2025  
**Sprint 1 Status**: ✅ COMPLETED (Security Hardening)
**Sprint 2 Status**: 🔄 PLANNING (Testing Infrastructure)

## Sprint 2: Testing Infrastructure

### 🎯 Sprint Goals
- [ ] Achieve 70%+ test coverage across all domains
- [ ] Implement comprehensive unit tests for security middleware
- [ ] Add integration tests for all domain services
- [ ] Set up load testing framework for performance validation
- [ ] Add security-specific test suite

### 📋 Sprint Tasks

#### 🔴 CRITICAL - Unit Tests
- [ ] Test rate limiting middleware (Redis-based)
- [ ] Test security headers middleware (CSP, HSTS, etc.)
- [ ] Test authentication service (JWT, device management)
- [ ] Test user domain validation and business logic
- [ ] Test message service and room management
- [ ] Test WebSocket handler and connection management

#### 🟡 HIGH PRIORITY - Integration Tests
- [ ] Test database repositories (PostgreSQL operations)
- [ ] Test Redis operations (Pub/Sub, presence, rate limiting)
- [ ] Test AWS S3 integration (file upload/download)
- [ ] Test email service integration
- [ ] Test cross-domain interactions

#### 🟢 MEDIUM PRIORITY - Load & E2E Tests
- [ ] Rate limiting performance under load
- [ ] WebSocket concurrent connection testing
- [ ] Database query performance optimization
- [ ] API endpoint scalability testing
- [ ] End-to-end user workflow testing

### 📊 Testing Success Criteria
- **Unit Test Coverage**: 80%+ for domain services
- **Integration Test Coverage**: 70%+ for infrastructure components  
- **Load Testing**: Handle 1000+ concurrent users
- **Security Tests**: All OWASP Top 10 vulnerabilities covered