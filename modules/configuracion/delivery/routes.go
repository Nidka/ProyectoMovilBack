package delivery

import (
	"github.com/gin-gonic/gin"
	"github.com/helkore/rutas-backend/core/middleware"
	"github.com/helkore/rutas-backend/shared/domain"
)

func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	g := rg.Group("/configuracion")
	g.Use(middleware.RequireRol(domain.RolAdministrador))
	{
		g.GET("", h.List)
		g.GET("/:clave", h.Get)
		g.PUT("/:clave", h.Set)
	}
}
