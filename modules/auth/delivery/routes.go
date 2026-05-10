package delivery

import (
	"github.com/gin-gonic/gin"
	"github.com/helkore/rutas-backend/core/jwt"
	"github.com/helkore/rutas-backend/core/middleware"
)

// RegisterRoutes registra las rutas del módulo auth.
// publicGroup no requiere autenticación; privateGroup sí.
func RegisterRoutes(publicGroup, privateGroup *gin.RouterGroup, h *Handler, jwtSvc *jwt.Service) {
	publicGroup.POST("/auth/login", h.Login)
	publicGroup.POST("/auth/register", h.Register)

	auth := privateGroup.Group("/auth")
	auth.Use(middleware.Auth(jwtSvc))
	{
		auth.POST("/logout", h.Logout)
		auth.GET("/me", h.Me)
	}
}
