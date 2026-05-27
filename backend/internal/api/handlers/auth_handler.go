package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mrizkyrn/recab/backend/internal/domain/errors"
	"github.com/mrizkyrn/recab/backend/internal/domain/models"
	"github.com/mrizkyrn/recab/backend/internal/domain/services"
	"github.com/mrizkyrn/recab/backend/internal/utils"
	"github.com/sirupsen/logrus"
)

type AuthHandler struct {
	authService services.AuthService
	logger      *logrus.Logger
}

func NewAuthHandler(authService services.AuthService, logger *logrus.Logger) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		logger:      logger,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest

	// Bind and validate in one step
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logError(c, "Registration validation failed", err)
		utils.ValidationErrorResponse(c, err)
		return
	}

	// Call service
	response, token, err := h.authService.Register(&req)
	if err != nil {
		h.logError(c, "Registration failed", err)
		h.handleError(c, err)
		return
	}

	// Set HTTP-only cookie
	c.SetCookie("token", token, 24*60*60, "/", "", false, true) // 24 hours expiry

	h.logSuccess(c, "User registered successfully")
	utils.SuccessResponse(c, http.StatusCreated, "User registered successfully", response)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest

	// Bind and validate in one step
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logError(c, "Login validation failed", err)
		utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid username or password")
		return
	}

	// Call service
	response, token, err := h.authService.Login(&req)
	if err != nil {
		h.logError(c, "Login failed", err)
		h.handleError(c, err)
		return
	}

	// Set HTTP-only cookie
	c.SetCookie("token", token, 24*60*60, "/", "", false, true) // 24 hours expiry

	h.logSuccess(c, "Login successful")
	utils.SuccessResponse(c, http.StatusOK, "Login successful", response)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	// Clear the auth cookie
	c.SetCookie("token", "", -1, "/", "", false, true)

	user, exists := c.Get("user")
	if exists {
		if u, ok := user.(*models.User); ok {
			h.logger.WithFields(logrus.Fields{
				"username": u.Username,
				"user_id":  u.ID,
				"ip":       c.ClientIP(),
			}).Info("User logged out")
		}
	}

	utils.SuccessResponse(c, http.StatusOK, "Logout successful", gin.H{
		"message": "You have been successfully logged out",
	})
}

func (h *AuthHandler) Me(c *gin.Context) {
	user, exists := c.Get("user")
	if !exists {
		h.logError(c, "Me endpoint accessed without user context", nil)
		utils.UnauthorizedErrorResponse(c, "User not authenticated")
		return
	}

	if u, ok := user.(*models.User); ok {
		h.logger.WithFields(logrus.Fields{
			"username": u.Username,
			"user_id":  u.ID,
			"ip":       c.ClientIP(),
		}).Debug("User profile retrieved")
	}

	utils.SuccessResponse(c, http.StatusOK, "User profile retrieved", user)
}

// Helper methods
func (h *AuthHandler) handleError(c *gin.Context, err error) {
	if errors.IsUserAlreadyExists(err) {
		utils.ConflictErrorResponse(c, "Username already exists")
		return
	}

	if errors.IsInvalidCredentials(err) {
		utils.UnauthorizedErrorResponse(c, "Invalid username or password")
		return
	}

	if errors.IsUserNotFound(err) {
		utils.NotFoundErrorResponse(c, "User")
		return
	}

	if errors.IsInvalidToken(err) {
		utils.UnauthorizedErrorResponse(c, "Invalid or expired token")
		return
	}

	// Default to internal server error
	utils.InternalServerErrorResponse(c, err)
}

func (h *AuthHandler) logError(c *gin.Context, message string, err error) {
	fields := logrus.Fields{
		"ip":     c.ClientIP(),
		"path":   c.Request.URL.Path,
		"method": c.Request.Method,
	}

	if err != nil {
		fields["error"] = err.Error()
	}

	h.logger.WithFields(fields).Error(message)
}

func (h *AuthHandler) logSuccess(c *gin.Context, message string) {
	h.logger.WithFields(logrus.Fields{
		"ip":     c.ClientIP(),
		"path":   c.Request.URL.Path,
		"method": c.Request.Method,
	}).Info(message)
}
