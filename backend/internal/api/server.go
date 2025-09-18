package api

import (
	"database/sql"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/mrizkyrn/recab/backend/internal/api/handlers"
	"github.com/mrizkyrn/recab/backend/internal/api/middleware"
	"github.com/mrizkyrn/recab/backend/internal/api/routes"
	"github.com/mrizkyrn/recab/backend/internal/config"
	"github.com/mrizkyrn/recab/backend/internal/domain/services"
	"github.com/mrizkyrn/recab/backend/internal/repository"
	"github.com/sirupsen/logrus"
)

type Server struct {
	config *config.Config
	db     *sql.DB
	logger *logrus.Logger
	router *gin.Engine
}

func NewServer(cfg *config.Config, db *sql.DB, logger *logrus.Logger) *Server {
	// Set Gin mode based on environment
	if cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Set trusted proxies
	router.SetTrustedProxies([]string{"127.0.0.1"})

	// Apply global middleware
	router.Use(middleware.CORSMiddleware(cfg.CORS.Origins))
	router.Use(middleware.LoggingMiddleware(logger))
	router.Use(gin.Recovery())

	server := &Server{
		config: cfg,
		db:     db,
		logger: logger,
		router: router,
	}

	server.setupDependencies()
	return server
}

func (s *Server) setupDependencies() {
	// Initialize repositories
	userRepo := repository.NewUserRepository(s.db)

	// Initialize services
	authService := services.NewAuthService(userRepo, s.config.JWT)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService, s.logger)
	healthHandler := handlers.NewHealthHandler()

	// Setup routes
	routes.SetupRoutes(s.router, authHandler, healthHandler, authService)
}

func (s *Server) Start() error {
	addr := fmt.Sprintf(":%s", s.config.Server.Port)
	s.logger.Infof("Server starting on %s", addr)
	return s.router.Run(addr)
}
