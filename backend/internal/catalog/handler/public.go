package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"aipath/backend/internal/catalog/dto"
	"aipath/backend/internal/catalog/repo"
	"aipath/backend/internal/catalog/service"
	"aipath/backend/pkg/response"
)

const (
	readTimeout      = 3 * time.Second
	maxResponseBytes = 2 * 1024 * 1024
)

// RegisterPublic mounts the read-only catalog endpoints.
func RegisterPublic(router *gin.RouterGroup, catalog *repo.Public) {
	router.GET("/domains", list(catalog.Domains))
	router.GET("/domains/:id", detail(catalog.Domain, true))
	router.GET("/learning-paths", list(catalog.Paths, "domainId"))
	router.GET("/learning-paths/:id", detail(catalog.Path, true))
	router.GET("/courses", list(catalog.Courses, "domainId", "pathId", "level"))
	router.GET("/courses/:id", detail(catalog.Course, true))
	router.GET("/lessons/:id", detail(func(ctx context.Context, id dto.Identifier, locale string) (dto.Lesson, error) {
		return catalog.Lesson(ctx, id.Value, locale)
	}, false))
	router.GET("/examples", list(catalog.Examples, "type", "category"))
}

func list[T any](read func(context.Context, dto.ListQuery) (dto.Page[T], error), filters ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		params, err := service.ListQuery(c.Request.URL.RawQuery, filters...)
		if err != nil {
			writeError(c, err)
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), readTimeout)
		defer cancel()
		result, err := read(ctx, params)
		if err != nil {
			writeError(c, err)
			return
		}

		writePublicJSON(c, result)
	}
}

func detail[T any](read func(context.Context, dto.Identifier, string) (T, error), allowSlug bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, locale, err := service.DetailQuery(c.Request.URL.RawQuery, c.Param("id"), allowSlug)
		if err != nil {
			writeError(c, err)
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), readTimeout)
		defer cancel()
		result, err := read(ctx, id, locale)
		if err != nil {
			writeError(c, err)
			return
		}

		writePublicJSON(c, result)
	}
}

func writePublicJSON(c *gin.Context, result any) {
	body, err := json.Marshal(response.SuccessBody(result, http.StatusOK))
	if err != nil {
		writeError(c, err)
		return
	}
	if len(body) > maxResponseBytes {
		writeError(c, repo.ErrDetailTooLarge)
		return
	}

	c.Data(http.StatusOK, "application/json; charset=utf-8", body)
}

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidQuery):
		response.Error(c, http.StatusBadRequest, "INVALID_CATALOG_QUERY", "Invalid catalog request")
	case errors.Is(err, gorm.ErrRecordNotFound):
		response.Error(c, http.StatusNotFound, "CATALOG_NOT_FOUND", "Catalog item not found")
	case errors.Is(err, repo.ErrDetailTooLarge):
		response.Error(c, http.StatusServiceUnavailable, "CATALOG_DETAIL_TOO_LARGE", "Catalog detail is unavailable")
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		response.Error(c, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", "Catalog is unavailable")
	default:
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	}
}
