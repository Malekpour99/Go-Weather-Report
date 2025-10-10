package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	"github.com/Malekpour99/Go-Weather-Report/internal/adapter/postgres"
	"github.com/Malekpour99/Go-Weather-Report/internal/config"
	"github.com/Malekpour99/Go-Weather-Report/internal/delivery/httpserver"
	"github.com/Malekpour99/Go-Weather-Report/internal/delivery/httpserver/weatherhandler"
	"github.com/Malekpour99/Go-Weather-Report/internal/repository/postgres/postgresweather"
	"github.com/Malekpour99/Go-Weather-Report/internal/service/weatherservice"
	"github.com/Malekpour99/Go-Weather-Report/internal/validator/weathervalidator"
	"github.com/Malekpour99/Go-Weather-Report/logger"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

func main() {
	// Load configuration
	cfg := config.Load("config.yml")

	logger.Logger.Named("main").Info("Starting configuration", zap.Any("config", cfg))

	// Setup database connection
	db, err := postgres.New(cfg.Postgres)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := postgres.RunMigrations(db, cfg.Postgres); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Connect to database with GORM
	gormDB, err := postgres.ConnectGORM(cfg.Postgres)
	if err != nil {
		log.Fatalf("Failed to connect to database with GORM: %v", err)
	}

	// Initialize repository, service, and handlers with GORM DB
	repo := postgresweather.New(gormDB)
	svc := weatherservice.New(cfg.Weather, repo)
	weatherValidator := weathervalidator.New()
	weatherhandler_ := weatherhandler.New(svc, weatherValidator)

	server := httpserver.New(*cfg, weatherhandler_)

	// Run API server
	go func() {
		server.Serve()
	}()

	// listening for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	logger.Logger.Named("main").Info("interrupt signal", zap.String("message", "interrupt signal received, shutting down gracefully..."))

	ctx := context.Background()
	ctxWithTimeout, cancel := context.WithTimeout(ctx, cfg.Application.GracefulShutdownTimeout)
	defer cancel()

	// gracefully shutting down HTTP server with timeout
	if err := server.Router.Shutdown(ctxWithTimeout); err != nil {
		logger.Logger.Named("main").Error("shutdown error", zap.String("message", "error shutting down http server"), zap.Error(err))
	}

	<-ctxWithTimeout.Done()

	logger.Logger.Named("main").Info("grace full shutdown", zap.String("message", "http server shut down gracefully"))
}
