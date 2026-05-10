// Package application contiene los casos de uso del módulo usuario.
package application

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/helkore/rutas-backend/core/apperror"
	usuariodomain "github.com/helkore/rutas-backend/modules/usuario/domain"
	shared "github.com/helkore/rutas-backend/shared/domain"
	"golang.org/x/crypto/bcrypt"
)

type CreateInput struct {
	UniversidadID uuid.UUID    `json:"-"`
	RolID         shared.RolID `json:"rol_id"    binding:"required"`
	Nombres       string       `json:"nombres"   binding:"required"`
	Apellidos     string       `json:"apellidos" binding:"required"`
	Correo        string       `json:"correo"    binding:"required,email"`
	Password      string       `json:"password"  binding:"required,min=6"`
	CodigoUPN     string       `json:"codigo_upn"`
	Facultad      *string      `json:"facultad"`
	Licencia      string       `json:"licencia"`
	Telefono      *string      `json:"telefono"`
}

// UseCase orquesta la lógica de usuarios, estudiantes y conductores.
type UseCase struct {
	usuarioRepo    usuariodomain.UsuarioRepository
	estudianteRepo usuariodomain.EstudianteRepository
	conductorRepo  usuariodomain.ConductorRepository
}

func NewUseCase(
	ur usuariodomain.UsuarioRepository,
	er usuariodomain.EstudianteRepository,
	cr usuariodomain.ConductorRepository,
) *UseCase {
	return &UseCase{ur, er, cr}
}

func (uc *UseCase) Create(ctx context.Context, in CreateInput) (*usuariodomain.Usuario, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, apperror.ErrInternal
	}
	now := time.Now()
	u := &usuariodomain.Usuario{
		ID:            uuid.New(),
		UniversidadID: in.UniversidadID,
		RolID:         in.RolID,
		Nombres:       in.Nombres,
		Apellidos:     in.Apellidos,
		Correo:        in.Correo,
		PasswordHash:  string(hash),
		Activo:        true,
		CreadoEn:      now,
		ActualizadoEn: now,
	}
	if err := uc.usuarioRepo.Create(ctx, u); err != nil {
		return nil, err
	}

	switch in.RolID {
	case shared.RolEstudiante:
		if in.CodigoUPN == "" {
			return nil, apperror.New(400, "codigo_upn requerido para estudiantes")
		}
		if err := uc.estudianteRepo.Create(ctx, &usuariodomain.Estudiante{
			UsuarioID:     u.ID,
			UniversidadID: in.UniversidadID,
			CodigoUPN:     in.CodigoUPN,
			Facultad:      in.Facultad,
			ObjetosAlerta: []string{},
		}); err != nil {
			// Roll back the usuario on profile creation failure
			_ = uc.usuarioRepo.Delete(ctx, u.ID)
			return nil, apperror.New(500, "error creando perfil de estudiante")
		}
	case shared.RolConductor:
		if in.Licencia == "" {
			return nil, apperror.New(400, "licencia requerida para conductores")
		}
		if err := uc.conductorRepo.Create(ctx, &usuariodomain.Conductor{
			UsuarioID:     u.ID,
			UniversidadID: in.UniversidadID,
			Licencia:      in.Licencia,
			Telefono:      in.Telefono,
		}); err != nil {
			_ = uc.usuarioRepo.Delete(ctx, u.ID)
			return nil, apperror.New(500, "error creando perfil de conductor")
		}
	}
	return u, nil
}

func (uc *UseCase) GetByID(ctx context.Context, id uuid.UUID) (*usuariodomain.Usuario, error) {
	return uc.usuarioRepo.GetByID(ctx, id)
}

func (uc *UseCase) List(ctx context.Context, universidadID uuid.UUID) ([]usuariodomain.Usuario, error) {
	return uc.usuarioRepo.List(ctx, universidadID)
}

func (uc *UseCase) Delete(ctx context.Context, id uuid.UUID) error {
	return uc.usuarioRepo.Delete(ctx, id)
}

func (uc *UseCase) GetEstudiante(ctx context.Context, usuarioID uuid.UUID) (*usuariodomain.Estudiante, error) {
	return uc.estudianteRepo.GetByID(ctx, usuarioID)
}

func (uc *UseCase) ListConductores(ctx context.Context, universidadID uuid.UUID) ([]usuariodomain.Conductor, error) {
	return uc.conductorRepo.List(ctx, universidadID)
}
