package handler

import (
	"context"
	"encoding/hex"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"aipath/backend/internal/learning/repo"
	"aipath/backend/internal/learning/service"
	"aipath/backend/shared/actor"
	"aipath/backend/shared/response"
)

const requestTimeout = 4 * time.Second

type State struct {
	service *service.State
}

func NewState(state *service.State) *State { return &State{service: state} }

func (h *State) Register(router *gin.RouterGroup, requireUser, requireCSRF gin.HandlerFunc) {
	protected := router.Group("", requireUser)
	protected.GET("/me/learning-paths", h.followedPaths)
	protected.PUT("/me/learning-paths/:id", requireCSRF, h.pathMutation(true))
	protected.DELETE("/me/learning-paths/:id", requireCSRF, h.pathMutation(false))
	protected.GET("/me/progress", h.progress)
	protected.GET("/me/progress/:lessonId", h.lessonState)
	protected.PUT("/me/progress/:lessonId/opened", requireCSRF, h.lessonMutation("opened"))
	protected.PUT("/me/progress/:lessonId/completed", requireCSRF, h.lessonMutation("completed"))
	protected.GET("/me/bookmarks", h.bookmarks)
	protected.PUT("/me/bookmarks/:lessonId", requireCSRF, h.bookmarkMutation(true))
	protected.DELETE("/me/bookmarks/:lessonId", requireCSRF, h.bookmarkMutation(false))
}

func (h *State) pathMutation(follow bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, resourceID, ok := mutationIDs(c, "id")
		if !ok {
			return
		}
		ctx, cancel := stateContext(c)
		defer cancel()
		var err error
		if follow {
			err = h.service.FollowPath(ctx, userID, resourceID)
		} else {
			err = h.service.UnfollowPath(ctx, userID, resourceID)
		}
		writeNoContent(c, err)
	}
}

func (h *State) lessonMutation(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, lessonID, ok := mutationIDs(c, "lessonId")
		if !ok {
			return
		}
		ctx, cancel := stateContext(c)
		defer cancel()
		var err error
		if kind == "opened" {
			err = h.service.OpenLesson(ctx, userID, lessonID)
		} else {
			err = h.service.CompleteLesson(ctx, userID, lessonID)
		}
		writeNoContent(c, err)
	}
}

func (h *State) bookmarkMutation(add bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, lessonID, ok := mutationIDs(c, "lessonId")
		if !ok {
			return
		}
		ctx, cancel := stateContext(c)
		defer cancel()
		var err error
		if add {
			err = h.service.AddBookmark(ctx, userID, lessonID)
		} else {
			err = h.service.RemoveBookmark(ctx, userID, lessonID)
		}
		writeNoContent(c, err)
	}
}

func (h *State) lessonState(c *gin.Context) {
	userID, lessonID, ok := mutationIDs(c, "lessonId")
	if !ok {
		return
	}
	if c.Request.URL.RawQuery != "" {
		writeError(c, service.ErrInvalidQuery)
		return
	}
	ctx, cancel := stateContext(c)
	defer cancel()
	result, err := h.service.LessonState(ctx, userID, lessonID)
	writeJSON(c, result, err)
}

func (h *State) progress(c *gin.Context) {
	userID, ok := actor.UserID(c)
	if !ok {
		writeError(c, service.ErrInvalidQuery)
		return
	}
	values, err := url.ParseQuery(c.Request.URL.RawQuery)
	if err != nil || len(values) != 1 {
		writeError(c, service.ErrInvalidQuery)
		return
	}
	scope, scopeID := "course", single(values, "courseId")
	if scopeID == "" {
		scope, scopeID = "path", single(values, "pathId")
	}
	if !validID(scopeID) {
		writeError(c, service.ErrInvalidQuery)
		return
	}
	ctx, cancel := stateContext(c)
	defer cancel()
	result, err := h.service.Progress(ctx, userID, scope, scopeID)
	writeJSON(c, result, err)
}

func (h *State) followedPaths(c *gin.Context) {
	userID, locale, page, limit, ok := listParameters(c)
	if !ok {
		return
	}
	ctx, cancel := stateContext(c)
	defer cancel()
	result, err := h.service.FollowedPaths(ctx, userID, locale, page, limit)
	writeJSON(c, result, err)
}

func (h *State) bookmarks(c *gin.Context) {
	userID, locale, page, limit, ok := listParameters(c)
	if !ok {
		return
	}
	ctx, cancel := stateContext(c)
	defer cancel()
	result, err := h.service.Bookmarks(ctx, userID, locale, page, limit)
	writeJSON(c, result, err)
}

func listParameters(c *gin.Context) (string, string, int, int, bool) {
	userID, ok := actor.UserID(c)
	if !ok {
		writeError(c, service.ErrInvalidQuery)
		return "", "", 0, 0, false
	}
	values, err := url.ParseQuery(c.Request.URL.RawQuery)
	if err != nil {
		writeError(c, service.ErrInvalidQuery)
		return "", "", 0, 0, false
	}
	for key := range values {
		if key != "locale" && key != "page" && key != "limit" {
			writeError(c, service.ErrInvalidQuery)
			return "", "", 0, 0, false
		}
	}
	locale := single(values, "locale")
	if locale == "" {
		locale = "en"
	}
	if locale != "en" && locale != "km" && locale != "ms" && locale != "ar" {
		writeError(c, service.ErrInvalidQuery)
		return "", "", 0, 0, false
	}
	page, pageOK := boundedInteger(single(values, "page"), 1, 10000, 1)
	limit, limitOK := boundedInteger(single(values, "limit"), 1, 100, 20)
	if !pageOK || !limitOK {
		writeError(c, service.ErrInvalidQuery)
		return "", "", 0, 0, false
	}
	return userID, locale, page, limit, true
}

func mutationIDs(c *gin.Context, name string) (string, string, bool) {
	userID, ok := actor.UserID(c)
	resourceID := c.Param(name)
	if !ok || !validID(resourceID) || c.Request.URL.RawQuery != "" {
		writeError(c, service.ErrInvalidQuery)
		return "", "", false
	}
	return userID, resourceID, true
}

func single(values url.Values, key string) string {
	items := values[key]
	if len(items) != 1 {
		return ""
	}
	return items[0]
}

func boundedInteger(raw string, minimum, maximum, fallback int) (int, bool) {
	if raw == "" {
		return fallback, true
	}
	value, err := strconv.Atoi(raw)
	return value, err == nil && value >= minimum && value <= maximum
}

func validID(value string) bool {
	if len(value) != 36 || value[8] != '-' || value[13] != '-' || value[18] != '-' || value[23] != '-' {
		return false
	}
	_, err := hex.DecodeString(strings.ReplaceAll(value, "-", ""))
	return err == nil
}

func stateContext(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), requestTimeout)
}

func writeNoContent(c *gin.Context, err error) {
	if err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func writeJSON(c *gin.Context, value any, err error) {
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, value)
}

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidQuery):
		response.Error(c, http.StatusBadRequest, "INVALID_LEARNING_REQUEST", "Invalid learning request")
	case errors.Is(err, repo.ErrNotPublished):
		response.Error(c, http.StatusNotFound, "LEARNING_RESOURCE_NOT_FOUND", "Learning resource not found")
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		response.Error(c, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", "Learning state is unavailable")
	default:
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	}
}
