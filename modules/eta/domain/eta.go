package domain

import (
	"context"
	"time"
)

type ETACache struct {
	JornadaID    int       `json:"jornada_id"`
	ParaderoID   int       `json:"paradero_id"`
	ETASegundos  int       `json:"eta_segundos"`
	ActualizadoEn time.Time `json:"actualizado_en"`
}

type Repository interface {
	Upsert(ctx context.Context, e *ETACache) error
	GetByJornada(ctx context.Context, jornadaID int) ([]ETACache, error)
	GetForParadero(ctx context.Context, jornadaID, paraderoID int) (*ETACache, error)
}
