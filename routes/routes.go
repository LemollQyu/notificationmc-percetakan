package routes

import (
	"notificationmc/cmd/app/handler"
	"notificationmc/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, notificationHandler handler.NotificationHandler) {
	// cek request logging
	router.Use(middleware.RequestLogger())

}
