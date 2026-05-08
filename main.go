package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"notificationmc/cmd/app/handler"
	"notificationmc/cmd/app/repository"
	"notificationmc/cmd/app/resource"
	"notificationmc/cmd/app/service"
	"notificationmc/cmd/app/usecase"
	"notificationmc/config"
	"notificationmc/infrastructure/log"
	"notificationmc/middleware"
	"notificationmc/proto/notificationpb"
	"notificationmc/routes"
	"os"
	"os/signal"
	"syscall"
	"time"

	grpcServerPkg "notificationmc/infrastructure/grpc/server"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

func main() {
	fmt.Println("Service Order")

	//  Load Config & Init Logger
	cfg := config.LoadConfig()
	log.SetupLogger()

	fmt.Println("APP CONFIG:", cfg.App)
	fmt.Println("DATABASE CONFIG:", cfg.Database)

	//  Setup Context untuk Graceful Shutdown Worker
	_, cancel := context.WithCancel(context.Background())
	defer cancel()

	//  Init Resources
	db := resource.InitDB(&cfg)
	notificationRepostory := repository.NewNotificationRepository(db)
	notificationService := service.NewNotificationService(*notificationRepostory, cfg.Email)
	notificationUsecase := usecase.NewNotificationUsecase(
		*notificationService,
	)
	notificationHandler := handler.NewNotificationHandler(*notificationUsecase)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.CORS([]string{"http://localhost:3000", "http://localhost:3001"}))
	router.Use(gin.Logger())
	routes.SetupRoutes(router, *notificationHandler)

	srv := &http.Server{
		Addr:    ":" + cfg.App.Port,
		Handler: router,
	}

	//  Jalankan Server di dalam Goroutine
	go func() {
		log.Logger.Infof("Server jalan di port : %s", cfg.App.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Logger.Fatalf("Gagal menjalankan server: %s\n", err)
		}
	}()

	// grpc server

	// ---- gRPC SERVER ----
	lis, err := net.Listen("tcp", ":50055")
	if err != nil {
		log.Logger.Fatalf("Failed to listen gRPC: %v", err)
	}

	grpcServer := grpc.NewServer()
	notificationGRPCServer := &grpcServerPkg.GRPCServer{
		NotificationUsecase: *notificationUsecase,
	}

	notificationpb.RegisterNotificationServiceServer(
		grpcServer,
		notificationGRPCServer,
	)

	for service, info := range grpcServer.GetServiceInfo() {
		log.Logger.Println("gRPC Service:", service)
		for _, method := range info.Methods {
			log.Logger.Println("  └─ Method:", method.Name)
		}
	}

	// ✅ jalankan di goroutine
	go func() {
		log.Logger.Println("gRPC server running on port :50055")
		if err := grpcServer.Serve(lis); err != nil {
			log.Logger.Fatalf("Failed to serve gRPC: %v", err)
		}
	}()

	// ------------

	// Menunggu Sinyal Berhenti
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Logger.Info("Menerima sinyal berhenti, mematikan server...")

	cancel()
	grpcServer.GracefulStop() // ✅ tambah ini

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Logger.Fatal("Server dipaksa berhenti: ", err)
	}

	log.Logger.Info("Server keluar dengan aman (Graceful Shutdown Berhasil).")
}
