package delivery

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/helkore/rutas-backend/core/apperror"
	"github.com/helkore/rutas-backend/modules/eta/application"
)

type Handler struct{ uc *application.UseCase }

func NewHandler(uc *application.UseCase) *Handler { return &Handler{uc} }

// Upsert godoc
//
//	@Summary		Actualizar ETA de un paradero
//	@Description	El conductor publica el tiempo estimado de llegada (segundos) al próximo paradero.
//	@Tags			ETA
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int						true	"ID de la jornada"
//	@Param			body	body		application.UpsertInput	true	"ETA a publicar"
//	@Success		200		{object}	map[string]string
//	@Failure		400		{object}	apperror.ErrorResponse
//	@Failure		403		{object}	apperror.ErrorResponse
//	@Router			/jornadas/{id}/eta [post]
func (h *Handler) Upsert(c *gin.Context) {
	jornadaID, err := apperror.ParseID(c.Param("id"))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	var in application.UpsertInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	in.JornadaID = jornadaID
	if err := h.uc.Upsert(c.Request.Context(), in); err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "eta actualizado"})
}

// GetByJornada godoc
//
//	@Summary		ETAs de una jornada
//	@Description	Devuelve el ETA actual hacia cada paradero de la jornada.
//	@Tags			ETA
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ID de la jornada"
//	@Success		200	{array}		map[string]interface{}
//	@Failure		400	{object}	apperror.ErrorResponse
//	@Router			/jornadas/{id}/eta [get]
func (h *Handler) GetByJornada(c *gin.Context) {
	jornadaID, err := apperror.ParseID(c.Param("id"))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	list, err := h.uc.GetByJornada(c.Request.Context(), jornadaID)
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

// GetForParadero godoc
//
//	@Summary		ETA hacia un paradero específico
//	@Description	Devuelve el tiempo estimado de llegada (en segundos) al paradero indicado.
//	@Tags			ETA
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id			path		int	true	"ID de la jornada"
//	@Param			paraderoID	path		int	true	"ID del paradero"
//	@Success		200			{object}	map[string]interface{}
//	@Failure		400			{object}	apperror.ErrorResponse
//	@Failure		404			{object}	apperror.ErrorResponse
//	@Router			/jornadas/{id}/eta/{paraderoID} [get]
func (h *Handler) GetForParadero(c *gin.Context) {
	jornadaID, err := apperror.ParseID(c.Param("id"))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	paraderoID, err := apperror.ParseID(c.Param("paraderoID"))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	e, err := h.uc.GetForParadero(c.Request.Context(), jornadaID, paraderoID)
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, e)
}
