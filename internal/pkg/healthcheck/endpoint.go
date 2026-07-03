package healthcheck

import (
	"agnos_backend_test/internal/handlers/render"

	"github.com/gin-gonic/gin"
)

type Endpoint struct {
	svc Service
}

func NewEndpoint(svc Service) *Endpoint {
	return &Endpoint{svc: svc}
}

func (e *Endpoint) Check(c *gin.Context) {
	res, err := e.svc.Check(c.Request.Context())
	if err != nil {
		render.Error(c, err)
		return
	}
	render.JSON(c, res)
}
