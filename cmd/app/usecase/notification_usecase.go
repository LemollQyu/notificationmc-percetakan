package usecase

import (
	"context"
	"errors"
	"time"

	"notificationmc/helper/template"
	"notificationmc/infrastructure/log"
	"notificationmc/models"
)

func (uc *NotificationUsecase) CreateNotification(ctx context.Context, param models.NotificationOrderRequest) (int64, error) {
	var body string

	switch param.Type {
	case "order_created":
		log.Logger.Info("service value: " + param.Service)
		body = template.BuildOrderCreatedEmail(param.Name, param.OrderCode, param.ExpiredAt, param.Service)
		param.Subject = "Pesanan Anda Berhasil Dibuat"

	case "order_cancelled":
		body = template.BuildOrderCancelledEmail(param.Name, param.OrderCode, param.Service)
		param.Subject = "Pesanan Anda Dibatalkan"

	case "order_expired":
		body = template.BuildOrderExpiredEmail(param.Name, param.OrderCode, param.Service)
		param.Subject = "Pesanan Anda Kadaluarsa"

	case "order_confirmed":
		body = template.BuildOrderPaymentConfirmedEmail(param.Name, param.OrderCode, param.Service)
		param.Subject = "Pembayaran Anda telah Dikonfirmasi"

	case "order_payment_success":
		body = template.BuildOrderPaymentSuccessEmail(param.Name, param.OrderCode, param.Service, param.Amount)
		param.Subject = "Pembayaran Anda Berhasil"

		adminBody := template.BuildAdminPaymentSuccessEmail(param.Name, param.OrderCode, param.Service, param.Amount)
		if sendErr := uc.NotificationService.SendEmail(ctx, models.EmailParameter{
			To:      "nabilafotocopy09@gmail.com",
			Subject: "Pembayaran Berhasil - " + param.OrderCode,
			Body:    adminBody,
		}); sendErr != nil {
			log.Logger.Error("failed to send admin payment confirmed email: " + sendErr.Error())
		}

	// case "order_proof_payment":
	// 	body = template.BuildOrderProofPaymentEmail(param.Name, param.OrderCode, param.Service, param.Amount)
	// 	param.Subject = "Bukti Pembayaran Anda Sedang Diverifikasi"

	// case pembayaran sudah, notif ke admin

	case "order_comes_in":
		log.Logger.Info("service value: " + param.Service)
		body = template.BuildOrderCreatedEmail(param.Name, param.OrderCode, param.ExpiredAt, param.Service)
		param.Subject = "Order Baru Masuk"

		adminBody := template.BuildAdminNewOrderEmail(param.Name, param.OrderCode, param.Service, param.ExpiredAt, param.Amount)
		if sendErr := uc.NotificationService.SendEmail(ctx, models.EmailParameter{
			To:      param.Email,
			Subject: "Order Baru Masuk - " + param.OrderCode,
			Body:    adminBody,
		}); sendErr != nil {
			log.Logger.Error("failed to send admin notification email: " + sendErr.Error())
		}

		param.Body = body

		now := time.Now().UTC()

		reqNotification := models.Notification{
			UserID:           param.UserID,
			Type:             param.Type,
			TypeNotification: param.TypeNotification,
			Subject:          param.Subject,
			Body:             body,
			SentAt:           &now,
		}

		notificationID, err := uc.NotificationService.CreateNotification(ctx, reqNotification)
		if err != nil {
			log.Logger.Error("uc.NotificationService.CreateNotification")
			return 0, err
		}

		return notificationID, nil

	// case refund pembayaran
	case "order_refund":
		body = template.BuildOrderRefundEmail(param.Name, param.PaymentCode, param.Service, param.Amount)
		param.Subject = "Pengembalian Dana (Refund) - " + param.PaymentCode
	default:
		return 0, errors.New("unknown notification type")
	}

	param.Body = body

	now := time.Now().UTC()

	reqNotification := models.Notification{
		UserID:           param.UserID,
		Type:             param.Type,
		TypeNotification: param.TypeNotification,
		Subject:          param.Subject,
		Body:             body,
		SentAt:           &now,
	}

	notificationID, err := uc.NotificationService.CreateNotification(ctx, reqNotification)
	if err != nil {
		log.Logger.Error("uc.NotificationService.CreateNotification")
		return 0, err
	}

	reqSendEmail := models.EmailParameter{
		To:      param.Email,
		Subject: param.Subject,
		Body:    body,
	}

	err = uc.NotificationService.SendEmail(ctx, reqSendEmail)
	if err != nil {
		log.Logger.Error("uc.NotificationService.SendEmail")
		return 0, err
	}

	return notificationID, nil
}
