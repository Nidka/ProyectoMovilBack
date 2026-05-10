package delivery

import (
	"github.com/gin-gonic/gin"
	"github.com/helkore/rutas-backend/core/middleware"
	"github.com/helkore/rutas-backend/shared/domain"
)

// RegisterRoutes registra todas las rutas HTTP del módulo universidad.
// Solo administradores pueden gestionar universidades.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	g := rg.Group("/universidades")
	g.Use(middleware.RequireRol(domain.RolAdministrador))
	{
		g.GET("", h.List)
		g.POST("", h.Create)
		g.GET("/:id", h.GetByID)
	}
}
