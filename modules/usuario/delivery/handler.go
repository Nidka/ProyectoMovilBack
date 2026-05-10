// Package delivery es el adaptador HTTP de entrada del módulo usuario.
package delivery

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/helkore/rutas-backend/core/apperror"
	"github.com/helkore/rutas-backend/core/middleware"
	"github.com/helkore/rutas-backend/modules/usuario/application"
)

type Handler struct{ uc *application.UseCase }

func NewHandler(uc *application.UseCase) *Handler { return &Handler{uc} }

// Create godoc
//
//	@Summary		Crear usuario
//	@Description	Crea un usuario (estudiante, conductor o administrador) bajo la universidad del token.
//	@Tags			Usuarios
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		UsuarioCreateRequest	true	"Datos del usuario"
//	@Success		201		{object}	map[string]interface{}
//	@Failure		400		{object}	apperror.ErrorResponse
//	@Failure		401		{object}	apperror.ErrorResponse
//	@Failure		403		{object}	apperror.ErrorResponse
//	@Router			/usuarios [post]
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
//	@Summary		Listar usuarios
//	@Description	Devuelve todos los usuarios de la universidad del token. Solo administradores.
//	@Tags			Usuarios
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{array}		map[string]interface{}
//	@Failure		401	{object}	apperror.ErrorResponse
//	@Failure		403	{object}	apperror.ErrorResponse
//	@Router			/usuarios [get]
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
//	@Summary		Obtener usuario por ID
//	@Description	Devuelve los datos de un usuario por su UUID.
//	@Tags			Usuarios
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		string	true	"UUID del usuario"
//	@Success		200	{object}	map[string]interface{}
//	@Failure		400	{object}	apperror.ErrorResponse
//	@Failure		401	{object}	apperror.ErrorResponse
//	@Failure		404	{object}	apperror.ErrorResponse
//	@Router			/usuarios/{id} [get]
func (h *Handler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	u, err := h.uc.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, u)
}

// Delete godoc
//
//	@Summary		Desactivar usuario
//	@Description	Marca el usuario como inactivo (soft delete). Solo administradores.
//	@Tags			Usuarios
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		string	true	"UUID del usuario"
//	@Success		200	{object}	map[string]string
//	@Failure		400	{object}	apperror.ErrorResponse
//	@Failure		401	{object}	apperror.ErrorResponse
//	@Failure		404	{object}	apperror.ErrorResponse
//	@Router			/usuarios/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	if err := h.uc.Delete(c.Request.Context(), id); err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "usuario desactivado"})
}

// GetEstudiante godoc
//
//	@Summary		Perfil de estudiante
//	@Description	Devuelve el perfil extendido de un usuario con rol estudiante.
//	@Tags			Usuarios
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		string	true	"UUID del usuario"
//	@Success		200	{object}	map[string]interface{}
//	@Failure		400	{object}	apperror.ErrorResponse
//	@Failure		404	{object}	apperror.ErrorResponse
//	@Router			/usuarios/{id}/estudiante [get]
func (h *Handler) GetEstudiante(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	e, err := h.uc.GetEstudiante(c.Request.Context(), id)
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, e)
}

// ListConductores godoc
//
//	@Summary		Listar conductores
//	@Description	Devuelve todos los conductores activos de la universidad.
//	@Tags			Usuarios
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{array}		map[string]interface{}
//	@Failure		401	{object}	apperror.ErrorResponse
//	@Router			/conductores [get]
func (h *Handler) ListConductores(c *gin.Context) {
	list, err := h.uc.ListConductores(c.Request.Context(), middleware.GetUniversidadID(c))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}
