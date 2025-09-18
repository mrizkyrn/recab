package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mrizkyrn/recab/backend/internal/utils"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) Check(c *gin.Context) {
	utils.SuccessResponse(c, http.StatusOK, "Server is healthy", gin.H{
		"status":  "ok",
		"service": "auth-api",
		"version": "1.0.0",
	})
}
