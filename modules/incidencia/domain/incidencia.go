package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Incidencia struct {
	ID           int64     `json:"id"`
	JornadaID    int       `json:"jornada_id"`
	TipoID       int16     `json:"tipo_id"`
	TipoNombre   string    `json:"tipo_nombre,omitempty"`
	Lat          float64   `json:"lat,omitempty"`
	Lng          float64   `json:"lng,omitempty"`
	Resuelto     bool      `json:"resuelto"`
	RegistradoEn time.Time `json:"registrado_en"`
}

type Repository interface {
	Create(ctx context.Context, i *Incidencia) (*Incidencia, error)
	GetByID(ctx context.Context, id int64) (*Incidencia, error)
	Resolve(ctx context.Context, id int64) error
	ListByJornada(ctx context.Context, jornadaID int) ([]Incidencia, error)
	ListAll(ctx context.Context, universidadID uuid.UUID) ([]Incidencia, error)
}
