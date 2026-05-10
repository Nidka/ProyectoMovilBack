package delivery

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/helkore/rutas-backend/core/apperror"
	"github.com/helkore/rutas-backend/core/middleware"
	"github.com/helkore/rutas-backend/modules/telemetria/application"
	ws "github.com/helkore/rutas-backend/modules/telemetria/delivery/websocket"
	shared "github.com/helkore/rutas-backend/shared/domain"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Handler struct {
	uc  *application.UseCase
	hub *ws.Hub
}

func NewHandler(uc *application.UseCase, hub *ws.Hub) *Handler {
	return &Handler{uc, hub}
}

// Record godoc
//
//	@Summary		Registrar posición GPS
//	@Description	El conductor envía coordenadas GPS que se persisten y transmiten vía WebSocket.
//	@Tags			Telemetría
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int							true	"ID de la jornada"
//	@Param			body	body		application.RecordInput		true	"Datos de telemetría"
//	@Success		201		{object}	map[string]interface{}
//	@Failure		400		{object}	apperror.ErrorResponse
//	@Failure		403		{object}	apperror.ErrorResponse
//	@Router			/jornadas/{id}/telemetria [post]
func (h *Handler) Record(c *gin.Context) {
	if middleware.GetRolID(c) != shared.RolConductor {
		c.JSON(http.StatusForbidden, gin.H{"error": "solo conductores pueden registrar telemetría"})
		return
	}
	jornadaID, err := apperror.ParseID(c.Param("id"))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	var in application.RecordInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	in.JornadaID = jornadaID
	t, err := h.uc.Record(c.Request.Context(), in)
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, t)
}

// List godoc
//
//	@Summary		Historial de telemetría
//	@Description	Devuelve los últimos N puntos GPS de la jornada (máx. por query param limit).
//	@Tags			Telemetría
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int	true	"ID de la jornada"
//	@Param			limit	query		int	false	"Límite de registros (default 50)"
//	@Success		200		{array}		map[string]interface{}
//	@Failure		400		{object}	apperror.ErrorResponse
//	@Router			/jornadas/{id}/telemetria [get]
func (h *Handler) List(c *gin.Context) {
	jornadaID, err := apperror.ParseID(c.Param("id"))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	limit := 50
	if l, err := apperror.ParseID(c.Query("limit")); err == nil {
		limit = l
	}
	list, err := h.uc.ListByJornada(c.Request.Context(), jornadaID, limit)
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

// GetLatest godoc
//
//	@Summary		Última posición GPS
//	@Description	Devuelve el punto GPS más reciente de la jornada.
//	@Tags			Telemetría
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ID de la jornada"
//	@Success		200	{object}	map[string]interface{}
//	@Failure		404	{object}	apperror.ErrorResponse
//	@Router			/jornadas/{id}/telemetria/latest [get]
func (h *Handler) GetLatest(c *gin.Context) {
	jornadaID, err := apperror.ParseID(c.Param("id"))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	t, err := h.uc.GetLatest(c.Request.Context(), jornadaID)
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, t)
}

// Subscribe godoc
//
//	@Summary		Stream GPS en tiempo real (WebSocket)
//	@Description	Actualiza la posición en tiempo real vía WebSocket. Envía pings cada 54 s; cierra si no hay pong.
//	@Tags			Telemetría
//	@Security		BearerAuth
//	@Param			id	path	int	true	"ID de la jornada"
//	@Router			/jornadas/{id}/telemetria/stream [get]
func (h *Handler) Subscribe(c *gin.Context) {
	jornadaID, err := apperror.ParseID(c.Param("id"))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	h.hub.ServeWS(jornadaID, conn)
}
