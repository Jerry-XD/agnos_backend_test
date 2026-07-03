package middlewares

import (
	"strings"

	"agnos_backend_test/internal/core/appcontext"
	"agnos_backend_test/internal/core/apperror"
	"agnos_backend_test/internal/core/token"
	"agnos_backend_test/internal/handlers/render"

	"github.com/gin-gonic/gin"
)

// Auth validates a Bearer JWT and stores the claims for handlers.
func Auth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			render.Error(c, apperror.ErrUnauthorized)
			c.Abort()
			return
		}

		claims, err := token.Parse(secret, strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			render.Error(c, apperror.ErrUnauthorized)
			c.Abort()
			return
		}

		c.Set(appcontext.UserKey, claims)
		c.Next()
	}
}
