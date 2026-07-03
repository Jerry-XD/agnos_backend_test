package healthcheck

import "github.com/gin-gonic/gin"

func RegisterRoutes(r gin.IRouter, ep *Endpoint) {
	r.GET("/health_check", ep.Check)
}
