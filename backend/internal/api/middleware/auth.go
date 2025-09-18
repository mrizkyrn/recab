package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/mrizkyrn/recab/backend/internal/domain/services"
	"github.com/mrizkyrn/recab/backend/internal/utils"
)

func AuthMiddleware(authService services.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.UnauthorizedErrorResponse(c, "Authorization header required")
			c.Abort()
			return
		}

		// Check if the header starts with "Bearer "
		if !strings.HasPrefix(authHeader, "Bearer ") {
			utils.UnauthorizedErrorResponse(c, "Invalid authorization header format. Use 'Bearer <token>'")
			c.Abort()
			return
		}

		// Extract the token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		// Check if token is not empty
		if strings.TrimSpace(tokenString) == "" {
			utils.UnauthorizedErrorResponse(c, "Token cannot be empty")
			c.Abort()
			return
		}

		// Validate the token
		user, err := authService.ValidateToken(tokenString)
		if err != nil {
			if strings.Contains(err.Error(), "expired") {
				utils.UnauthorizedErrorResponse(c, "Token has expired")
			} else if strings.Contains(err.Error(), "invalid") {
				utils.UnauthorizedErrorResponse(c, "Invalid token")
			} else {
				utils.UnauthorizedErrorResponse(c, "Token validation failed")
			}
			c.Abort()
			return
		}

		// Set user in context
		c.Set("user", user)
		c.Next()
	}
}
