// Package application contiene los casos de uso del módulo flota.
package application

import (
	"context"

	"github.com/google/uuid"
	"github.com/helkore/rutas-backend/modules/flota/domain"
)

type CreateInput struct {
	UniversidadID uuid.UUID `json:"-"`
	Numero        string    `json:"numero"    binding:"required"`
	Placa         string    `json:"placa"     binding:"required"`
	Capacidad     int16     `json:"capacidad" binding:"required,min=1"`
}

type UpdateInput struct {
	ID        int    `json:"-"`
	Numero    string `json:"numero"    binding:"required"`
	Placa     string `json:"placa"     binding:"required"`
	Capacidad int16  `json:"capacidad" binding:"required,min=1"`
	Activa    bool   `json:"activa"`
}

type UseCase struct{ repo domain.Repository }

func NewUseCase(repo domain.Repository) *UseCase { return &UseCase{repo} }

func (uc *UseCase) Create(ctx context.Context, in CreateInput) (*domain.Unidad, error) {
	return uc.repo.Create(ctx, &domain.Unidad{
		UniversidadID: in.UniversidadID,
		Numero:        in.Numero,
		Placa:         in.Placa,
		Capacidad:     in.Capacidad,
		Activa:        true,
	})
}

func (uc *UseCase) GetByID(ctx context.Context, id int, universidadID uuid.UUID) (*domain.Unidad, error) {
	return uc.repo.GetByID(ctx, id, universidadID)
}

func (uc *UseCase) List(ctx context.Context, universidadID uuid.UUID) ([]domain.Unidad, error) {
	return uc.repo.List(ctx, universidadID)
}

func (uc *UseCase) Update(ctx context.Context, in UpdateInput) error {
	return uc.repo.Update(ctx, &domain.Unidad{
		ID:        in.ID,
		Numero:    in.Numero,
		Placa:     in.Placa,
		Capacidad: in.Capacidad,
		Activa:    in.Activa,
	})
}
