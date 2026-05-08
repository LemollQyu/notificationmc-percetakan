package server

import (
	"context"
	"strings"

	"notificationmc/cmd/app/usecase"
	"notificationmc/infrastructure/log"
	"notificationmc/models"
	"notificationmc/proto/notificationpb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GRPCServer struct {
	notificationpb.UnimplementedNotificationServiceServer
	NotificationUsecase usecase.NotificationUsecase
}

func (gs *GRPCServer) InsertNotificationOrder(
	ctx context.Context,
	req *notificationpb.InsertNotificationOrderRequest,

) (*notificationpb.InsertNotificationOrderResponse, error) {

	param := models.NotificationOrderRequest{
		UserID:           req.UserId,
		Type:             req.Type,
		TypeNotification: strings.ToLower(req.TypeNotification.String()),
		Name:             req.Name,
		OrderCode:        req.OrderCode,
		ExpiredAt:        req.ExpiredAt,
		Email:            req.Email,
		Service:          req.Service,
		Amount:           req.Amount,
		PaymentCode:      req.PaymentCode,
	}

	id, err := gs.NotificationUsecase.CreateNotification(ctx, param)
	if err != nil {
		log.Logger.Error("GRPCServer: InsertNotification", err.Error())
		return nil, status.Errorf(codes.Internal, "failed to insert notification: %s", err.Error())
	}

	return &notificationpb.InsertNotificationOrderResponse{
		Id:      id,
		Message: "notification created successfully",
	}, nil
}
