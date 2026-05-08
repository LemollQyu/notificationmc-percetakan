package repository

import (
	"gorm.io/gorm"
)

type NotificationRepository struct {
	Database *gorm.DB
}

func NewNotificationRepository(db *gorm.DB) *NotificationRepository {
	return &NotificationRepository{
		Database: db,
	}
}
