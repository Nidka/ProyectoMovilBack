package delivery

import (
	"github.com/gin-gonic/gin"
	"github.com/helkore/rutas-backend/core/middleware"
	"github.com/helkore/rutas-backend/shared/domain"
)

// RegisterRoutes registra las rutas HTTP del módulo ruta.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	// Rutas
	r := rg.Group("/rutas")
	{
		r.GET("", h.ListRutas)
		r.POST("", middleware.RequireRol(domain.RolAdministrador), h.CreateRuta)
		r.GET("/:id", h.GetRuta)
		r.PUT("/:id", middleware.RequireRol(domain.RolAdministrador), h.UpdateRuta)
		r.POST("/:id/paraderos", middleware.RequireRol(domain.RolAdministrador), h.AddParadero)
		r.DELETE("/:id/paraderos/:paradero_id", middleware.RequireRol(domain.RolAdministrador), h.RemoveParadero)
	}
	// Paraderos
	p := rg.Group("/paraderos")
	{
		p.GET("", h.ListParaderos)
		p.POST("", middleware.RequireRol(domain.RolAdministrador), h.CreateParadero)
	}
}
