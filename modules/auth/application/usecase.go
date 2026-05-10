// Package application contiene los casos de uso del módulo auth.
package application

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/helkore/rutas-backend/core/apperror"
	"github.com/helkore/rutas-backend/core/jwt"
	"github.com/helkore/rutas-backend/modules/auth/domain"
	shared "github.com/helkore/rutas-backend/shared/domain"
	"golang.org/x/crypto/bcrypt"
)

type LoginInput struct {
	UniversidadSlug string `json:"universidad_slug" binding:"required"`
	Correo          string `json:"correo"           binding:"required,email"`
	Password        string `json:"password"         binding:"required,min=6"`
}

type LoginOutput struct {
	Token   string       `json:"token"`
	Sesion  domain.Sesion `json:"sesion"`
}

// UseCase orquesta la autenticación. Solo depende de puertos (interfaces).
type UseCase struct {
	univPort   domain.UniversidadPort
	usuarioPort domain.UsuarioPort
	sesionRepo domain.SesionRepository
	jwtSvc     *jwt.Service
}

func NewUseCase(
	univPort domain.UniversidadPort,
	usuarioPort domain.UsuarioPort,
	sesionRepo domain.SesionRepository,
	jwtSvc *jwt.Service,
) *UseCase {
	return &UseCase{univPort, usuarioPort, sesionRepo, jwtSvc}
}

func (uc *UseCase) Login(ctx context.Context, in LoginInput) (*LoginOutput, error) {
	univ, err := uc.univPort.GetBySlug(ctx, in.UniversidadSlug)
	if err != nil || !univ.Activa {
		return nil, apperror.ErrUnauthorized
	}

	usuario, err := uc.usuarioPort.GetAuthInfo(ctx, univ.ID, in.Correo)
	if err != nil || !usuario.Activo {
		return nil, apperror.ErrUnauthorized
	}

	if err := bcrypt.CompareHashAndPassword([]byte(usuario.PasswordHash), []byte(in.Password)); err != nil {
		return nil, apperror.ErrUnauthorized
	}

	sesion := &domain.Sesion{
		ID:        uuid.New(),
		UsuarioID: usuario.ID,
		EmitidoEn: time.Now(),
		ExpiraEn:  time.Now().Add(8 * time.Hour),
	}
	if err := uc.sesionRepo.Create(ctx, sesion); err != nil {
		return nil, apperror.ErrInternal
	}

	token, err := uc.jwtSvc.Generate(sesion.ID, usuario.ID, univ.ID, usuario.RolID)
	if err != nil {
		return nil, apperror.ErrInternal
	}

	return &LoginOutput{Token: token, Sesion: *sesion}, nil
}

func (uc *UseCase) Logout(ctx context.Context, sesionID uuid.UUID) error {
	return uc.sesionRepo.Revoke(ctx, sesionID)
}

// RegisterInput contiene los datos de auto-registro de un usuario.
type RegisterInput struct {
	UniversidadSlug string       `json:"universidad_slug" binding:"required"`
	RolID           shared.RolID `json:"rol_id"           binding:"required,oneof=1 2"`
	Nombres         string       `json:"nombres"          binding:"required"`
	Apellidos       string       `json:"apellidos"        binding:"required"`
	Correo          string       `json:"correo"           binding:"required,email"`
	Password        string       `json:"password"         binding:"required,min=6"`
	// Estudiante (rol_id=1)
	CodigoUPN string  `json:"codigo_upn"`
	Facultad  *string `json:"facultad"`
	// Conductor (rol_id=2)
	Licencia string  `json:"licencia"`
	Telefono *string `json:"telefono"`
}

// Register crea un usuario (estudiante o conductor) y devuelve un JWT listo para usar.
func (uc *UseCase) Register(ctx context.Context, in RegisterInput) (*LoginOutput, error) {
	univ, err := uc.univPort.GetBySlug(ctx, in.UniversidadSlug)
	if err != nil || !univ.Activa {
		return nil, apperror.New(404, "universidad no encontrada o inactiva")
	}

	if in.RolID == shared.RolEstudiante && in.CodigoUPN == "" {
		return nil, apperror.New(400, "codigo_upn es requerido para estudiantes")
	}
	if in.RolID == shared.RolConductor && in.Licencia == "" {
		return nil, apperror.New(400, "licencia es requerida para conductores")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, apperror.ErrInternal
	}

	usuario, err := uc.usuarioPort.CreateUsuario(ctx, &domain.NewUsuarioData{
		UniversidadID: univ.ID,
		RolID:         in.RolID,
		Nombres:       in.Nombres,
		Apellidos:     in.Apellidos,
		Correo:        in.Correo,
		PasswordHash:  string(hash),
		CodigoUPN:     in.CodigoUPN,
		Facultad:      in.Facultad,
		Licencia:      in.Licencia,
		Telefono:      in.Telefono,
	})
	if err != nil {
		return nil, err
	}

	sesion := &domain.Sesion{
		ID:        uuid.New(),
		UsuarioID: usuario.ID,
		EmitidoEn: time.Now(),
		ExpiraEn:  time.Now().Add(8 * time.Hour),
	}
	if err := uc.sesionRepo.Create(ctx, sesion); err != nil {
		return nil, apperror.ErrInternal
	}

	token, err := uc.jwtSvc.Generate(sesion.ID, usuario.ID, univ.ID, usuario.RolID)
	if err != nil {
		return nil, apperror.ErrInternal
	}

	return &LoginOutput{Token: token, Sesion: *sesion}, nil
}

func (uc *UseCase) ValidarSesion(ctx context.Context, sesionID uuid.UUID) (*domain.Sesion, error) {
	s, err := uc.sesionRepo.GetByID(ctx, sesionID)
	if err != nil {
		return nil, apperror.ErrUnauthorized
	}
	if s.Revocado || time.Now().After(s.ExpiraEn) {
		return nil, apperror.ErrUnauthorized
	}
	return s, nil
}
