package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"aipath/backend/internal/health/service"
	"aipath/backend/shared/response"
)

// Health handles liveness and readiness HTTP requests.
type Health struct {
	service service.Health
}

// NewHealth constructs the health handler.
func NewHealth(healthService service.Health) Health {
	return Health{service: healthService}
}

// Live reports whether the HTTP process is responding.
func (h Health) Live(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// Ready forwards the HTTP request context to the dependency check.
func (h Health) Ready(c *gin.Context) {
	if err := h.service.Ready(c.Request.Context()); err != nil {
		response.Error(c, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", "Service is not ready")
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}
