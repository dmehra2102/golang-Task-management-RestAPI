package handlers

import (
	"net/http"

	"github.com/dmehra2102/golang-Task-management-RestAPI/internal/utils"
	"github.com/gin-gonic/gin"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) Health(c *gin.Context) {
	utils.SuccessResponse(c, http.StatusOK, "API is running", gin.H{
		"status":  "OK",
		"version": "1.0.0",
	})
}
