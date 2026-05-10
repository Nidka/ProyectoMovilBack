// Package application contiene los casos de uso del módulo universidad.
// Depende únicamente del domain (puertos), nunca de infraestructura ni entrega.
package application

import (
	"context"

	"github.com/google/uuid"
	"github.com/helkore/rutas-backend/modules/universidad/domain"
)

type CreateInput struct {
	Nombre  string  `json:"nombre"  binding:"required"`
	Slug    string  `json:"slug"    binding:"required"`
	LogoURL *string `json:"logo_url"`
}

// UseCase orquesta la lógica de negocio de universidades.
type UseCase struct {
	repo domain.Repository
}

func NewUseCase(repo domain.Repository) *UseCase {
	return &UseCase{repo}
}

func (uc *UseCase) Create(ctx context.Context, in CreateInput) (*domain.Universidad, error) {
	return uc.repo.Create(ctx, in.Nombre, in.Slug, in.LogoURL)
}

func (uc *UseCase) GetByID(ctx context.Context, id uuid.UUID) (*domain.Universidad, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *UseCase) GetBySlug(ctx context.Context, slug string) (*domain.Universidad, error) {
	return uc.repo.GetBySlug(ctx, slug)
}

func (uc *UseCase) List(ctx context.Context) ([]domain.Universidad, error) {
	return uc.repo.List(ctx)
}

func (uc *UseCase) Update(ctx context.Context, u *domain.Universidad) error {
	return uc.repo.Update(ctx, u)
}
