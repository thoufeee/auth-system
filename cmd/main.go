package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/thoufeee/auth-system/config"
	db "github.com/thoufeee/auth-system/db"
	"github.com/thoufeee/auth-system/handlers"
	"github.com/thoufeee/auth-system/models"
	"github.com/thoufeee/auth-system/repository"
	"github.com/thoufeee/auth-system/routes"
	service "github.com/thoufeee/auth-system/services"
	"github.com/thoufeee/common-system/middleware"
	"github.com/thoufeee/common-system/nats"
)

func main() {
	if err := run(); err != nil {
		slog.Error("Auth System stopped with error", "error", err)
		os.Exit(1)
	}
}

func run() error {

	// Initialize structured logger
	appLogger := middleware.NewLogger()
	slog.SetDefault(appLogger)

	appLogger.Info("Starting Auth System")

	// Load configuration
	cfg, err := config.LoadConfig(appLogger)
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	// Configure Gin
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Connect PostgreSQL
	psqlDB, err := db.ConnectPostgres(cfg)
	if err != nil {
		return fmt.Errorf("database connection failed: %w", err)
	}

	sqlDB, err := psqlDB.DB()
	if err != nil {
		return fmt.Errorf("failed to get SQL database connection: %w", err)
	}
	defer sqlDB.Close()

	appLogger.Info("PostgreSQL connected successfully")

	// Connect Redis
	redisClient, err := db.ConnectRedis(cfg)
	if err != nil {
		return fmt.Errorf("Redis connection failed: %w", err)
	}
	defer redisClient.Close()

	appLogger.Info("Redis connected successfully")

	// Auto migrate models
	if err := psqlDB.AutoMigrate(
		&models.User{},
		&models.Trainer{},
		&models.OutboxEvent{},
	); err != nil {
		return fmt.Errorf("database migration failed: %w", err)
	}

	appLogger.Info("Database migration completed")

	// Initialize repositories
	userRepo := repository.NewUserRepository(psqlDB)
	trainerRepo := repository.NewTrainerRepository(psqlDB)
	refreshTokenRepo := repository.NewRefreshTokenRepository(redisClient)
	outboxRepo := repository.NewOutboxRepository(psqlDB)

	// Initialize NATS
	natsClient, err := nats.NewClient(
		nats.Config{
			URL:            cfg.NATSURL,
			ClientName:     cfg.NATSClientName,
			ConnectTimeout: 5 * time.Second,
			ReconnectWait:  2 * time.Second,
			MaxReconnects:  -1,
		},
		appLogger,
	)
	if err != nil {
		return fmt.Errorf("failed to connect to NATS: %w", err)
	}
	defer natsClient.Close()

	appLogger.Info("NATS connected successfully")

	// Initialize services
	tokenService := service.NewTokenService(cfg.JWTSecret)
	outboxService := service.NewOutboxService(outboxRepo)

	authService := service.NewAuthService(
		userRepo,
		trainerRepo,
		refreshTokenRepo,
		tokenService,
		outboxService,
	)

	trainerService := service.NewTrainerService(
		userRepo,
		trainerRepo,
		refreshTokenRepo,
		tokenService,
		outboxService,
	)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	trainerHandler := handlers.NewTrainerHandler(trainerService)
	internalHandler := handlers.NewInternalTrainerHandler(trainerService)

	// Register routes
	routes.SetupAuthRoutes(router, authHandler, trainerHandler, internalHandler, cfg.JWTSecret)

	// Initialize Outbox Worker
	outboxWorker := service.NewOutboxWorker(
		outboxRepo,
		natsClient,
		appLogger,
	)

	// Start Outbox Worker
	workerCtx, cancelWorker := context.WithCancel(context.Background())

	var workerWG sync.WaitGroup
	workerWG.Add(1)

	go func() {
		defer workerWG.Done()
		outboxWorker.Run(workerCtx)
	}()

	appLogger.Info("Outbox worker started")

	// Ensure worker stops before NATS and database connections close
	defer func() {
		cancelWorker()

		done := make(chan struct{})

		go func() {
			workerWG.Wait()
			close(done)
		}()

		select {
		case <-done:
			appLogger.Info("Outbox worker stopped gracefully")
		case <-time.After(10 * time.Second):
			appLogger.Warn("Outbox worker shutdown timed out")
		}
	}()

	// Initialize HTTP server
	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Listen for shutdown signals
	signalCtx, stopSignals := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stopSignals()

	serverErrors := make(chan error, 1)

	go func() {
		appLogger.Info("Auth Service is running", "port", cfg.AppPort)

		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	// Wait for shutdown signal or server error
	select {
	case <-signalCtx.Done():
		appLogger.Info("Shutdown signal received")

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("HTTP server shutdown failed: %w", err)
		}

		appLogger.Info("HTTP server stopped gracefully")

	case err := <-serverErrors:
		return fmt.Errorf("HTTP server failed: %w", err)
	}

	return nil
}
