// Package delivery es el adaptador HTTP del módulo flota.
package delivery

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/helkore/rutas-backend/core/apperror"
	"github.com/helkore/rutas-backend/core/middleware"
	"github.com/helkore/rutas-backend/modules/flota/application"
)

type Handler struct{ uc *application.UseCase }

func NewHandler(uc *application.UseCase) *Handler { return &Handler{uc} }

// Create godoc
//
//	@Summary		Crear unidad de transporte
//	@Description	Registra un nuevo bus/unidad en la flota de la universidad. Solo administradores.
//	@Tags			Flota
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		FlotaCreateRequest	true	"Datos de la unidad"
//	@Success		201		{object}	map[string]interface{}
//	@Failure		400		{object}	apperror.ErrorResponse
//	@Failure		401		{object}	apperror.ErrorResponse
//	@Failure		403		{object}	apperror.ErrorResponse
//	@Router			/flota [post]
func (h *Handler) Create(c *gin.Context) {
	var in application.CreateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	in.UniversidadID = middleware.GetUniversidadID(c)
	u, err := h.uc.Create(c.Request.Context(), in)
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, u)
}

// List godoc
//
//	@Summary		Listar flota
//	@Description	Devuelve todas las unidades de transporte de la universidad.
//	@Tags			Flota
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{array}		map[string]interface{}
//	@Failure		401	{object}	apperror.ErrorResponse
//	@Router			/flota [get]
func (h *Handler) List(c *gin.Context) {
	list, err := h.uc.List(c.Request.Context(), middleware.GetUniversidadID(c))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

// GetByID godoc
//
//	@Summary		Obtener unidad por ID
//	@Description	Devuelve los datos de una unidad de transporte.
//	@Tags			Flota
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ID de la unidad"
//	@Success		200	{object}	map[string]interface{}
//	@Failure		400	{object}	apperror.ErrorResponse
//	@Failure		404	{object}	apperror.ErrorResponse
//	@Router			/flota/{id} [get]
func (h *Handler) GetByID(c *gin.Context) {
	id, err := apperror.ParseID(c.Param("id"))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	u, err := h.uc.GetByID(c.Request.Context(), id, middleware.GetUniversidadID(c))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, u)
}

// Update godoc
//
//	@Summary		Actualizar unidad
//	@Description	Modifica los datos de una unidad de transporte existente. Solo administradores.
//	@Tags			Flota
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int						true	"ID de la unidad"
//	@Param			body	body		FlotaUpdateRequest	true	"Campos a actualizar"
//	@Success		200		{object}	map[string]string
//	@Failure		400		{object}	apperror.ErrorResponse
//	@Failure		404		{object}	apperror.ErrorResponse
//	@Router			/flota/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	id, err := apperror.ParseID(c.Param("id"))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	var in application.UpdateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	in.ID = id
	if err := h.uc.Update(c.Request.Context(), in); err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "unidad actualizada"})
}
