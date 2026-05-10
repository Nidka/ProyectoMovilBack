package domain

import (
	"context"
	"time"
)

type Telemetria struct {
	ID           int64     `json:"id"`
	JornadaID    int       `json:"jornada_id"`
	Lat          float64   `json:"lat"`
	Lng          float64   `json:"lng"`
	Velocidad    float64   `json:"velocidad"`
	Precision    float64   `json:"precision"`
	RegistradoEn time.Time `json:"registrado_en"`
}

type Repository interface {
	Insert(ctx context.Context, t *Telemetria) (*Telemetria, error)
	ListByJornada(ctx context.Context, jornadaID, limit int) ([]Telemetria, error)
	GetLatest(ctx context.Context, jornadaID int) (*Telemetria, error)
}
