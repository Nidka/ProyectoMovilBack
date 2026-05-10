package delivery

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/helkore/rutas-backend/core/apperror"
	"github.com/helkore/rutas-backend/core/middleware"
	"github.com/helkore/rutas-backend/modules/incidencia/application"
	"github.com/helkore/rutas-backend/modules/incidencia/domain"
)

type Handler struct{ uc *application.UseCase }

func NewHandler(uc *application.UseCase) *Handler { return &Handler{uc} }

// Report godoc
//
//	@Summary		Reportar incidencia
//	@Description	El conductor registra un evento durante la jornada.
//	@Tags			Incidencias
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		application.ReportInput	true	"Datos de la incidencia"
//	@Success		201		{object}	map[string]interface{}
//	@Failure		400		{object}	apperror.ErrorResponse
//	@Router			/incidencias [post]
func (h *Handler) Report(c *gin.Context) {
	var in application.ReportInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	i, err := h.uc.Report(c.Request.Context(), in)
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, i)
}

// ListAll godoc
//
//	@Summary		Listar todas las incidencias
//	@Description	Devuelve todas las incidencias de la universidad. Solo administradores.
//	@Tags			Incidencias
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{array}		map[string]interface{}
//	@Router			/incidencias [get]
func (h *Handler) ListAll(c *gin.Context) {
	list, err := h.uc.ListAll(c.Request.Context(), middleware.GetUniversidadID(c))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	if list == nil {
		list = []domain.Incidencia{}
	}
	c.JSON(http.StatusOK, list)
}

// GetByID godoc
//
//	@Summary		Obtener incidencia por ID
//	@Tags			Incidencias
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ID de la incidencia"
//	@Success		200	{object}	map[string]interface{}
//	@Router			/incidencias/{id} [get]
func (h *Handler) GetByID(c *gin.Context) {
	id, err := apperror.ParseID64(c.Param("id"))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	i, err := h.uc.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, i)
}

// Resolve godoc
//
//	@Summary		Resolver incidencia
//	@Tags			Incidencias
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ID de la incidencia"
//	@Success		200	{object}	map[string]string
//	@Router			/incidencias/{id}/resolver [put]
func (h *Handler) Resolve(c *gin.Context) {
	id, err := apperror.ParseID64(c.Param("id"))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	if err := h.uc.Resolve(c.Request.Context(), id); err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "incidencia resuelta"})
}

// ListByJornada godoc
//
//	@Summary		Incidencias de una jornada
//	@Tags			Incidencias
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ID de la jornada"
//	@Success		200	{array}		map[string]interface{}
//	@Router			/jornadas/{id}/incidencias [get]
func (h *Handler) ListByJornada(c *gin.Context) {
	jornadaID, err := apperror.ParseID(c.Param("id"))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	list, err := h.uc.ListByJornada(c.Request.Context(), jornadaID)
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	if list == nil {
		list = []domain.Incidencia{}
	}
	c.JSON(http.StatusOK, list)
}
