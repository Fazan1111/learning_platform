// Package response writes the shared HTTP response envelopes.
package response

import "github.com/gin-gonic/gin"

// SuccessRes is the body of every successful JSON response.
type SuccessRes struct {
	Message    string `json:"message" example:"SUCCESS"`
	Data       any    `json:"data"`
	StatusCode int    `json:"status_code" example:"200"`
}

// ErrorRes is the stable body of every JSON error response.
type ErrorRes struct {
	Code       string `json:"code" example:"CATALOG_NOT_FOUND"`
	Message    string `json:"message" example:"Catalog item not found"`
	StatusCode int    `json:"status_code" example:"404"`
	RequestID  string `json:"requestId" example:"5f14c8df68e7431c9c14d816eb142bf4"`
}

// SuccessBody builds the shared success envelope for handlers that must marshal before writing.
func SuccessBody(data any, status int) SuccessRes {
	if data == nil {
		data = map[string]any{}
	}
	return SuccessRes{Message: "SUCCESS", Data: data, StatusCode: status}
}

// Success sends the shared API success envelope.
func Success(c *gin.Context, status int, data any) {
	c.JSON(status, SuccessBody(data, status))
}

// Error sends the shared API error envelope using the current request ID.
func Error(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, ErrorRes{
		Code:       code,
		Message:    message,
		StatusCode: status,
		RequestID:  c.Writer.Header().Get("X-Request-ID"),
	})
}
