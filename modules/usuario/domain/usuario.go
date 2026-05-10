// Package domain define entidades y puertos del módulo usuario.
package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/helkore/rutas-backend/shared/domain"
)

// ─── Entidades ────────────────────────────────────────────────────────────────

type Usuario struct {
	ID            uuid.UUID   `json:"id"`
	UniversidadID uuid.UUID   `json:"universidad_id"`
	RolID         domain.RolID `json:"rol_id"`
	Nombres       string      `json:"nombres"`
	Apellidos     string      `json:"apellidos"`
	Correo        string      `json:"correo"`
	PasswordHash  string      `json:"-"`
	Activo        bool        `json:"activo"`
	CreadoEn      time.Time   `json:"creado_en"`
	ActualizadoEn time.Time   `json:"actualizado_en"`
}

func (u *Usuario) NombreCompleto() string { return u.Nombres + " " + u.Apellidos }

type Estudiante struct {
	UsuarioID     uuid.UUID `json:"usuario_id"`
	UniversidadID uuid.UUID `json:"universidad_id"`
	CodigoUPN     string    `json:"codigo_upn"`
	Facultad      *string   `json:"facultad,omitempty"`
	ObjetosAlerta []string  `json:"objetos_alerta"`
	Usuario       *Usuario  `json:"usuario,omitempty"`
}

type Conductor struct {
	UsuarioID     uuid.UUID `json:"usuario_id"`
	UniversidadID uuid.UUID `json:"universidad_id"`
	Licencia      string    `json:"licencia"`
	Telefono      *string   `json:"telefono,omitempty"`
	Usuario       *Usuario  `json:"usuario,omitempty"`
}

// ─── Puertos de salida ────────────────────────────────────────────────────────

type UsuarioRepository interface {
	Create(ctx context.Context, u *Usuario) error
	GetByID(ctx context.Context, id uuid.UUID) (*Usuario, error)
	GetByCorreo(ctx context.Context, universidadID uuid.UUID, correo string) (*Usuario, error)
	List(ctx context.Context, universidadID uuid.UUID) ([]Usuario, error)
	Update(ctx context.Context, u *Usuario) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type EstudianteRepository interface {
	Create(ctx context.Context, e *Estudiante) error
	GetByID(ctx context.Context, usuarioID uuid.UUID) (*Estudiante, error)
	Update(ctx context.Context, e *Estudiante) error
}

type ConductorRepository interface {
	Create(ctx context.Context, c *Conductor) error
	GetByID(ctx context.Context, usuarioID uuid.UUID) (*Conductor, error)
	List(ctx context.Context, universidadID uuid.UUID) ([]Conductor, error)
}
