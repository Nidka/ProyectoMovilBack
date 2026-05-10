// Package domain define entidades y puertos del módulo ruta.
package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// ─── Entidades ────────────────────────────────────────────────────────────────

type Coordenada struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type Ruta struct {
	ID            int          `json:"id"`
	UniversidadID uuid.UUID    `json:"universidad_id"`
	Nombre        string       `json:"nombre"`
	ColorHex      string       `json:"color_hex"`
	Trazado       []Coordenada  `json:"trazado,omitempty"`
	MargenM       int          `json:"margen_m"`
	Activa        bool         `json:"activa"`
	CreadoEn      time.Time    `json:"creado_en"`
	ActualizadoEn time.Time    `json:"actualizado_en"`
	Paraderos     []RutaParadero `json:"paraderos,omitempty"`
}

type Paradero struct {
	ID            int       `json:"id"`
	UniversidadID uuid.UUID `json:"universidad_id"`
	Nombre        string    `json:"nombre"`
	Descripcion   *string   `json:"descripcion,omitempty"`
	Lat           float64   `json:"lat"`
	Lng           float64   `json:"lng"`
	EsTerminal    bool      `json:"es_terminal"`
	Activo        bool      `json:"activo"`
}

type RutaParadero struct {
	RutaID     int       `json:"ruta_id"`
	ParaderoID int       `json:"paradero_id"`
	Orden      int16     `json:"orden"`
	Paradero   *Paradero `json:"paradero,omitempty"`
}

// ─── Puertos de salida ────────────────────────────────────────────────────────

type RutaRepository interface {
	Create(ctx context.Context, r *Ruta) (*Ruta, error)
	GetByID(ctx context.Context, id int, universidadID uuid.UUID) (*Ruta, error)
	List(ctx context.Context, universidadID uuid.UUID) ([]Ruta, error)
	Update(ctx context.Context, r *Ruta) error
	AddParadero(ctx context.Context, rutaID, paraderoID int, orden int16) error
	RemoveParadero(ctx context.Context, rutaID, paraderoID int) error
	GetParaderos(ctx context.Context, rutaID int) ([]RutaParadero, error)
}

type ParaderoRepository interface {
	Create(ctx context.Context, p *Paradero) (*Paradero, error)
	GetByID(ctx context.Context, id int, universidadID uuid.UUID) (*Paradero, error)
	List(ctx context.Context, universidadID uuid.UUID) ([]Paradero, error)
	Update(ctx context.Context, p *Paradero) error
}
