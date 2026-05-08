package service

import (
	"context"
	"net/smtp"

	"notificationmc/infrastructure/log"
	"notificationmc/models"

	"github.com/sirupsen/logrus"
)

func (s *NotificationService) CreateNotification(
	ctx context.Context,
	param models.Notification,
) (int64, error) {

	id, err := s.NotificationRepo.InsertNotification(ctx, param)
	if err != nil {
		log.Logger.Error("NotificationService: s.NotificationRepo.InsertNotification", err.Error())
		return 0, err
	}

	return id, nil
}

func (s *NotificationService) GetNotificationsByUserID(
	ctx context.Context,
	userID int64,
	limit int,
	offset int,
) ([]*models.Notification, error) {

	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	data, err := s.NotificationRepo.GetNotificationsByUserID(ctx, userID, limit, offset)
	if err != nil {
		log.Logger.Error("NotificationService: s.NotificationRepo.GetNotificationsByUserID", err.Error())
		return nil, err
	}

	return data, nil
}

func (s *NotificationService) GetNotificationByID(
	ctx context.Context,
	id int64,
) (*models.Notification, error) {

	data, err := s.NotificationRepo.GetNotificationByID(ctx, id)
	if err != nil {
		log.Logger.Error("NotificationService: s.NotificationRepo.GetNotificationByID", err.Error())
		return nil, err
	}

	return data, nil
}

func (s *NotificationService) SendEmail(ctx context.Context, req models.EmailParameter) error {
	from := s.ConfigEmail.EmailHost
	password := s.ConfigEmail.EmailSecret
	smtpHost := s.ConfigEmail.SmtpHost
	smtpPort := s.ConfigEmail.SmtpPort

	msg := []byte("From: " + from + "\r\n" +
		"To: " + req.To + "\r\n" +
		"Subject: " + req.Subject + "\r\n" +
		"Content-Type: text/html; charset=UTF-8\r\n\r\n" +
		req.Body,
	)

	auth := smtp.PlainAuth("", from, password, smtpHost)

	err := smtp.SendMail(smtpHost+":"+smtpPort, auth, from, []string{req.To}, msg)
	if err != nil {
		log.Logger.WithFields(logrus.Fields{
			"email_to": req.To,
			"service":  "SendEmail",
		}).Error("failed to send email: ", err)
		return err
	}

	return nil
}
