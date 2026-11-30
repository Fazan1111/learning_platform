// Package routers assembles HTTP middleware and module route groups.
package routers

import (
	"context"

	"github.com/gin-gonic/gin"

	healthHandler "aipath/backend/internal/health/handler"
	healthRepo "aipath/backend/internal/health/repo"
	healthService "aipath/backend/internal/health/service"
	"aipath/backend/shared/middleware"
)

// NewRouter builds the HTTP router with bounded checks for its readiness dependencies.
func NewRouter(
	production bool,
	databasePing, redisPing func(context.Context) error,
	moduleDependencies ModuleDependencies,
) (*gin.Engine, error) {
	moduleHandlers, err := newModuleHandlers(moduleDependencies)
	if err != nil {
		return nil, err
	}

	router := gin.New()
	if err := router.SetTrustedProxies(nil); err != nil {
		return nil, err
	}

	router.Use(middleware.RequestContext(production), middleware.Recovery())

	healthDependencies := healthRepo.NewDependencies(databasePing, redisPing)
	health := healthHandler.NewHealth(healthService.NewHealthService(healthDependencies))
	router.GET("/health/live", health.Live)
	router.GET("/health/ready", health.Ready)
	registerAPIRoutes(router, moduleHandlers)

	return router, nil
}
