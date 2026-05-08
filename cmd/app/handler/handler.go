package handler

import "notificationmc/cmd/app/usecase"

type NotificationHandler struct {
	NotificationUsecase usecase.NotificationUsecase
}

func NewNotificationHandler(notificationUsecase usecase.NotificationUsecase) *NotificationHandler {
	return &NotificationHandler{
		NotificationUsecase: notificationUsecase,
	}
}
