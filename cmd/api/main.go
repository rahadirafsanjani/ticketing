package main

import (
	"fmt"
	"log"

	"go-ticketing/config"
	"go-ticketing/internal/adapter/controller"
	"go-ticketing/internal/adapter/repository"
	"go-ticketing/internal/application/usecase"
	"go-ticketing/internal/infrastructure/database"
	ws "go-ticketing/internal/infrastructure/websocket"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.NewConnection(database.Config{
		Host:     cfg.Database.Host,
		Port:     cfg.Database.Port,
		User:     cfg.Database.User,
		Password: cfg.Database.Password,
		DBName:   cfg.Database.DBName,
		SSLMode:  cfg.Database.SSLMode,
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migrations
	if err := database.Migrate(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	notificationRepo := repository.NewNotificationRepository(db)

	// Initialize usecases
	userUsecase := usecase.NewUserUsecase(userRepo)
	notificationUsecase := usecase.NewNotificationUsecase(notificationRepo)

	// Initialize WebSocket hub
	wsHub := ws.NewHub()
	go wsHub.Run()

	// Initialize controllers
	userController := controller.NewUserController(userUsecase)
	notificationController := controller.NewNotificationController(notificationUsecase, wsHub)

	// Initialize WebSocket handler
	wsHandler := ws.NewHandler(wsHub)

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		AppName:      "Go Ticketing API",
		ErrorHandler: customErrorHandler,
	})

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "go-ticketing-api",
		})
	})

	// API routes
	api := app.Group("/api/v1")

	// User routes
	users := api.Group("/users")
	users.Post("/", userController.CreateUser)
	users.Get("/", userController.ListUsers)
	users.Get("/:id", userController.GetUser)
	users.Put("/:id", userController.UpdateUser)
	users.Delete("/:id", userController.DeleteUser)

	// Notification routes
	notifications := api.Group("/notifications")
	notifications.Post("/", notificationController.CreateNotification)
	notifications.Get("/:id", notificationController.GetNotification)
	notifications.Get("/user/:userId", notificationController.GetUserNotifications)
	notifications.Get("/user/:userId/unread-count", notificationController.GetUnreadCount)
	notifications.Patch("/:id/read", notificationController.MarkAsRead)
	notifications.Delete("/:id", notificationController.DeleteNotification)

	// WebSocket route
	app.Use("/ws", ws.UpgradeMiddleware())
	app.Get("/ws", websocket.New(wsHandler.HandleConnection))

	// Start server
	addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Printf("Starting server on %s", addr)
	if err := app.Listen(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// customErrorHandler handles errors globally
func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}

	return c.Status(code).JSON(fiber.Map{
		"error": err.Error(),
	})
}
