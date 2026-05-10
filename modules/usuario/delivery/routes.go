package delivery

import (
	"github.com/gin-gonic/gin"
	"github.com/helkore/rutas-backend/core/middleware"
	"github.com/helkore/rutas-backend/shared/domain"
)

// RegisterRoutes registra las rutas HTTP del módulo usuario.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	g := rg.Group("/usuarios")
	{
		g.GET("", middleware.RequireRol(domain.RolAdministrador), h.List)
		g.POST("", middleware.RequireRol(domain.RolAdministrador), h.Create)
		g.GET("/:id", h.GetByID)
		g.DELETE("/:id", middleware.RequireRol(domain.RolAdministrador), h.Delete)
		g.GET("/:id/estudiante", h.GetEstudiante)
	}
	rg.GET("/conductores",
		middleware.RequireRol(domain.RolAdministrador, domain.RolConductor),
		h.ListConductores)
}
