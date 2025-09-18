package main

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/mrizkyrn/recab/backend/internal/api"
	"github.com/mrizkyrn/recab/backend/internal/config"
	"github.com/mrizkyrn/recab/backend/internal/database"
	"github.com/mrizkyrn/recab/backend/internal/logger"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Initialize logger
	logger := logger.New()

	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.New(cfg.Database)
	if err != nil {
		logger.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run database migrations
	if err := database.Migrate(cfg.Database.DatabaseURL()); err != nil {
		logger.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize API server
	server := api.NewServer(cfg, db, logger)

	// Start server
	logger.Infof("Starting server on port %s", cfg.Server.Port)
	if err := server.Start(); err != nil {
		logger.Fatalf("Failed to start server: %v", err)
	}
}
