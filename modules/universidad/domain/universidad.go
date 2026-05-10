// Package domain contiene las entidades y puertos del módulo universidad.
// Esta capa no tiene dependencias externas al dominio (sin frameworks, sin DB).
package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Universidad es la entidad raíz del tenant (multi-tenant SaaS).
type Universidad struct {
	ID       uuid.UUID `json:"id"`
	Nombre   string    `json:"nombre"`
	Slug     string    `json:"slug"`
	LogoURL  *string   `json:"logo_url,omitempty"`
	Activa   bool      `json:"activa"`
	CreadoEn time.Time `json:"creado_en"`
}

// Repository es el puerto de salida (driven port) para persistencia de universidades.
// La implementación vive en infrastructure/postgres.
type Repository interface {
	Create(ctx context.Context, nombre, slug string, logoURL *string) (*Universidad, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Universidad, error)
	GetBySlug(ctx context.Context, slug string) (*Universidad, error)
	List(ctx context.Context) ([]Universidad, error)
	Update(ctx context.Context, u *Universidad) error
}
