package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// RoleMiddleware enforces role-based access control.
// To add a new role, update registration defaults and check here or build a map.
func RoleMiddleware(requiredRole string, log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, ok := c.Get("role")
		if !ok {
			log.Warn("missing role in context")
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}

		if role.(string) != requiredRole {
			log.Warn("insufficient role", zap.String("required", requiredRole), zap.String("actual", role.(string)))
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}

		c.Next()
	}
}
