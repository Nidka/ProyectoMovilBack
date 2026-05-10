package delivery

import (
	"github.com/gin-gonic/gin"
	"github.com/helkore/rutas-backend/core/middleware"
	"github.com/helkore/rutas-backend/shared/domain"
)

func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	g := rg.Group("/jornadas/:id/eta")
	{
		g.POST("", middleware.RequireRol(domain.RolConductor), h.Upsert)
		g.GET("", h.GetByJornada)
		g.GET("/:paraderoID", h.GetForParadero)
	}
}
