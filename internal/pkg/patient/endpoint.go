package patient

import (
	"agnos_backend_test/internal/core/appcontext"
	"agnos_backend_test/internal/handlers/render"

	"github.com/gin-gonic/gin"
)

type Endpoint struct {
	svc Service
}

func NewEndpoint(svc Service) *Endpoint {
	return &Endpoint{svc: svc}
}

func (e *Endpoint) GetFromHIS(c *gin.Context) {
	var req HISSearchRequest
	if err := appcontext.New(c).Bind(&req); err != nil {
		render.Error(c, err)
		return
	}
	res, err := e.svc.GetFromHIS(c.Request.Context(), req.ID)
	if err != nil {
		render.Error(c, err)
		return
	}
	render.JSON(c, res)
}

func (e *Endpoint) Search(c *gin.Context) {
	ac := appcontext.New(c)
	var req SearchRequest
	if err := ac.Bind(&req); err != nil {
		render.Error(c, err)
		return
	}
	hospitalID, err := ac.HospitalID()
	if err != nil {
		render.Error(c, err)
		return
	}

	res, err := e.svc.Search(c.Request.Context(), hospitalID, &req)
	if err != nil {
		render.Error(c, err)
		return
	}
	render.JSON(c, res)
}
