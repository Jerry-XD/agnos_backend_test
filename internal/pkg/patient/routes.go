package patient

import "github.com/gin-gonic/gin"

// RegisterHISRoutes — public HIS lookup, no auth.
func RegisterHISRoutes(r gin.IRouter, ep *Endpoint) {
	g := r.Group("/his")
	g.GET("/patients/:id", ep.GetFromHIS)
}

// RegisterRoutes — patient search, requires the auth middleware passed via mw.
func RegisterRoutes(r gin.IRouter, ep *Endpoint, mw ...gin.HandlerFunc) {
	g := r.Group("/patient", mw...)
	g.GET("/search", ep.Search)
}
