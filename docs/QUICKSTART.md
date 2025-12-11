# Quick Start Guide

## ✅ All Issues Fixed & Tested!

The boilerplate is now fully working with all issues resolved:

1. ✅ Package naming conflicts resolved
2. ✅ Corrupted files recreated  
3. ✅ UUID generation fixed (GORM BeforeCreate hooks)
4. ✅ Docker build successful
5. ✅ PostgreSQL running on port 5433 (to avoid conflicts)
6. ✅ API running on port 3000
7. ✅ **All endpoints tested and working perfectly**

## 🚀 Running the Application

### Option 1: With Docker (Recommended)

```bash
# Start all services
docker compose up -d

# Check status
docker compose ps

# View logs
docker compose logs -f

# Stop services
docker compose down
```

### Option 2: Without Docker

```bash
# Ensure PostgreSQL is running
# Update .env with your database credentials

# Run the application
go run ./cmd/api/main.go
```

## 🧪 Test the API

### Health Check
```bash
curl http://localhost:3000/health
```

Expected response:
```json
{
  "service": "go-ticketing-api",
  "status": "ok"
}
```

### Create a User
```bash
curl -X POST http://localhost:3000/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "name": "Test User",
    "password": "password123"
  }'
```

### List Users
```bash
curl http://localhost:3000/api/v1/users
```

### Create a Notification
```bash
# Replace USER_ID with actual user ID from previous response
curl -X POST http://localhost:3000/api/v1/notifications \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "YOUR_USER_ID_HERE",
    "type": "info",
    "title": "Test Notification",
    "message": "This is a test notification"
  }'
```

## 🔌 Test WebSocket

1. Open `test-websocket.html` in your browser
2. Enter a user ID (you can use one from the users API)
3. Click "Connect"
4. Create notifications via API to see them appear in real-time

## 📊 Current Status

- ✅ API Server: Running on port 3000
- ✅ PostgreSQL: Running on port 5433
- ✅ WebSocket: Available at ws://localhost:3000/ws
- ✅ Database Migrations: Auto-applied
- ✅ Clean Architecture: Fully implemented

## 🛠️ Development Commands

```bash
# Build the application
make build

# Run tests
make test

# Format code
make fmt

# Run linter
make lint

# View all commands
make help
```

## 📁 Important Files

- `cmd/api/main.go` - Application entry point
- `.env` - Environment configuration
- `docker-compose.yml` - Docker services configuration
- `Makefile` - Build and development commands
- `test-websocket.html` - WebSocket testing interface

## 🐛 Issues Resolved

1. **Package naming conflict** - Fixed duplicate package declarations
2. **Corrupted files** - Recreated notification_controller.go, user_controller.go, handler.go, and repository files
3. **Port conflict** - Changed PostgreSQL port from 5432 to 5433
4. **WebSocket import conflict** - Used alias for internal websocket package
5. **Docker build errors** - All syntax errors resolved

## 🧪 Run Automated Tests

A comprehensive test script is included to verify all endpoints:

```bash
./test-api.sh
```

This script tests:
- ✅ Health check endpoint
- ✅ User CRUD operations (Create, Read, Update, Delete)
- ✅ Notification creation with all types (info, success, warning, error)
- ✅ Notification retrieval by user
- ✅ Unread notification count
- ✅ Mark notifications as read
- ✅ List all users and notifications

## 🎉 You're Ready to Go!

The boilerplate is **fully functional, tested, and ready** for development. All layers of Clean Architecture are properly implemented:

- 🟡 **Domain Layer** - Entities with UUID support and repository interfaces
- 🔴 **Application Layer** - Use cases and business logic with password hashing
- 🟢 **Adapter Layer** - REST controllers and GORM repository implementations
- 🔵 **Infrastructure Layer** - PostgreSQL database and WebSocket real-time support

### ✨ Verified Features:
- ✅ UUID auto-generation for all entities
- ✅ Password hashing with bcrypt
- ✅ Database migrations auto-applied
- ✅ Real-time WebSocket notifications
- ✅ Clean Architecture principles
- ✅ Dependency injection
- ✅ Docker containerization
- ✅ RESTful API best practices

Happy coding! 🚀
