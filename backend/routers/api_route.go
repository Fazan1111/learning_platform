package routers

import (
	"github.com/gin-gonic/gin"
)

func registerAPIRoutes(router *gin.Engine, handlers moduleHandlers) {
	api := router.Group("/api/v1")
	registerCatalogRoutes(api, handlers.Catalog)
	registerAuthRoutes(api, handlers.Auth)
	registerLearningRoutes(api, handlers.Auth, handlers.Learning)
}
