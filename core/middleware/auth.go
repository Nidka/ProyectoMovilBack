package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/helkore/rutas-backend/core/jwt"
	"github.com/helkore/rutas-backend/shared/domain"
)

const (
	KeySesionID      = "sesion_id"
	KeyUsuarioID     = "usuario_id"
	KeyUniversidadID = "universidad_id"
	KeyRolID         = "rol_id"
)

// Auth valida el JWT y puebla el contexto con las claims.
func Auth(jwtSvc *jwt.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token requerido"})
			return
		}
		claims, err := jwtSvc.Validate(strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token inválido"})
			return
		}
		c.Set(KeySesionID, claims.SesionID)
		c.Set(KeyUsuarioID, claims.UsuarioID)
		c.Set(KeyUniversidadID, claims.UniversidadID)
		c.Set(KeyRolID, claims.RolID)
		c.Next()
	}
}

// RequireRol rechaza la petición si el rol del usuario no está en la lista permitida.
func RequireRol(roles ...domain.RolID) gin.HandlerFunc {
	set := make(map[domain.RolID]bool, len(roles))
	for _, r := range roles {
		set[r] = true
	}
	return func(c *gin.Context) {
		if !set[GetRolID(c)] {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "acceso denegado"})
			return
		}
		c.Next()
	}
}

func GetSesionID(c *gin.Context) uuid.UUID {
	v, _ := c.Get(KeySesionID)
	id, _ := v.(uuid.UUID)
	return id
}

func GetUsuarioID(c *gin.Context) uuid.UUID {
	v, _ := c.Get(KeyUsuarioID)
	id, _ := v.(uuid.UUID)
	return id
}

func GetUniversidadID(c *gin.Context) uuid.UUID {
	v, _ := c.Get(KeyUniversidadID)
	id, _ := v.(uuid.UUID)
	return id
}

func GetRolID(c *gin.Context) domain.RolID {
	v, _ := c.Get(KeyRolID)
	id, _ := v.(domain.RolID)
	return id
}
