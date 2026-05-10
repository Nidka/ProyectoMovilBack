// Package delivery es el adaptador de entrada (driving adapter) HTTP del módulo universidad.
package delivery

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/helkore/rutas-backend/core/apperror"
	"github.com/helkore/rutas-backend/modules/universidad/application"
)

type Handler struct{ uc *application.UseCase }

func NewHandler(uc *application.UseCase) *Handler { return &Handler{uc} }

// List godoc
//
//	@Summary		Listar universidades
//	@Description	Devuelve todas las universidades registradas. Solo administradores.
//	@Tags			Universidades
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{array}		UniversidadOutput
//	@Failure		401	{object}	apperror.ErrorResponse
//	@Failure		403	{object}	apperror.ErrorResponse
//	@Router			/universidades [get]
func (h *Handler) List(c *gin.Context) {
	list, err := h.uc.List(c.Request.Context())
	respond(c, list, err)
}

// Create godoc
//
//	@Summary		Crear universidad
//	@Description	Provisionamos un nuevo tenant con la función crear_universidad(). Solo administradores.
//	@Tags			Universidades
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		UniversidadCreateRequest	true	"Datos de la universidad"
//	@Success		201		{object}	UniversidadOutput
//	@Failure		400		{object}	apperror.ErrorResponse
//	@Failure		401		{object}	apperror.ErrorResponse
//	@Failure		403		{object}	apperror.ErrorResponse
//	@Router			/universidades [post]
func (h *Handler) Create(c *gin.Context) {
	var in application.CreateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	u, err := h.uc.Create(c.Request.Context(), in)
	respondCreated(c, u, err)
}

// GetByID godoc
//
//	@Summary		Obtener universidad por ID
//	@Description	Devuelve los datos de una universidad. Solo administradores.
//	@Tags			Universidades
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		string	true	"UUID de la universidad"
//	@Success		200	{object}	UniversidadOutput
//	@Failure		400	{object}	apperror.ErrorResponse
//	@Failure		401	{object}	apperror.ErrorResponse
//	@Failure		404	{object}	apperror.ErrorResponse
//	@Router			/universidades/{id} [get]
func (h *Handler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	u, err := h.uc.GetByID(c.Request.Context(), id)
	respond(c, u, err)
}

func respond(c *gin.Context, data interface{}, err error) {
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

func respondCreated(c *gin.Context, data interface{}, err error) {
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, data)
}
