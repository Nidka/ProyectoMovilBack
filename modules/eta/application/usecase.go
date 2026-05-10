package application

import (
	"context"

	"github.com/helkore/rutas-backend/modules/eta/domain"
)

type UpsertInput struct {
	JornadaID   int `json:"jornada_id"  binding:"required"`
	ParaderoID  int `json:"paradero_id" binding:"required"`
	ETASegundos int `json:"eta_segundos" binding:"required"`
}

type UseCase struct {
	repo domain.Repository
}

func NewUseCase(repo domain.Repository) *UseCase { return &UseCase{repo} }

func (uc *UseCase) Upsert(ctx context.Context, in UpsertInput) error {
	return uc.repo.Upsert(ctx, &domain.ETACache{
		JornadaID:   in.JornadaID,
		ParaderoID:  in.ParaderoID,
		ETASegundos: in.ETASegundos,
	})
}

func (uc *UseCase) GetByJornada(ctx context.Context, jornadaID int) ([]domain.ETACache, error) {
	return uc.repo.GetByJornada(ctx, jornadaID)
}

func (uc *UseCase) GetForParadero(ctx context.Context, jornadaID, paraderoID int) (*domain.ETACache, error) {
	return uc.repo.GetForParadero(ctx, jornadaID, paraderoID)
}
