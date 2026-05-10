package application

import (
	"context"

	"github.com/helkore/rutas-backend/modules/configuracion/domain"
)

type UseCase struct {
	repo domain.Repository
}

func NewUseCase(repo domain.Repository) *UseCase { return &UseCase{repo} }

func (uc *UseCase) Get(ctx context.Context, clave string) (*domain.Configuracion, error) {
	return uc.repo.Get(ctx, clave)
}

func (uc *UseCase) Set(ctx context.Context, clave, valor string) error {
	return uc.repo.Set(ctx, clave, valor)
}

func (uc *UseCase) List(ctx context.Context) ([]domain.Configuracion, error) {
	return uc.repo.List(ctx)
}
