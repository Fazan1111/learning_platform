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
	"aipath/backend/internal/catalog/service"
	"aipath/backend/pkg/response"
)

const (
	readTimeout      = 3 * time.Second
	maxResponseBytes = 2 * 1024 * 1024
)

// PublicCatalogHandler handles the public catalog HTTP endpoints.
type PublicCatalogHandler struct {
	service service.PublicCatalogService
}

// NewPublicCatalogHandler constructs the public catalog handler.
func NewPublicCatalogHandler(catalogService service.PublicCatalogService) *PublicCatalogHandler {
	return &PublicCatalogHandler{service: catalogService}
}

// Domains lists published domains.
func (handler *PublicCatalogHandler) Domains(requestContext *gin.Context) {
	listEndpoint(handler.service.Domains)(requestContext)
}

// Domain returns one published domain.
func (handler *PublicCatalogHandler) Domain(requestContext *gin.Context) {
	detailEndpoint(handler.service.Domain, true)(requestContext)
}

// Paths lists published learning paths.
func (handler *PublicCatalogHandler) Paths(requestContext *gin.Context) {
	listEndpoint(handler.service.Paths, "domainId")(requestContext)
}

// Path returns one published learning path and its courses.
func (handler *PublicCatalogHandler) Path(requestContext *gin.Context) {
	detailEndpoint(handler.service.Path, true)(requestContext)
}

// Courses lists published courses.
func (handler *PublicCatalogHandler) Courses(requestContext *gin.Context) {
	listEndpoint(handler.service.Courses, "domainId", "pathId", "level")(requestContext)
}

// Course returns one published course and its outline.
func (handler *PublicCatalogHandler) Course(requestContext *gin.Context) {
	detailEndpoint(handler.service.Course, true)(requestContext)
}

// Lesson returns one published lesson.
func (handler *PublicCatalogHandler) Lesson(requestContext *gin.Context) {
	detailEndpoint(func(ctx context.Context, identifier dto.Identifier, locale string) (dto.Lesson, error) {
		return handler.service.Lesson(ctx, identifier.Value, locale)
	}, false)(requestContext)
}

// Examples lists published lesson examples.
func (handler *PublicCatalogHandler) Examples(requestContext *gin.Context) {
	listEndpoint(handler.service.Examples, "type", "category")(requestContext)
}

func listEndpoint[T any](
	queryData func(context.Context, dto.ListQuery) (dto.Page[T], error), filters ...string,
) gin.HandlerFunc {
	return func(requestContext *gin.Context) {
		listQuery, err := service.ListQuery(requestContext.Request.URL.RawQuery, filters...)
		if err != nil {
			writeError(requestContext, err)
			return
		}

		ctx, cancel := context.WithTimeout(requestContext.Request.Context(), readTimeout)
		defer cancel()
		result, err := queryData(ctx, listQuery)
		if err != nil {
			writeError(requestContext, err)
			return
		}

		writePublicJSON(requestContext, result)
	}
}

func detailEndpoint[T any](
	queryData func(context.Context, dto.Identifier, string) (T, error), allowSlug bool,
) gin.HandlerFunc {
	return func(requestContext *gin.Context) {
		identifier, locale, err := service.DetailQuery(
			requestContext.Request.URL.RawQuery, requestContext.Param("id"), allowSlug,
		)
		if err != nil {
			writeError(requestContext, err)
			return
		}

		ctx, cancel := context.WithTimeout(requestContext.Request.Context(), readTimeout)
		defer cancel()
		result, err := queryData(ctx, identifier, locale)
		if err != nil {
			writeError(requestContext, err)
			return
		}

		writePublicJSON(requestContext, result)
	}
}

func writePublicJSON(c *gin.Context, result any) {
	body, err := json.Marshal(response.SuccessBody(result, http.StatusOK))
	if err != nil {
		writeError(c, err)
		return
	}
	if len(body) > maxResponseBytes {
		writeError(c, service.ErrDetailTooLarge)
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
	case errors.Is(err, service.ErrDetailTooLarge):
		response.Error(c, http.StatusServiceUnavailable, "CATALOG_DETAIL_TOO_LARGE", "Catalog detail is unavailable")
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		response.Error(c, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", "Catalog is unavailable")
	default:
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	}
}
