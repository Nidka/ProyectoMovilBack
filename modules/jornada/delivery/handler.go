// Package delivery es el adaptador HTTP del módulo jornada.
package delivery

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/helkore/rutas-backend/core/apperror"
	"github.com/helkore/rutas-backend/core/middleware"
	"github.com/helkore/rutas-backend/modules/jornada/application"
	shared "github.com/helkore/rutas-backend/shared/domain"
)

type Handler struct{ uc *application.UseCase }

func NewHandler(uc *application.UseCase) *Handler { return &Handler{uc} }

// Start godoc
//
//	@Summary		Iniciar jornada
//	@Description	El conductor inicia su jornada de trabajo indicando la unidad y ruta asignadas.
//	@Tags			Jornadas
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		application.StartInput	true	"Datos de inicio de jornada"
//	@Success		201		{object}	map[string]interface{}
//	@Failure		400		{object}	apperror.ErrorResponse
//	@Failure		403		{object}	apperror.ErrorResponse
//	@Failure		409		{object}	apperror.ErrorResponse	"Ya existe una jornada activa"
//	@Router			/jornadas [post]
func (h *Handler) Start(c *gin.Context) {
	if middleware.GetRolID(c) != shared.RolConductor {
		c.JSON(http.StatusForbidden, gin.H{"error": "solo conductores pueden iniciar jornada"})
		return
	}
	var in application.StartInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	in.ConductorID = middleware.GetUsuarioID(c)
	j, err := h.uc.Start(c.Request.Context(), in)
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, j)
}

// End godoc
//
//	@Summary		Finalizar jornada
//	@Description	Marca la jornada como finalizada (activa=false) y registra la hora de fin.
//	@Tags			Jornadas
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ID de la jornada"
//	@Success		200	{object}	map[string]string
//	@Failure		400	{object}	apperror.ErrorResponse
//	@Failure		404	{object}	apperror.ErrorResponse
//	@Router			/jornadas/{id}/fin [put]
func (h *Handler) End(c *gin.Context) {
	id, err := apperror.ParseID(c.Param("id"))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	if err := h.uc.End(c.Request.Context(), id); err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "jornada finalizada"})
}

// GetActiva godoc
//
//	@Summary		Jornada activa del conductor
//	@Description	Devuelve la jornada en curso del conductor autenticado.
//	@Tags			Jornadas
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	map[string]interface{}
//	@Failure		404	{object}	apperror.ErrorResponse	"Sin jornada activa"
//	@Router			/jornadas/activa [get]
func (h *Handler) GetActiva(c *gin.Context) {
	j, err := h.uc.GetActivaByConductor(c.Request.Context(), middleware.GetUsuarioID(c))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, j)
}

// List godoc
//
//	@Summary		Listar jornadas
//	@Description	Devuelve las jornadas de la universidad. Filtro opcional: ?activas=true.
//	@Tags			Jornadas
//	@Produce		json
//	@Security		BearerAuth
//	@Param			activas	query		bool	false	"Solo jornadas activas"
//	@Success		200		{array}		map[string]interface{}
//	@Failure		401		{object}	apperror.ErrorResponse
//	@Router			/jornadas [get]
func (h *Handler) List(c *gin.Context) {
	soloActivas := c.Query("activas") == "true"
	list, err := h.uc.List(c.Request.Context(), middleware.GetUniversidadID(c), soloActivas)
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

// GetByID godoc
//
//	@Summary		Obtener jornada por ID
//	@Description	Devuelve los datos de una jornada específica.
//	@Tags			Jornadas
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ID de la jornada"
//	@Success		200	{object}	map[string]interface{}
//	@Failure		400	{object}	apperror.ErrorResponse
//	@Failure		404	{object}	apperror.ErrorResponse
//	@Router			/jornadas/{id} [get]
func (h *Handler) GetByID(c *gin.Context) {
	id, err := apperror.ParseID(c.Param("id"))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	j, err := h.uc.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, j)
}

// ListAuditoria godoc
//
//	@Summary		Log de auditoría de una jornada
//	@Description	Devuelve todos los eventos registrados para la jornada. Solo administradores.
//	@Tags			Jornadas
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ID de la jornada"
//	@Success		200	{array}		map[string]interface{}
//	@Failure		400	{object}	apperror.ErrorResponse
//	@Failure		403	{object}	apperror.ErrorResponse
//	@Router			/jornadas/{id}/auditoria [get]
func (h *Handler) ListAuditoria(c *gin.Context) {
	jornadaID, err := apperror.ParseID(c.Param("id"))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	list, err := h.uc.ListAuditoria(c.Request.Context(), jornadaID)
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}
