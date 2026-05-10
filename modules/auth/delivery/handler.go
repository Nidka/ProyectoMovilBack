// Package delivery es el adaptador HTTP de entrada del módulo auth.
package delivery

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/helkore/rutas-backend/core/apperror"
	"github.com/helkore/rutas-backend/core/middleware"
	"github.com/helkore/rutas-backend/modules/auth/application"
)

type Handler struct{ uc *application.UseCase }

func NewHandler(uc *application.UseCase) *Handler { return &Handler{uc} }

// Login godoc
//
//	@Summary		Iniciar sesión
//	@Description	Autentica al usuario con slug de universidad, correo y contraseña; devuelve un JWT.
//	@Tags			Auth
//	@Accept			json
//	@Produce		json
//	@Param			body	body		application.LoginInput	true	"Credenciales"
//	@Success		200		{object}	application.LoginOutput
//	@Failure		400		{object}	apperror.ErrorResponse
//	@Failure		401		{object}	apperror.ErrorResponse
//	@Router			/auth/login [post]
func (h *Handler) Login(c *gin.Context) {
	var in application.LoginInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	out, err := h.uc.Login(c.Request.Context(), in)
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, out)
}

// Register godoc
//
//	@Summary		Registrarse
//	@Description	Crea una cuenta de estudiante (rol_id=1) o conductor (rol_id=2) y devuelve un JWT listo para usar. No requiere autenticación previa.
//	@Tags			Auth
//	@Accept			json
//	@Produce		json
//	@Param			body	body		application.RegisterInput	true	"Datos de registro"
//	@Success		201		{object}	application.LoginOutput
//	@Failure		400		{object}	apperror.ErrorResponse
//	@Failure		404		{object}	apperror.ErrorResponse
//	@Failure		409		{object}	apperror.ErrorResponse	"Correo ya registrado"
//	@Router			/auth/register [post]
func (h *Handler) Register(c *gin.Context) {
	var in application.RegisterInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	out, err := h.uc.Register(c.Request.Context(), in)
	if err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, out)
}

// Logout godoc
//
//	@Summary		Cerrar sesión
//	@Description	Revoca la sesión activa del token JWT enviado.
//	@Tags			Auth
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	map[string]string
//	@Failure		401	{object}	apperror.ErrorResponse
//	@Router			/auth/logout [post]
func (h *Handler) Logout(c *gin.Context) {
	sesionID := middleware.GetSesionID(c)
	if err := h.uc.Logout(c.Request.Context(), sesionID); err != nil {
		c.JSON(apperror.HTTPCode(err), gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "sesión cerrada"})
}

// Me godoc
//
//	@Summary		Datos del usuario autenticado
//	@Description	Devuelve el ID de usuario, universidad, rol y sesión extraídos del JWT.
//	@Tags			Auth
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	map[string]interface{}
//	@Failure		401	{object}	apperror.ErrorResponse
//	@Router			/auth/me [get]
func (h *Handler) Me(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"usuario_id":     middleware.GetUsuarioID(c),
		"universidad_id": middleware.GetUniversidadID(c),
		"rol_id":         middleware.GetRolID(c),
		"sesion_id":      middleware.GetSesionID(c),
	})
}
