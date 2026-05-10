package delivery

import (
	"github.com/gin-gonic/gin"
	"github.com/helkore/rutas-backend/core/middleware"
	"github.com/helkore/rutas-backend/shared/domain"
)

func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	rg.GET("/incidencias", middleware.RequireRol(domain.RolAdministrador), h.ListAll)
	rg.POST("/incidencias", middleware.RequireRol(domain.RolConductor), h.Report)
	rg.GET("/incidencias/:id", h.GetByID)
	rg.PUT("/incidencias/:id/resolver", middleware.RequireRol(domain.RolAdministrador), h.Resolve)
	rg.GET("/jornadas/:id/incidencias", h.ListByJornada)
}
