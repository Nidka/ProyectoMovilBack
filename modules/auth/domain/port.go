// Package domain define las entidades y puertos del módulo auth.
// Los puertos declaran lo que auth NECESITA de otros módulos, sin acoplarlos.
package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/helkore/rutas-backend/shared/domain"
)

// ─── Entidades propias del módulo ────────────────────────────────────────────

// Sesion representa una sesión JWT activa almacenada en BD.
type Sesion struct {
	ID        uuid.UUID `json:"id"`
	UsuarioID uuid.UUID `json:"usuario_id"`
	EmitidoEn time.Time `json:"emitido_en"`
	ExpiraEn  time.Time `json:"expira_en"`
	Revocado  bool      `json:"revocado"`
}

// ─── DTOs livianos para desacoplar de otros módulos ──────────────────────────

// UniversidadInfo es lo mínimo que auth necesita de una universidad.
type UniversidadInfo struct {
	ID     uuid.UUID
	Activa bool
}

// UsuarioInfo es lo mínimo que auth necesita de un usuario para autenticar.
type UsuarioInfo struct {
	ID            uuid.UUID
	UniversidadID uuid.UUID
	RolID         domain.RolID
	PasswordHash  string
	Activo        bool
}

// ─── Puertos de salida (driven ports) ────────────────────────────────────────

// UniversidadPort define lo que auth necesita del módulo universidad.
// Implementado por universidad/infrastructure/postgres.Repository (duck typing).
type UniversidadPort interface {
	GetBySlug(ctx context.Context, slug string) (*UniversidadInfo, error)
}

// NewUsuarioData contiene todos los datos necesarios para registrar un usuario.
type NewUsuarioData struct {
	UniversidadID uuid.UUID
	RolID         domain.RolID
	Nombres       string
	Apellidos     string
	Correo        string
	PasswordHash  string
	// Campos de estudiante
	CodigoUPN string
	Facultad  *string
	// Campos de conductor
	Licencia string
	Telefono *string
}

// UsuarioPort define lo que auth necesita del módulo usuario.
type UsuarioPort interface {
	GetAuthInfo(ctx context.Context, universidadID uuid.UUID, correo string) (*UsuarioInfo, error)
	CreateUsuario(ctx context.Context, data *NewUsuarioData) (*UsuarioInfo, error)
}

// SesionRepository es el repositorio propio del módulo auth.
type SesionRepository interface {
	Create(ctx context.Context, s *Sesion) error
	GetByID(ctx context.Context, id uuid.UUID) (*Sesion, error)
	Revoke(ctx context.Context, id uuid.UUID) error
}
