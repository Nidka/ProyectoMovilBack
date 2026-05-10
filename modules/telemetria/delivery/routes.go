package delivery

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	g := rg.Group("/jornadas/:id")
	{
		g.POST("/telemetria", h.Record)
		g.GET("/telemetria", h.List)
		g.GET("/telemetria/latest", h.GetLatest)
		g.GET("/telemetria/stream", h.Subscribe)
	}
}
