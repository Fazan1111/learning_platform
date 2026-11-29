package actor

import "github.com/gin-gonic/gin"

const userIDKey = "aipath.authenticated_user_id"

// SetUserID records the verified authenticated user for downstream protected handlers.
func SetUserID(c *gin.Context, userID string) {
	c.Set(userIDKey, userID)
}

// UserID returns the verified user ID established by authentication middleware.
func UserID(c *gin.Context) (string, bool) {
	value, exists := c.Get(userIDKey)
	userID, valid := value.(string)
	return userID, exists && valid && userID != ""
}
