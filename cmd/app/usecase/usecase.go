package usecase

import "notificationmc/cmd/app/service"

type NotificationUsecase struct {
	NotificationService service.NotificationService
}

func NewNotificationUsecase(
	notificationService service.NotificationService,
) *NotificationUsecase {
	return &NotificationUsecase{
		NotificationService: notificationService,
	}
}
