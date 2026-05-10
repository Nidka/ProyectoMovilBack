// Package domain define entidades y puertos del módulo jornada.
package domain

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	shared "github.com/helkore/rutas-backend/shared/domain"
)

// ─── Entidades ────────────────────────────────────────────────────────────────

type Jornada struct {
	ID          int        `json:"id"`
	ConductorID uuid.UUID  `json:"conductor_id"`
	UnidadID    int        `json:"unidad_id"`
	RutaID      int        `json:"ruta_id"`
	InicioEn    time.Time  `json:"inicio_en"`
	FinEn       *time.Time `json:"fin_en,omitempty"`
	Activa      bool       `json:"activa"`
}

type LogAuditoria struct {
	ID           int64                `json:"id"`
	JornadaID    int                  `json:"jornada_id"`
	Evento       shared.EventoAuditoria `json:"evento"`
	Detalle      json.RawMessage      `json:"detalle,omitempty"`
	RegistradoEn time.Time            `json:"registrado_en"`
}

// ─── Puertos de salida ────────────────────────────────────────────────────────

type Repository interface {
	Create(ctx context.Context, j *Jornada) (*Jornada, error)
	GetByID(ctx context.Context, id int) (*Jornada, error)
	GetActivaByConductor(ctx context.Context, conductorID uuid.UUID) (*Jornada, error)
	End(ctx context.Context, id int) error
	List(ctx context.Context, universidadID uuid.UUID, soloActivas bool) ([]Jornada, error)
}

// AuditoriaRepository es el puerto para el log de auditoría.
// Separado del repositorio principal por el principio de responsabilidad única.
type AuditoriaRepository interface {
	Log(ctx context.Context, l *LogAuditoria) error
	List(ctx context.Context, jornadaID int) ([]LogAuditoria, error)
}
