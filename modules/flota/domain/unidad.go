// Package domain define entidades y puertos del módulo flota (buses).
package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Unidad struct {
	ID            int       `json:"id"`
	UniversidadID uuid.UUID `json:"universidad_id"`
	Numero        string    `json:"numero"`
	Placa         string    `json:"placa"`
	Capacidad     int16     `json:"capacidad"`
	Activa        bool      `json:"activa"`
	CreadoEn      time.Time `json:"creado_en"`
}

// Repository es el puerto de salida del módulo flota.
type Repository interface {
	Create(ctx context.Context, u *Unidad) (*Unidad, error)
	GetByID(ctx context.Context, id int, universidadID uuid.UUID) (*Unidad, error)
	List(ctx context.Context, universidadID uuid.UUID) ([]Unidad, error)
	Update(ctx context.Context, u *Unidad) error
}
