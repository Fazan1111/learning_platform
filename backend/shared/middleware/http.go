// Package middleware contains HTTP concerns shared by feature modules.
package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"aipath/backend/pkg/response"
)

// RequestContext adds security headers, a request ID, and structured access logging.
func RequestContext(production bool) gin.HandlerFunc {
	return func(c *gin.Context) {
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
	}
}

// Recovery converts panics into the API's stable error shape.
func Recovery() gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, _ any) {
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	})
}

func requestRoute(c *gin.Context) string {
	if route := c.FullPath(); route != "" {
		return route
	}
	return "unmatched"
}
