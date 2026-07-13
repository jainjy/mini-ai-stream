package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/andrianina/mini-ai-stream/internal/utils"
)

// HealthHandler handles health check requests.
type HealthHandler struct{}

// NewHealthHandler creates a new HealthHandler.
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// Health returns the server status.
func (h *HealthHandler) Health(c *gin.Context) {
	utils.SuccessResponse(c, http.StatusOK, gin.H{
		"status":  "ok",
		"service": "Mini AI Stream",
	})
}
