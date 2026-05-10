// Package delivery es el adaptador HTTP del módulo ruta.
package delivery

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/helkore/rutas-backend/core/apperror"
	"github.com/helkore/rutas-backend/core/middleware"
	"github.com/helkore/rutas-backend/modules/ruta/application"
)

type Handler struct{ uc *application.UseCase }

func NewHandler(uc *application.UseCase) *Handler { return &Handler{uc} }

// CreateRuta godoc
//
//	@Summary		Crear ruta
//	@Description	Registra una nueva ruta de bus con trazado GeoJSON opcional. Solo administradores.
//	@Tags			Rutas
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		application.CreateRutaInput	true	"Datos de la ruta"
//	@Success		201		{object}	map[string]interface{}
//	@Failure		400		{object}	apperror.ErrorResponse
//	@Failure		401		{object}	apperror.ErrorResponse
//	@Failure		403		{object}	apperror.ErrorResponse
//	@Router			/rutas [post]
func (h *Handler) CreateRuta(c *gin.Context) {
	var in application.CreateRutaInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	in.UniversidadID = middleware.GetUniversidadID(c)
	r, err := h.uc.CreateRuta(c.Request.Context(), in)
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, r)
}

// ListRutas godoc
//
//	@Summary		Listar rutas
//	@Description	Devuelve todas las rutas activas de la universidad.
//	@Tags			Rutas
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{array}		map[string]interface{}
//	@Failure		401	{object}	apperror.ErrorResponse
//	@Router			/rutas [get]
func (h *Handler) ListRutas(c *gin.Context) {
	list, err := h.uc.ListRutas(c.Request.Context(), middleware.GetUniversidadID(c))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

// GetRuta godoc
//
//	@Summary		Obtener ruta con paraderos
//	@Description	Devuelve una ruta con su trazado GeoJSON y la lista ordenada de paraderos.
//	@Tags			Rutas
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ID de la ruta"
//	@Success		200	{object}	map[string]interface{}
//	@Failure		400	{object}	apperror.ErrorResponse
//	@Failure		404	{object}	apperror.ErrorResponse
//	@Router			/rutas/{id} [get]
func (h *Handler) GetRuta(c *gin.Context) {
	id, err := apperror.ParseID(c.Param("id"))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	r, err := h.uc.GetRuta(c.Request.Context(), id, middleware.GetUniversidadID(c))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, r)
}

// UpdateRuta godoc
//
//	@Summary		Actualizar ruta
//	@Description	Modifica nombre, color y margen de geofencing de una ruta. Solo administradores.
//	@Tags			Rutas
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int							true	"ID de la ruta"
//	@Param			body	body		application.UpdateRutaInput	true	"Campos a actualizar"
//	@Success		200		{object}	map[string]string
//	@Failure		400		{object}	apperror.ErrorResponse
//	@Failure		404		{object}	apperror.ErrorResponse
//	@Router			/rutas/{id} [put]
func (h *Handler) UpdateRuta(c *gin.Context) {
	id, err := apperror.ParseID(c.Param("id"))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	var in application.UpdateRutaInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	in.ID = id
	if err := h.uc.UpdateRuta(c.Request.Context(), in); err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "ruta actualizada"})
}

// AddParadero godoc
//
//	@Summary		Agregar paradero a ruta
//	@Description	Vincula un paradero existente a la ruta en el orden indicado. Solo administradores.
//	@Tags			Rutas
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int					true	"ID de la ruta"
//	@Param			body	body		object				true	"paradero_id y orden"
//	@Success		200		{object}	map[string]string
//	@Failure		400		{object}	apperror.ErrorResponse
//	@Router			/rutas/{id}/paraderos [post]
func (h *Handler) AddParadero(c *gin.Context) {
	rutaID, err := apperror.ParseID(c.Param("id"))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	var body struct {
		ParaderoID int   `json:"paradero_id" binding:"required"`
		Orden      int16 `json:"orden"       binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.uc.AddParaderoARuta(c.Request.Context(), rutaID, body.ParaderoID, body.Orden); err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "paradero agregado"})
}

// RemoveParadero godoc
//
//	@Summary		Quitar paradero de ruta
//	@Description	Desvincula un paradero de la ruta. Solo administradores.
//	@Tags			Rutas
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id			path		int	true	"ID de la ruta"
//	@Param			paradero_id	path		int	true	"ID del paradero"
//	@Success		200			{object}	map[string]string
//	@Failure		400			{object}	apperror.ErrorResponse
//	@Router			/rutas/{id}/paraderos/{paradero_id} [delete]
func (h *Handler) RemoveParadero(c *gin.Context) {
	rutaID, err := apperror.ParseID(c.Param("id"))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	paraderoID, err := apperror.ParseID(c.Param("paradero_id"))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	if err := h.uc.RemoveParaderoDeRuta(c.Request.Context(), rutaID, paraderoID); err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "paradero removido"})
}

// CreateParadero godoc
//
//	@Summary		Crear paradero
//	@Description	Registra un paradero con coordenadas PostGIS. Solo administradores.
//	@Tags			Paraderos
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		application.CreateParaderoInput	true	"Datos del paradero"
//	@Success		201		{object}	map[string]interface{}
//	@Failure		400		{object}	apperror.ErrorResponse
//	@Router			/paraderos [post]
func (h *Handler) CreateParadero(c *gin.Context) {
	var in application.CreateParaderoInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	in.UniversidadID = middleware.GetUniversidadID(c)
	p, err := h.uc.CreateParadero(c.Request.Context(), in)
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, p)
}

// ListParaderos godoc
//
//	@Summary		Listar paraderos
//	@Description	Devuelve todos los paraderos activos de la universidad con coordenadas.
//	@Tags			Paraderos
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{array}		map[string]interface{}
//	@Failure		401	{object}	apperror.ErrorResponse
//	@Router			/paraderos [get]
func (h *Handler) ListParaderos(c *gin.Context) {
	list, err := h.uc.ListParaderos(c.Request.Context(), middleware.GetUniversidadID(c))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}
