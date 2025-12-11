package repository

import (
	"context"

	"go-ticketing/internal/domain/entity"

	"github.com/google/uuid"
)

// INotificationRepository defines the interface for notification repository
type INotificationRepository interface {
	Create(ctx context.Context, notification *entity.Notification) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Notification, error)
	FindByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entity.Notification, error)
	MarkAsRead(ctx context.Context, id uuid.UUID) error
	Delete(ctx context.Context, id uuid.UUID) error
	CountUnreadByUserID(ctx context.Context, userID uuid.UUID) (int64, error)
}
