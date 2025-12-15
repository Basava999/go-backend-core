package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/user/go-backend-task/internal/repository"
	"github.com/user/go-backend-task/internal/routes"
	"github.com/user/go-backend-task/pkg/logger"
	"go.uber.org/zap"
)

func main() {
	// 1. Init Config (Env vars mostly)
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPass := getEnv("DB_PASSWORD", "password")
	dbName := getEnv("DB_NAME", "userdb")
	serverPort := getEnv("SERVER_PORT", ":8080")

	// 2. Init Logger
	logger.Init()
	defer logger.Log.Sync()

	// 3. Connect to DB
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", dbUser, dbPass, dbHost, dbPort, dbName)
	ctx := context.Background()
	
	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		logger.Log.Fatal("Unable to connect to database", zap.Error(err))
	}
	defer pool.Close()
	
	logger.Log.Info("Connected to database")

	// 4. Init Repository
	queries := repository.New(pool)
	
	// 5. Init Fiber App
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
	})

	// 6. Setup Routes
	routes.SetupRoutes(app, queries)

	// 7. Start Server with Graceful Shutdown
	// Create a channel to listen for OS signals
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		logger.Log.Info("Starting server", zap.String("port", serverPort))
		if err := app.Listen(serverPort); err != nil {
			logger.Log.Fatal("Server error", zap.Error(err))
		}
	}()

	// Wait for signal
	<-quit
	logger.Log.Info("Shutting down server...")

	// Create a deadline to wait for.
	_, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := app.Shutdown(); err != nil {
		logger.Log.Fatal("Server forced to shutdown", zap.Error(err))
	}

	logger.Log.Info("Server exited properly")
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
