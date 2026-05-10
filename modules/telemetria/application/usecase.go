package application

import (
	"context"
	"encoding/json"

	"github.com/helkore/rutas-backend/modules/telemetria/domain"
)

// Publisher is the port for broadcasting real-time GPS updates to WebSocket clients.
type Publisher interface {
	Publish(jornadaID int, data []byte)
}

type RecordInput struct {
	JornadaID int     `json:"-"`
	Lat       float64 `json:"lat"       binding:"required"`
	Lng       float64 `json:"lng"       binding:"required"`
	Velocidad float64 `json:"velocidad"`
	Rumbo     int16   `json:"rumbo"`
	Precision float64 `json:"precision"`
}

type UseCase struct {
	repo domain.Repository
	pub  Publisher
}

func NewUseCase(repo domain.Repository, pub Publisher) *UseCase {
	return &UseCase{repo, pub}
}

func (uc *UseCase) Record(ctx context.Context, in RecordInput) (*domain.Telemetria, error) {
	t, err := uc.repo.Insert(ctx, &domain.Telemetria{
		JornadaID: in.JornadaID,
		Lat:       in.Lat,
		Lng:       in.Lng,
		Velocidad: in.Velocidad,
		Precision: in.Precision,
	})
	if err != nil {
		return nil, err
	}
	if uc.pub != nil {
		if data, e := json.Marshal(t); e == nil {
			uc.pub.Publish(in.JornadaID, data)
		}
	}
	return t, nil
}

func (uc *UseCase) ListByJornada(ctx context.Context, jornadaID, limit int) ([]domain.Telemetria, error) {
	return uc.repo.ListByJornada(ctx, jornadaID, limit)
}

func (uc *UseCase) GetLatest(ctx context.Context, jornadaID int) (*domain.Telemetria, error) {
	return uc.repo.GetLatest(ctx, jornadaID)
}
