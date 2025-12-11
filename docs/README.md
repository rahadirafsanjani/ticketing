# Go Ticketing - Fiber & GORM Boilerplate

A clean and scalable Go REST API boilerplate built with **Fiber**, **GORM**, and **PostgreSQL**, featuring real-time notifications via WebSocket. This project follows **Clean Architecture** principles inspired by Domain-Driven Design.

## 🚀 Features

- ✅ **Clean Architecture** - Domain, Application, Adapter, and Infrastructure layers
- ✅ **Go Fiber** - Fast and efficient web framework
- ✅ **GORM** - Feature-rich ORM for database operations
- ✅ **PostgreSQL** - Reliable and powerful database
- ✅ **WebSocket** - Real-time notifications support
- ✅ **Docker & Docker Compose** - Easy deployment and development
- ✅ **Dependency Injection** - Manual DI following best practices
- ✅ **RESTful API** - Standard REST endpoints
- ✅ **Environment Configuration** - Flexible configuration management

## 📁 Project Structure

```
go-ticketing/
├── cmd/
│   └── api/
│       └── main.go                 # Application entry point
├── internal/
│   ├── domain/                     # Domain Layer (Entities & Interfaces)
│   │   ├── entity/
│   │   │   ├── user.go
│   │   │   └── notification.go
│   │   └── repository/
│   │       ├── user_repository.go
│   │       └── notification_repository.go
│   ├── application/                # Application Layer (Use Cases)
│   │   └── usecase/
│   │       ├── user_usecase.go
│   │       └── notification_usecase.go
│   ├── adapter/                    # Adapter Layer (Controllers & Repositories)
│   │   ├── controller/
│   │   │   ├── user_controller.go
│   │   │   └── notification_controller.go
│   │   └── repository/
│   │       ├── user_repository_impl.go
│   │       └── notification_repository_impl.go
│   └── infrastructure/             # Infrastructure Layer (DB, WebSocket)
│       ├── database/
│       │   └── postgres.go
│       └── websocket/
│           ├── hub.go
│           └── handler.go
├── config/
│   └── config.go                   # Configuration management
├── build/
│   └── init.sql                    # Database initialization script
├── docker compose.yml              # Docker Compose configuration
├── Dockerfile                      # Docker image configuration
├── Makefile                        # Build and development commands
├── .env.example                    # Example environment variables
├── .gitignore
└── README.md
```

## 🏗️ Architecture

This project follows **Clean Architecture** principles with four main layers:

### 🟡 Domain Layer (Inner Circle)
- **Entities**: Core business objects (`User`, `Notification`)
- **Repository Interfaces**: Abstract data access patterns
- **Business Rules**: Domain logic and validations

### 🔴 Application Layer
- **Use Cases**: Business logic orchestration
- **Service Interfaces**: Application service contracts

### 🟢 Adapter Layer
- **Controllers**: HTTP request handlers
- **Repository Implementations**: Data access implementations
- **DTOs**: Data transfer objects

### 🔵 Infrastructure Layer (Outer Circle)
- **Database**: PostgreSQL connection and migrations
- **WebSocket**: Real-time communication hub
- **External Services**: Third-party integrations

## 🛠️ Prerequisites

- Go 1.21 or higher
- Docker and Docker Compose
- PostgreSQL (if running without Docker)
- Make (optional, for convenience commands)

## 🚦 Getting Started

### 1. Clone the Repository

```bash
cd /path/to/your/workspace
git clone <your-repo-url>
cd go-ticketing
```

### 2. Setup Environment Variables

```bash
cp .env.example .env
```

Edit `.env` with your configuration:

```env
SERVER_PORT=3000
SERVER_HOST=0.0.0.0

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=go_ticketing
DB_SSLMODE=disable
```

### 3. Run with Docker Compose (Recommended)

```bash
# Start all services
docker compose up -d

# View logs
docker compose logs -f

# Stop services
docker compose down
```

### 4. Run Locally (Without Docker)

```bash
# Install dependencies
go mod download

# Start PostgreSQL (make sure it's running)

# Run migrations and start server
go run ./cmd/api/main.go
```

