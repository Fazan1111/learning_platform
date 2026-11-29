package response

import "github.com/gin-gonic/gin"

// Error sends the API error envelope using the current request ID.
func Error(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{
		"code":      code,
		"message":   message,
		"requestId": c.Writer.Header().Get("X-Request-ID"),
	})
}
