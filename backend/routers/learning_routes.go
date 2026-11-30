package routers

import (
	"github.com/gin-gonic/gin"

	authHandler "aipath/backend/internal/auth/handler"
	learningHandler "aipath/backend/internal/learning/handler"
)

func registerLearningRoutes(
	api *gin.RouterGroup, auth *authHandler.AuthHandler, handler *learningHandler.LearningStateHandler,
) {
	if auth == nil || handler == nil {
		return
	}

	protected := api.Group("", auth.RequireUser())
	protected.GET("/me/learning-paths", handler.FollowedPaths)
	protected.PUT("/me/learning-paths/:id", auth.RequireCSRF(), handler.FollowPath)
	protected.DELETE("/me/learning-paths/:id", auth.RequireCSRF(), handler.UnfollowPath)
	protected.GET("/me/progress", handler.Progress)
	protected.GET("/me/progress/:lessonId", handler.LessonState)
	protected.PUT("/me/progress/:lessonId/opened", auth.RequireCSRF(), handler.OpenLesson)
	protected.PUT("/me/progress/:lessonId/completed", auth.RequireCSRF(), handler.CompleteLesson)
	protected.GET("/me/bookmarks", handler.Bookmarks)
	protected.PUT("/me/bookmarks/:lessonId", auth.RequireCSRF(), handler.AddBookmark)
	protected.DELETE("/me/bookmarks/:lessonId", auth.RequireCSRF(), handler.RemoveBookmark)
}
