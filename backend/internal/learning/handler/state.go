package handler

import (
	"context"
	"encoding/hex"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"aipath/backend/internal/learning/service"
	"aipath/backend/pkg/response"
	"aipath/backend/pkg/utils"
	"aipath/backend/shared/actor"
)

const requestTimeout = 4 * time.Second

// LearningStateHandler handles learner progress, follows, and bookmark requests.
type LearningStateHandler struct {
	service service.LearningStateService
}

// NewLearningStateHandler constructs the learner-state HTTP handler.
func NewLearningStateHandler(stateService service.LearningStateService) *LearningStateHandler {
	return &LearningStateHandler{service: stateService}
}

// FollowPath adds a learning path to the current user's dashboard.
func (h *LearningStateHandler) FollowPath(c *gin.Context) {
	h.pathMutation(c, true)
}

// UnfollowPath removes a learning path from the current user's dashboard.
func (h *LearningStateHandler) UnfollowPath(c *gin.Context) {
	h.pathMutation(c, false)
}

func (h *LearningStateHandler) pathMutation(c *gin.Context, follow bool) {
	userID, resourceID, ok := readMutationIDs(c, "id")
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

// OpenLesson records that the current user opened a lesson.
func (h *LearningStateHandler) OpenLesson(c *gin.Context) {
	h.lessonMutation(c, false)
}

// CompleteLesson marks a lesson complete for the current user.
func (h *LearningStateHandler) CompleteLesson(c *gin.Context) {
	h.lessonMutation(c, true)
}

func (h *LearningStateHandler) lessonMutation(c *gin.Context, complete bool) {
	userID, lessonID, ok := readMutationIDs(c, "lessonId")
	if !ok {
		return
	}
	ctx, cancel := stateContext(c)
	defer cancel()
	var err error
	if complete {
		err = h.service.CompleteLesson(ctx, userID, lessonID)
	} else {
		err = h.service.OpenLesson(ctx, userID, lessonID)
	}
	writeNoContent(c, err)
}

// AddBookmark bookmarks a lesson for the current user.
func (h *LearningStateHandler) AddBookmark(c *gin.Context) {
	h.bookmarkMutation(c, true)
}

// RemoveBookmark removes a lesson bookmark for the current user.
func (h *LearningStateHandler) RemoveBookmark(c *gin.Context) {
	h.bookmarkMutation(c, false)
}

func (h *LearningStateHandler) bookmarkMutation(c *gin.Context, add bool) {
	userID, lessonID, ok := readMutationIDs(c, "lessonId")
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

// LessonState returns the current user's state for one lesson.
func (h *LearningStateHandler) LessonState(c *gin.Context) {
	userID, lessonID, ok := readMutationIDs(c, "lessonId")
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

// Progress returns course or path progress for the current user.
func (h *LearningStateHandler) Progress(c *gin.Context) {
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
	scope, scopeID := "course", singleQueryValue(values, "courseId")
	if scopeID == "" {
		scope, scopeID = "path", singleQueryValue(values, "pathId")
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

// FollowedPaths lists paths followed by the current user.
func (h *LearningStateHandler) FollowedPaths(c *gin.Context) {
	userID, locale, page, limit, ok := readListParameters(c)
	if !ok {
		return
	}
	ctx, cancel := stateContext(c)
	defer cancel()
	result, err := h.service.FollowedPaths(ctx, userID, locale, page, limit)
	writeJSON(c, result, err)
}

// Bookmarks lists lessons bookmarked by the current user.
func (h *LearningStateHandler) Bookmarks(c *gin.Context) {
	userID, locale, page, limit, ok := readListParameters(c)
	if !ok {
		return
	}
	ctx, cancel := stateContext(c)
	defer cancel()
	result, err := h.service.Bookmarks(ctx, userID, locale, page, limit)
	writeJSON(c, result, err)
}

func readListParameters(c *gin.Context) (string, string, int, int, bool) {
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
	locale := singleQueryValue(values, "locale")
	if locale == "" {
		locale = "en"
	}
	if locale != "en" && locale != "km" && locale != "ms" && locale != "ar" {
		writeError(c, service.ErrInvalidQuery)
		return "", "", 0, 0, false
	}
	page, pageOK := utils.BoundedInt(singleQueryValue(values, "page"), 1, 10000, 1)
	limit, limitOK := utils.BoundedInt(singleQueryValue(values, "limit"), 1, 100, 20)
	if !pageOK || !limitOK {
		writeError(c, service.ErrInvalidQuery)
		return "", "", 0, 0, false
	}
	return userID, locale, page, limit, true
}

func readMutationIDs(c *gin.Context, name string) (string, string, bool) {
	userID, ok := actor.UserID(c)
	resourceID := c.Param(name)
	if !ok || !validID(resourceID) || c.Request.URL.RawQuery != "" {
		writeError(c, service.ErrInvalidQuery)
		return "", "", false
	}
	return userID, resourceID, true
}

func singleQueryValue(values url.Values, key string) string {
	items := values[key]
	if len(items) != 1 {
		return ""
	}
	return items[0]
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
	response.Success(c, http.StatusOK, nil)
}

func writeJSON(c *gin.Context, value any, err error) {
	if err != nil {
		writeError(c, err)
		return
	}
	response.Success(c, http.StatusOK, value)
}

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidQuery):
		response.Error(c, http.StatusBadRequest, "INVALID_LEARNING_REQUEST", "Invalid learning request")
	case errors.Is(err, service.ErrNotPublished):
		response.Error(c, http.StatusNotFound, "LEARNING_RESOURCE_NOT_FOUND", "Learning resource not found")
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		response.Error(c, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", "Learning state is unavailable")
	default:
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	}
}
