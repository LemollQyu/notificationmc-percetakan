package repository

import (
	"context"
	"errors"

	"notificationmc/models"

	"gorm.io/gorm"
)

func (r *NotificationRepository) InsertNotification(
	ctx context.Context,
	param models.Notification,
) (int64, error) {

	err := r.Database.WithContext(ctx).
		Table("notifications").
		Create(&param).Error

	if err != nil {
		return 0, err
	}

	return param.ID, nil
}

func (r *NotificationRepository) GetNotificationsByUserID(
	ctx context.Context,
	userID int64,
	limit int,
	offset int,
) ([]*models.Notification, error) {

	var notifications []*models.Notification

	err := r.Database.WithContext(ctx).
		Model(&models.Notification{}).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&notifications).Error

	if err != nil {
		return nil, err
	}

	return notifications, nil
}

func (r *NotificationRepository) GetNotificationByID(
	ctx context.Context,
	id int64,
) (*models.Notification, error) {

	var notification models.Notification

	err := r.Database.WithContext(ctx).
		Table("notifications").
		Where("id = ?", id).
		First(&notification).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &notification, nil
}
