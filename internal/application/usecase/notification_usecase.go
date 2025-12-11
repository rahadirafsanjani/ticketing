package usecase

import (
	"context"

	"go-ticketing/internal/domain/entity"
	"go-ticketing/internal/domain/repository"

	"github.com/google/uuid"
)

// NotificationUsecase handles notification business logic
type NotificationUsecase struct {
	notificationRepo repository.INotificationRepository
}

// NewNotificationUsecase creates a new notification usecase
func NewNotificationUsecase(notificationRepo repository.INotificationRepository) *NotificationUsecase {
	return &NotificationUsecase{
		notificationRepo: notificationRepo,
	}
}

// CreateNotification creates a new notification
func (uc *NotificationUsecase) CreateNotification(
	ctx context.Context,
	userID uuid.UUID,
	notifType entity.NotificationType,
	title, message string,
) (*entity.Notification, error) {
	notification := &entity.Notification{
		UserID:  userID,
		Type:    notifType,
		Title:   title,
		Message: message,
		IsRead:  false,
	}

	if err := uc.notificationRepo.Create(ctx, notification); err != nil {
		return nil, err
	}

	return notification, nil
}

// GetNotificationByID retrieves a notification by ID
func (uc *NotificationUsecase) GetNotificationByID(ctx context.Context, id uuid.UUID) (*entity.Notification, error) {
	return uc.notificationRepo.FindByID(ctx, id)
}

// GetUserNotifications retrieves notifications for a user
func (uc *NotificationUsecase) GetUserNotifications(
	ctx context.Context,
	userID uuid.UUID,
	limit, offset int,
) ([]*entity.Notification, error) {
	return uc.notificationRepo.FindByUserID(ctx, userID, limit, offset)
}

// MarkNotificationAsRead marks a notification as read
func (uc *NotificationUsecase) MarkNotificationAsRead(ctx context.Context, id uuid.UUID) error {
	return uc.notificationRepo.MarkAsRead(ctx, id)
}

// DeleteNotification deletes a notification
func (uc *NotificationUsecase) DeleteNotification(ctx context.Context, id uuid.UUID) error {
	return uc.notificationRepo.Delete(ctx, id)
}

// GetUnreadCount returns the count of unread notifications for a user
func (uc *NotificationUsecase) GetUnreadCount(ctx context.Context, userID uuid.UUID) (int64, error) {
	return uc.notificationRepo.CountUnreadByUserID(ctx, userID)
}
