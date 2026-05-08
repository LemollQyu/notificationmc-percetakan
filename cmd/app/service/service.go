package service

import (
	"notificationmc/cmd/app/repository"
	"notificationmc/config"
)

type NotificationService struct {
	NotificationRepo repository.NotificationRepository
	ConfigEmail      config.EmailSecret
}

func NewNotificationService(notificationRepo repository.NotificationRepository, cfgEmail config.EmailSecret) *NotificationService {
	return &NotificationService{
		NotificationRepo: notificationRepo,
		ConfigEmail:      cfgEmail,
	}
}
