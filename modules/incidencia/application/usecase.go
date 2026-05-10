package application

import (
	"context"

	"github.com/google/uuid"
	"github.com/helkore/rutas-backend/modules/incidencia/domain"
)

type ReportInput struct {
	JornadaID int     `json:"jornada_id" binding:"required"`
	TipoID    int16   `json:"tipo_id"    binding:"required,min=1,max=4"`
	Lat       float64 `json:"lat"`
	Lng       float64 `json:"lng"`
}

type UseCase struct {
	repo domain.Repository
}

func NewUseCase(repo domain.Repository) *UseCase { return &UseCase{repo} }

func (uc *UseCase) Report(ctx context.Context, in ReportInput) (*domain.Incidencia, error) {
	return uc.repo.Create(ctx, &domain.Incidencia{
		JornadaID: in.JornadaID,
		TipoID:    in.TipoID,
		Lat:       in.Lat,
		Lng:       in.Lng,
	})
}

func (uc *UseCase) Resolve(ctx context.Context, id int64) error {
	return uc.repo.Resolve(ctx, id)
}

func (uc *UseCase) GetByID(ctx context.Context, id int64) (*domain.Incidencia, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *UseCase) ListByJornada(ctx context.Context, jornadaID int) ([]domain.Incidencia, error) {
	return uc.repo.ListByJornada(ctx, jornadaID)
}

func (uc *UseCase) ListAll(ctx context.Context, universidadID uuid.UUID) ([]domain.Incidencia, error) {
	return uc.repo.ListAll(ctx, universidadID)
}
