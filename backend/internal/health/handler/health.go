package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"aipath/backend/internal/health/service"
	"aipath/backend/pkg/response"
)

// Health handles liveness and readiness HTTP requests.
type Health struct {
	service service.HealthService
}

// StatusResponse is the health value inside the shared success envelope.
type StatusResponse struct {
	Status string `json:"status" example:"ok"`
}

// NewHealth constructs the health handler.
func NewHealth(healthService service.HealthService) Health {
	return Health{service: healthService}
}

// Live reports whether the HTTP process is responding.
//
//	@Summary	Process liveness
//	@Tags		Health
//	@Produce	json
//	@Success	200	{object}	response.SuccessRes{data=StatusResponse}
//	@Router		/health/live [get]
func (h Health) Live(c *gin.Context) {
	response.Success(c, http.StatusOK, gin.H{"status": "ok"})
}

// Ready forwards the HTTP request context to the dependency check.
//
//	@Summary	Dependency readiness
//	@Tags		Health
//	@Produce	json
//	@Success	200	{object}	response.SuccessRes{data=StatusResponse}
//	@Router		/health/ready [get]
func (h Health) Ready(c *gin.Context) {
	if err := h.service.Ready(c.Request.Context()); err != nil {
		response.Error(c, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", "Service is not ready")
		return
	}
	response.Success(c, http.StatusOK, gin.H{"status": "ready"})
}
