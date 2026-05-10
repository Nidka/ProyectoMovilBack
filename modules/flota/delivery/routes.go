package delivery

import (
	"github.com/gin-gonic/gin"
	"github.com/helkore/rutas-backend/core/middleware"
	"github.com/helkore/rutas-backend/shared/domain"
)

func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	g := rg.Group("/flota")
	{
		g.GET("", h.List)
		g.POST("", middleware.RequireRol(domain.RolAdministrador), h.Create)
		g.GET("/:id", h.GetByID)
		g.PUT("/:id", middleware.RequireRol(domain.RolAdministrador), h.Update)
	}
}