### 5. Using Makefile Commands

```bash
# View all available commands
make help

# Setup project
make setup

# Run application
make run

# Build binary
make build

# Run tests
make test

# Start with Docker
make docker up
```

## 📡 API Endpoints

### Health Check
```
GET /health
```

### User Endpoints
```
POST   /api/v1/users              # Create a new user
GET    /api/v1/users              # List all users
GET    /api/v1/users/:id          # Get user by ID
PUT    /api/v1/users/:id          # Update user
DELETE /api/v1/users/:id          # Delete user
```

### Notification Endpoints
```
POST   /api/v1/notifications                    # Create notification
GET    /api/v1/notifications/:id                # Get notification by ID
GET    /api/v1/notifications/user/:userId       # Get user notifications
GET    /api/v1/notifications/user/:userId/unread-count # Get unread count
PATCH  /api/v1/notifications/:id/read           # Mark as read
DELETE /api/v1/notifications/:id                # Delete notification
```

### WebSocket
```
WS /ws?userId=<user-uuid>          # WebSocket connection for real-time notifications
```

## 📝 Example Usage

### Create a User
```bash
curl -X POST http://localhost:3000/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "name": "John Doe",
    "password": "securepassword123"
  }'
```

### Create a Notification
```bash
curl -X POST http://localhost:3000/api/v1/notifications \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "type": "info",
    "title": "Welcome",
    "message": "Welcome to Go Ticketing!"
  }'
```

### WebSocket Connection (JavaScript)
```javascript
const userId = "550e8400-e29b-41d4-a716-446655440000";
const ws = new WebSocket(`ws://localhost:3000/ws?userId=${userId}`);

ws.onmessage = (event) => {
  const notification = JSON.parse(event.data);
  console.log("New notification:", notification);
};
```

## 🧪 Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -v -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## 🐳 Docker

### Build Image
```bash
docker build -t go-ticketing-api:latest .
```

### Run with Docker Compose
```bash
docker compose up -d
```

## 📚 Clean Architecture Benefits

1. **Independence**: Business logic doesn't depend on frameworks or external tools
2. **Testability**: Core business logic can be tested without UI, database, or external services
3. **Maintainability**: Clear separation of concerns makes the codebase easier to understand
4. **Flexibility**: Easy to swap implementations (e.g., different databases)

## 🔄 Dependency Injection Flow

```
Controller → UseCase → Repository Interface → Repository Implementation → Database
```

Example:
```go
// 1. Define interface in domain layer
type IUserRepository interface {
    Create(ctx context.Context, user *entity.User) error
}

// 2. Use interface in usecase
func NewUserUsecase(userRepo repository.IUserRepository) *UserUsecase {
    return &UserUsecase{userRepo: userRepo}
}

// 3. Implement in adapter layer
type UserRepository struct {
    db *gorm.DB
}

// 4. Inject in main.go
userRepo := repository.NewUserRepository(db)
userUsecase := usecase.NewUserUsecase(userRepo)
userController := controller.NewUserController(userUsecase)
```

## 🛠️ Development

### Hot Reload (with Air)
```bash
# Install Air
go install github.com/cosmtrek/air@latest

# Run with hot reload
air
```

### Code Formatting
```bash
make fmt
```

### Linting
```bash
make lint
```

## 📦 Dependencies

- [Fiber](https://github.com/gofiber/fiber) - Web framework
- [GORM](https://gorm.io) - ORM library
- [PostgreSQL Driver](https://github.com/jackc/pgx) - PostgreSQL driver
- [WebSocket](https://github.com/gofiber/contrib/websocket) - WebSocket support
- [UUID](https://github.com/google/uuid) - UUID generation
- [godotenv](https://github.com/joho/godotenv) - Environment variables

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📄 License

This project is open-source and available under the MIT License.

## 👤 Author

Created with ❤️ for the Go community

## 🙏 Acknowledgments

- Inspired by [goilerplate](https://github.com/resotto/goilerplate)
- Clean Architecture by Robert C. Martin
- Domain-Driven Design principles

## 📞 Support

For issues and questions, please open an issue on GitHub.

---

Happy Coding! 🚀
