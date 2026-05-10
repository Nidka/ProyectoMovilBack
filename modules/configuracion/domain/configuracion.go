package domain

import (
	"context"
	"time"
)

type Configuracion struct {
	Clave         string    `json:"clave"`
	Valor         string    `json:"valor"`
	Descripcion   string    `json:"descripcion,omitempty"`
	ActualizadoEn time.Time `json:"actualizado_en"`
}

type Repository interface {
	Get(ctx context.Context, clave string) (*Configuracion, error)
	Set(ctx context.Context, clave, valor string) error
	List(ctx context.Context) ([]Configuracion, error)
}
