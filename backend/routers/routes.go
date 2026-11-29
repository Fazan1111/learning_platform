package routers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	authHandler "aipath/backend/internal/auth/handler"
	catalogHandler "aipath/backend/internal/catalog/handler"
	catalogRepo "aipath/backend/internal/catalog/repo"
	"aipath/backend/internal/health/handler"
	"aipath/backend/internal/health/repo"
	"aipath/backend/internal/health/service"
	learningHandler "aipath/backend/internal/learning/handler"
	"aipath/backend/shared/response"
)

// Option enables additional routes on a router.
type Option func(*gin.Engine)

// WithPublicCatalog wires the read-only catalog to PostgreSQL.
func WithPublicCatalog(db *gorm.DB) Option {
	return func(router *gin.Engine) {
		catalogHandler.RegisterPublic(router.Group("/api/v1"), catalogRepo.NewPublic(db))
	}
}

// WithAuthentication registers browser authentication only when explicitly enabled by configuration.
func WithAuthentication(auth *authHandler.Handler) Option {
	return func(router *gin.Engine) {
		api := router.Group("/api/v1")
		auth.Register(api)
	}
}

// WithLearnerState registers authenticated progress, path-following, and bookmark operations.
func WithLearnerState(auth *authHandler.Handler, state *learningHandler.State) Option {
	return func(router *gin.Engine) {
		state.Register(router.Group("/api/v1"), auth.RequireUser(), auth.RequireCSRF())
	}
}

// New builds the HTTP router with bounded checks for its readiness dependencies.
func New(
	production bool,
	databasePing, redisPing func(context.Context) error,
	options ...Option,
) (*gin.Engine, error) {
	router := gin.New()
	if err := router.SetTrustedProxies(nil); err != nil {
		return nil, err
	}

	router.Use(func(c *gin.Context) {
		startedAt := time.Now()
		requestID := make([]byte, 16)
		if _, err := rand.Read(requestID); err != nil {
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}

		c.Header("X-Request-ID", hex.EncodeToString(requestID))
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		c.Header("Cache-Control", "no-store")
		if production {
			c.Header("Strict-Transport-Security", "max-age=31536000")
		}
		c.Next()

		attributes := []any{
			"method", c.Request.Method,
			"route", requestRoute(c),
			"status", c.Writer.Status(),
			"response_bytes", c.Writer.Size(),
			"duration_ms", time.Since(startedAt).Milliseconds(),
			"request_id", c.Writer.Header().Get("X-Request-ID"),
		}
		switch status := c.Writer.Status(); {
		case status >= http.StatusInternalServerError:
			slog.ErrorContext(c.Request.Context(), "http request completed", attributes...)
		case status >= http.StatusBadRequest:
			slog.WarnContext(c.Request.Context(), "http request completed", attributes...)
		default:
			slog.InfoContext(c.Request.Context(), "http request completed", attributes...)
		}
	})

	router.Use(gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, _ any) {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	}))

	dependencies := repo.NewDependencies(databasePing, redisPing)
	health := handler.NewHealth(service.NewHealth(dependencies))
	router.GET("/health/live", health.Live)
	router.GET("/health/ready", health.Ready)

	for _, option := range options {
		option(router)
	}

	return router, nil
}

func requestRoute(c *gin.Context) string {
	if route := c.FullPath(); route != "" {
		return route
	}
	return "unmatched"
}
