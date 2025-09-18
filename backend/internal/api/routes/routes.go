package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mrizkyrn/recab/backend/internal/api/handlers"
	"github.com/mrizkyrn/recab/backend/internal/api/middleware"
	"github.com/mrizkyrn/recab/backend/internal/domain/services"
)

func SetupRoutes(router *gin.Engine, authHandler *handlers.AuthHandler, healthHandler *handlers.HealthHandler, authService services.AuthService) {
	// Health check route
	router.GET("/health", healthHandler.Check)

	// API routes
	api := router.Group("/api/v1")
	{
		// Auth routes (public)
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Protected routes
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware(authService))
		{
			protected.POST("/auth/logout", authHandler.Logout)
			protected.GET("/auth/me", authHandler.Me)
		}
	}
}
