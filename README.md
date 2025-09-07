# GoChat Server

A production-ready, real-time chat application backend built with Go, featuring WebSocket support, Redis Pub/Sub, PostgreSQL, and comprehensive authentication.

## Features

### Core Functionality
- **Real-time Messaging**: WebSocket-based real-time communication with Redis Pub/Sub for horizontal scaling
- **Multi-room Support**: Direct messages, private rooms, and public rooms with role-based access control
- **User Management**: Complete user registration, authentication, and profile management
- **Message Persistence**: PostgreSQL database with full message history and read receipts
- **File Uploads**: Profile image uploads with AWS S3 integration and background processing

### Security & Authentication
- **JWT Authentication**: Access and refresh token implementation with device management
- **Password Security**: Bcrypt-based password hashing with configurable cost
- **Email Verification**: Resend.com integration for email verification and password reset
- **CORS Protection**: Configurable CORS policies for cross-origin requests
- **Rate Limiting**: Built-in rate limiting for API endpoints

### Architecture
- **Clean Architecture**: Domain-driven design with clear separation of concerns
- **Microservice-ready**: Separate HTTP and WebSocket servers for independent scaling
- **Event-driven**: Redis Pub/Sub for real-time message distribution
- **Background Processing**: Asynchronous image upload processing with Redis queues
- **Database Migrations**: Embedded SQL migrations with golang-migrate

### Technology Stack
- **Backend**: Go 1.24+ with Chi router
- **Database**: PostgreSQL with pgx driver
- **Cache/Messaging**: Redis for presence management and Pub/Sub
- **File Storage**: AWS S3 for profile images
- **Email**: Resend.com for transactional emails
- **Image Processing**: Imaging library for profile image optimization

## Quick Start

### Prerequisites
- Go 1.24 or higher
- PostgreSQL 12+
- Redis 6+
- AWS S3 bucket (for file uploads)
- Resend.com API key (for emails)

### Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/purushothdl/gochat-backend.git
   cd gochat-backend
   ```

2. **Set up environment variables**
   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

3. **Install dependencies**
   ```bash
   go mod download
   ```

4. **Run database migrations**
   ```bash
   make migrate-up
   ```

5. **Build and run the servers**
   ```bash
   # Build all binaries
   make build
   
   # Run HTTP server (port 8080)
   make run
   
   # Run WebSocket server (port 8081)
   make run-websocket
   ```

### Development

For development workflow:
```bash
# One-command setup (migrates + starts server)
make dev-setup

# Or run services separately
make migrate-up
make run
make run-websocket
```

## API Documentation

### Authentication Endpoints
- `POST /api/v1/auth/register` - User registration
- `POST /api/v1/auth/login` - User login
- `POST /api/v1/auth/refresh` - Refresh access token
- `POST /api/v1/auth/logout` - User logout
- `POST /api/v1/auth/forgot-password` - Request password reset
- `POST /api/v1/auth/reset-password` - Reset password

### User Management
- `GET /api/v1/users/me` - Get current user profile
- `PUT /api/v1/users/me` - Update user profile
- `POST /api/v1/users/me/image` - Upload profile image
- `POST /api/v1/users/verify-email` - Verify email address

### Room Management
- `GET /api/v1/rooms` - List user's rooms
- `POST /api/v1/rooms` - Create new room
- `GET /api/v1/rooms/:id` - Get room details
- `POST /api/v1/rooms/:id/join` - Join a room
- `POST /api/v1/rooms/:id/leave` - Leave a room

### Messaging
- `GET /api/v1/rooms/:id/messages` - Get room messages with pagination
- `POST /api/v1/rooms/:id/messages` - Send message
- `POST /api/v1/messages/:id/read` - Mark message as read

### WebSocket Connection
Connect to WebSocket for real-time updates:
```javascript
const ws = new WebSocket('ws://localhost:8081/ws');
```

## Configuration

### Environment Variables

| Category | Variables | Description |
|----------|-----------|-------------|
| **Server** | `PORT`, `ENV` | Server port and environment |
| **Database** | `DATABASE_URL`, `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` | PostgreSQL connection |
| **Redis** | `REDIS_URL`, `REDIS_HOST`, `REDIS_PORT`, `REDIS_PASSWORD` | Redis connection |
| **JWT** | `JWT_SECRET`, `JWT_EXPIRY`, `REFRESH_TOKEN_EXPIRY` | JWT configuration |
| **AWS** | `AWS_REGION`, `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_S3_BUCKET` | AWS S3 configuration |
| **Email** | `RESEND_API_KEY`, `RESEND_FROM_EMAIL`, `RESEND_FROM_NAME` | Email service |
| **Security** | `BCRYPT_COST`, `MAX_DEVICES_PER_USER` | Security settings |
| **Upload** | `UPLOAD_MAX_FILE_SIZE`, `UPLOAD_ALLOWED_TYPES` | File upload limits |

### Database Schema

The application uses the following main entities:
- **Users**: User accounts with profiles and settings
- **Rooms**: Chat rooms (direct, private, public)
- **Room Memberships**: User-room relationships with roles
- **Messages**: Chat messages with read receipts
- **Refresh Tokens**: JWT refresh token management
- **Password Reset Tokens**: Password recovery tokens

## Deployment

### Production Build
```bash
# Build optimized binaries
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/server cmd/server/main.go
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/websocket cmd/websocket/main.go
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/migrate cmd/migrate/main.go
```

### Database Migration in Production
```bash
# Run migrations in production
make deploy-db
```

## Development

### Project Structure
```
gochat-backend/
├── cmd/                    # Application entry points
│   ├── server/            # HTTP server
│   ├── websocket/         # WebSocket server
│   └── migrate/           # Database migrations
├── internal/              # Private application code
│   ├── config/            # Configuration management
│   ├── container/         # Dependency injection
│   ├── database/          # Database connection
│   ├── domain/            # Business logic
│   ├── infrastructure/    # External services
│   ├── shared/            # Shared utilities
│   ├── transport/         # HTTP/WebSocket handlers
│   └── websocket/         # WebSocket implementation
├── pkg/                   # Public library code
└── tests/                 # Test files
```

### Running Tests
```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific test package
go test ./internal/domain/user/
```

### Code Quality
```bash
# Format code
go fmt ./...

# Lint code
golangci-lint run

# Check for security issues
gosec ./...
```

## Changelog

### Recent Updates
- **Redis Pub/Sub Integration**: Real-time message distribution across multiple server instances
- **Enhanced Authentication**: Device ID management and improved session handling  
- **Image Upload System**: AWS S3 integration with background processing
- **WebSocket Presence**: Real-time user presence tracking
- **Database Migrations**: Embedded SQL migrations with version control
