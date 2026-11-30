package routers

import (
	"github.com/gin-gonic/gin"

	catalogHandler "aipath/backend/internal/catalog/handler"
)

func registerCatalogRoutes(api *gin.RouterGroup, handler *catalogHandler.PublicCatalogHandler) {
	if handler == nil {
		return
	}

	api.GET("/domains", handler.Domains)
	api.GET("/domains/:id", handler.Domain)
	api.GET("/learning-paths", handler.Paths)
	api.GET("/learning-paths/:id", handler.Path)
	api.GET("/courses", handler.Courses)
	api.GET("/courses/:id", handler.Course)
	api.GET("/lessons/:id", handler.Lesson)
	api.GET("/examples", handler.Examples)
}
