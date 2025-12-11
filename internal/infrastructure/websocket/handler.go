package websocket

import (
	"log"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
)

// Handler handles WebSocket connections
type Handler struct {
	Hub *Hub
}

// NewHandler creates a new WebSocket handler
func NewHandler(hub *Hub) *Handler {
	return &Handler{
		Hub: hub,
	}
}

// HandleConnection handles a new WebSocket connection
func (h *Handler) HandleConnection(c *websocket.Conn) {
	// Get user ID from query parameter
	userID := c.Query("userId")
	if userID == "" {
		log.Println("Missing userId in WebSocket connection")
		c.Close()
		return
	}

	client := &Client{
		Hub:    h.Hub,
		Conn:   c,
		Send:   make(chan []byte, 256),
		UserID: userID,
	}

	client.Hub.Register <- client

	// Start goroutines for reading and writing
	go client.WritePump()
	client.ReadPump()
}

// UpgradeMiddleware checks if the request is a WebSocket upgrade request
func UpgradeMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	}
}
