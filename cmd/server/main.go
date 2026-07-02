package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"backend-service/api/grpc"
	"backend-service/api/rest"
	"backend-service/internal/cache"
	"backend-service/internal/config"
	"backend-service/internal/database"
	"backend-service/internal/queue"
	"backend-service/internal/repository"
	"backend-service/internal/scheduler"
	"backend-service/internal/worker"
	"backend-service/pkg/logger"

	"github.com/sirupsen/logrus"
)

func main() {
	cfg := config.Load()
	logger.Init(cfg.Logger.Level, cfg.Logger.Format)
	log := logger.GetLogger()

	log.Info("Starting backend service")

	db, err := database.NewConnection(&cfg.Database)
	if err != nil {
		log.WithError(err).Fatal("Failed to connect to database")
	}
	defer db.Close()

	redisCache, err := cache.NewRedisCache(&cfg.Redis)
	if err != nil {
		log.WithError(err).Fatal("Failed to connect to Redis")
	}
	defer redisCache.Close()

	kafkaManager := queue.NewKafkaManager(&cfg.Kafka)
	defer kafkaManager.Close()

	userRepo := repository.NewUserRepository(db)

	workerPool := worker.NewWorkerPool(&cfg.Worker, kafkaManager)
	workerPool.Start()
	defer workerPool.Stop()

	scheduler := scheduler.NewScheduler(workerPool)
	scheduler.Start()
	defer scheduler.Stop()

	if err := scheduler.AddDailyCleanupJob(); err != nil {
		log.WithError(err).Error("Failed to add daily cleanup job")
	}

	if err := scheduler.AddHourlyReportJob(); err != nil {
		log.WithError(err).Error("Failed to add hourly report job")
	}

	if err := scheduler.AddWeeklyBackupJob(); err != nil {
		log.WithError(err).Error("Failed to add weekly backup job")
	}

	restServer := rest.NewServer(cfg, userRepo)
	grpcServer, err := grpc.NewServer(cfg, userRepo)
	if err != nil {
		log.WithError(err).Fatal("Failed to create gRPC server")
	}

	go func() {
		if err := restServer.Start(); err != nil {
			log.WithError(err).Error("REST server failed")
		}
	}()

	go func() {
		if err := grpcServer.Start(); err != nil {
			log.WithError(err).Error("gRPC server failed")
		}
	}()

	log.WithFields(logrus.Fields{
		"rest_port": cfg.Server.Port,
		"grpc_port": cfg.Server.GRPCPort,
	}).Info("Servers started successfully")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down servers...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	restServer.Stop()
	grpcServer.Stop()

	select {
	case <-ctx.Done():
		log.Warn("Shutdown timeout exceeded")
	default:
		log.Info("Servers stopped gracefully")
	}
}
