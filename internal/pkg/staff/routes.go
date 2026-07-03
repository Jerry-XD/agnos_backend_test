package staff

import "github.com/gin-gonic/gin"

// RegisterRoutes — staff endpoints are public (no auth).
func RegisterRoutes(r gin.IRouter, ep *Endpoint) {
	g := r.Group("/staff")
	g.POST("/create", ep.Create)
	g.POST("/login", ep.Login)
}
