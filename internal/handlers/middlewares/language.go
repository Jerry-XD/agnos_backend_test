package middlewares

import (
	"strings"

	"agnos_backend_test/internal/core/appcontext"

	"github.com/gin-gonic/gin"
)

// Language resolves the locale from Accept-Language (default "th").
func Language() gin.HandlerFunc {
	return func(c *gin.Context) {
		locale := "th"
		if h := c.GetHeader("Accept-Language"); h != "" {
			lang := strings.ToLower(strings.TrimSpace(strings.Split(h, ",")[0]))
			if strings.HasPrefix(lang, "en") {
				locale = "en"
			}
		}
		c.Set(appcontext.LangKey, locale)
		c.Next()
	}
}
