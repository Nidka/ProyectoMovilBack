// Package application contiene los casos de uso del módulo jornada.
package application

import (
	"context"

	"github.com/google/uuid"
	"github.com/helkore/rutas-backend/core/apperror"
	jornadaDomain "github.com/helkore/rutas-backend/modules/jornada/domain"
	shared "github.com/helkore/rutas-backend/shared/domain"
)

type StartInput struct {
	ConductorID uuid.UUID `json:"-"`
	UnidadID    int       `json:"unidad_id" binding:"required"`
	RutaID      int       `json:"ruta_id"   binding:"required"`
}

type UseCase struct {
	repo          jornadaDomain.Repository
	auditoriaRepo jornadaDomain.AuditoriaRepository
}

func NewUseCase(repo jornadaDomain.Repository, ar jornadaDomain.AuditoriaRepository) *UseCase {
	return &UseCase{repo, ar}
}

func (uc *UseCase) Start(ctx context.Context, in StartInput) (*jornadaDomain.Jornada, error) {
	existing, err := uc.repo.GetActivaByConductor(ctx, in.ConductorID)
	if err == nil && existing != nil {
		return nil, apperror.New(409, "conductor ya tiene una jornada activa")
	}

	j, err := uc.repo.Create(ctx, &jornadaDomain.Jornada{
		ConductorID: in.ConductorID,
		UnidadID:    in.UnidadID,
		RutaID:      in.RutaID,
		Activa:      true,
	})
	if err != nil {
		return nil, err
	}

	_ = uc.auditoriaRepo.Log(ctx, &jornadaDomain.LogAuditoria{
		JornadaID: j.ID,
		Evento:    shared.EventoJornadaInicio,
	})
	return j, nil
}

func (uc *UseCase) End(ctx context.Context, jornadaID int) error {
	if err := uc.repo.End(ctx, jornadaID); err != nil {
		return err
	}
	_ = uc.auditoriaRepo.Log(ctx, &jornadaDomain.LogAuditoria{
		JornadaID: jornadaID,
		Evento:    shared.EventoJornadaFin,
	})
	return nil
}

func (uc *UseCase) GetActivaByConductor(ctx context.Context, conductorID uuid.UUID) (*jornadaDomain.Jornada, error) {
	return uc.repo.GetActivaByConductor(ctx, conductorID)
}

func (uc *UseCase) GetByID(ctx context.Context, id int) (*jornadaDomain.Jornada, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *UseCase) List(ctx context.Context, universidadID uuid.UUID, soloActivas bool) ([]jornadaDomain.Jornada, error) {
	return uc.repo.List(ctx, universidadID, soloActivas)
}

func (uc *UseCase) ListAuditoria(ctx context.Context, jornadaID int) ([]jornadaDomain.LogAuditoria, error) {
	return uc.auditoriaRepo.List(ctx, jornadaID)
}
