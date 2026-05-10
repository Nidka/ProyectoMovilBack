package delivery

import (
	"github.com/gin-gonic/gin"
	"github.com/helkore/rutas-backend/core/middleware"
	"github.com/helkore/rutas-backend/shared/domain"
)

func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	g := rg.Group("/jornadas")
	{
		g.GET("", middleware.RequireRol(domain.RolAdministrador, domain.RolConductor), h.List)
		g.POST("", middleware.RequireRol(domain.RolConductor), h.Start)
		g.GET("/activa", middleware.RequireRol(domain.RolConductor), h.GetActiva)
		g.GET("/:id", h.GetByID)
		g.PUT("/:id/fin", middleware.RequireRol(domain.RolConductor, domain.RolAdministrador), h.End)
		g.GET("/:id/auditoria", middleware.RequireRol(domain.RolAdministrador), h.ListAuditoria)
	}
}
