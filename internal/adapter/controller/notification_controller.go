package controller

import (
	"go-ticketing/internal/application/usecase"
	"go-ticketing/internal/domain/entity"
	"go-ticketing/internal/infrastructure/websocket"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// NotificationController handles notification HTTP requests
type NotificationController struct {
	notificationUsecase *usecase.NotificationUsecase
	wsHub               *websocket.Hub
}

// NewNotificationController creates a new notification controller
func NewNotificationController(
	notificationUsecase *usecase.NotificationUsecase,
	wsHub *websocket.Hub,
) *NotificationController {
	return &NotificationController{
		notificationUsecase: notificationUsecase,
		wsHub:               wsHub,
	}
}

type CreateNotificationRequest struct {
	UserID  string `json:"user_id" validate:"required,uuid"`
	Type    string `json:"type" validate:"required,oneof=info warning error success"`
	Title   string `json:"title" validate:"required"`
	Message string `json:"message" validate:"required"`
}

// CreateNotification creates a new notification
func (c *NotificationController) CreateNotification(ctx *fiber.Ctx) error {
	var req CreateNotificationRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid user ID",
		})
	}

	notification, err := c.notificationUsecase.CreateNotification(
		ctx.Context(),
		userID,
		entity.NotificationType(req.Type),
		req.Title,
		req.Message,
	)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Send notification via WebSocket
	c.wsHub.BroadcastToUser(userID.String(), notification)

	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{
		"data": notification,
	})
}

// GetNotification retrieves a notification by ID
func (c *NotificationController) GetNotification(ctx *fiber.Ctx) error {
	idParam := ctx.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid notification ID",
		})
	}

	notification, err := c.notificationUsecase.GetNotificationByID(ctx.Context(), id)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Notification not found",
		})
	}

	return ctx.JSON(fiber.Map{
		"data": notification,
	})
}

// GetUserNotifications retrieves notifications for a user
func (c *NotificationController) GetUserNotifications(ctx *fiber.Ctx) error {
	userIDParam := ctx.Params("userId")
	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid user ID",
		})
	}

	limit := ctx.QueryInt("limit", 10)
	offset := ctx.QueryInt("offset", 0)

	notifications, err := c.notificationUsecase.GetUserNotifications(ctx.Context(), userID, limit, offset)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return ctx.JSON(fiber.Map{
		"data": notifications,
	})
}

// MarkAsRead marks a notification as read
func (c *NotificationController) MarkAsRead(ctx *fiber.Ctx) error {
	idParam := ctx.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid notification ID",
		})
	}

	if err := c.notificationUsecase.MarkNotificationAsRead(ctx.Context(), id); err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return ctx.JSON(fiber.Map{
		"message": "Notification marked as read",
	})
}

// DeleteNotification deletes a notification
func (c *NotificationController) DeleteNotification(ctx *fiber.Ctx) error {
	idParam := ctx.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid notification ID",
		})
	}

	if err := c.notificationUsecase.DeleteNotification(ctx.Context(), id); err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return ctx.Status(fiber.StatusNoContent).Send(nil)
}

// GetUnreadCount returns the count of unread notifications
func (c *NotificationController) GetUnreadCount(ctx *fiber.Ctx) error {
	userIDParam := ctx.Params("userId")
	userID, err := uuid.Parse(userIDParam)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid user ID",
		})
	}

	count, err := c.notificationUsecase.GetUnreadCount(ctx.Context(), userID)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return ctx.JSON(fiber.Map{
		"data": fiber.Map{
			"count": count,
		},
	})
}
