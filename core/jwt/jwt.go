package jwt

import (
	"fmt"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/helkore/rutas-backend/shared/domain"
)

type Claims struct {
	SesionID      uuid.UUID   `json:"sesion_id"`
	UsuarioID     uuid.UUID   `json:"usuario_id"`
	UniversidadID uuid.UUID   `json:"universidad_id"`
	RolID         domain.RolID `json:"rol_id"`
	gojwt.RegisteredClaims
}

type Service struct {
	secret []byte
}

func NewService(secret string) *Service {
	return &Service{secret: []byte(secret)}
}

func (s *Service) Generate(sesionID, usuarioID, universidadID uuid.UUID, rolID domain.RolID) (string, error) {
	claims := Claims{
		SesionID:      sesionID,
		UsuarioID:     usuarioID,
		UniversidadID: universidadID,
		RolID:         rolID,
		RegisteredClaims: gojwt.RegisteredClaims{
			ExpiresAt: gojwt.NewNumericDate(time.Now().Add(8 * time.Hour)),
			IssuedAt:  gojwt.NewNumericDate(time.Now()),
		},
	}
	token := gojwt.NewWithClaims(gojwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}

func (s *Service) Validate(tokenStr string) (*Claims, error) {
	token, err := gojwt.ParseWithClaims(tokenStr, &Claims{}, func(t *gojwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*gojwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("método de firma inesperado")
		}
		return s.secret, nil
	})
	if err != nil || !token.Valid {
		return nil, fmt.Errorf("token inválido")
	}
	return token.Claims.(*Claims), nil
}
