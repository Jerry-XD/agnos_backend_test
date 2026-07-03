package staff

import (
	"agnos_backend_test/internal/core/appcontext"
	"agnos_backend_test/internal/handlers/render"
	"agnos_backend_test/internal/models"

	"github.com/gin-gonic/gin"
)

type Endpoint struct {
	svc Service
}

func NewEndpoint(svc Service) *Endpoint {
	return &Endpoint{svc: svc}
}

func (e *Endpoint) Create(c *gin.Context) {
	var req CreateRequest
	if err := appcontext.New(c).Bind(&req); err != nil {
		render.Error(c, err)
		return
	}
	if err := e.svc.Create(c.Request.Context(), &req); err != nil {
		render.Error(c, err)
		return
	}
	render.JSON(c, models.NewSuccessMessage())
}

func (e *Endpoint) Login(c *gin.Context) {
	var req LoginRequest
	if err := appcontext.New(c).Bind(&req); err != nil {
		render.Error(c, err)
		return
	}
	res, err := e.svc.Login(c.Request.Context(), &req)
	if err != nil {
		render.Error(c, err)
		return
	}
	render.JSON(c, res)
}
