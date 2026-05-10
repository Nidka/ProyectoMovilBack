package delivery

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/helkore/rutas-backend/core/apperror"
	"github.com/helkore/rutas-backend/modules/configuracion/application"
)

type Handler struct{ uc *application.UseCase }

func NewHandler(uc *application.UseCase) *Handler { return &Handler{uc} }

// List godoc
//
//	@Summary		Listar configuraciones
//	@Description	Devuelve todos los parámetros del sistema. Solo administradores.
//	@Tags			Configuración
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{array}		map[string]interface{}
//	@Failure		401	{object}	apperror.ErrorResponse
//	@Failure		403	{object}	apperror.ErrorResponse
//	@Router			/configuracion [get]
func (h *Handler) List(c *gin.Context) {
	list, err := h.uc.List(c.Request.Context())
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

// Get godoc
//
//	@Summary		Obtener configuración por clave
//	@Description	Devuelve el valor de un parámetro del sistema. Solo administradores.
//	@Tags			Configuración
//	@Produce		json
//	@Security		BearerAuth
//	@Param			clave	path		string	true	"Clave de la configuración"
//	@Success		200		{object}	map[string]interface{}
//	@Failure		404		{object}	apperror.ErrorResponse
//	@Router			/configuracion/{clave} [get]
func (h *Handler) Get(c *gin.Context) {
	cfg, err := h.uc.Get(c.Request.Context(), c.Param("clave"))
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, cfg)
}

// Set godoc
//
//	@Summary		Actualizar configuración
//	@Description	Modifica el valor de un parámetro del sistema. Solo administradores.
//	@Tags			Configuración
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			clave	path		string				true	"Clave de la configuración"
//	@Param			body	body		object				true	"Nuevo valor"
//	@Success		200		{object}	map[string]string
//	@Failure		400		{object}	apperror.ErrorResponse
//	@Failure		404		{object}	apperror.ErrorResponse
//	@Router			/configuracion/{clave} [put]
func (h *Handler) Set(c *gin.Context) {
	var body struct {
		Valor string `json:"valor" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.uc.Set(c.Request.Context(), c.Param("clave"), body.Valor); err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "configuración actualizada"})
}
