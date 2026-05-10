// Package application contiene los casos de uso del módulo ruta.
package application

import (
	"context"

	"github.com/google/uuid"
	"github.com/helkore/rutas-backend/modules/ruta/domain"
)

type CreateRutaInput struct {
	UniversidadID uuid.UUID          `json:"-"`
	Nombre        string             `json:"nombre"    binding:"required"`
	ColorHex      string             `json:"color_hex" binding:"required"`
	MargenM       int                `json:"margen_m"`
	Trazado       []domain.Coordenada `json:"trazado"`
}

type UpdateRutaInput struct {
	ID       int    `json:"-"`
	Nombre   string `json:"nombre"    binding:"required"`
	ColorHex string `json:"color_hex" binding:"required"`
	MargenM  int    `json:"margen_m"  binding:"min=0"`
	Activa   bool   `json:"activa"`
}

type CreateParaderoInput struct {
	UniversidadID uuid.UUID `json:"-"`
	Nombre        string    `json:"nombre"   binding:"required"`
	Descripcion   *string   `json:"descripcion"`
	Lat           float64   `json:"lat"      binding:"required"`
	Lng           float64   `json:"lng"      binding:"required"`
	EsTerminal    bool      `json:"es_terminal"`
}

type UseCase struct {
	rutaRepo     domain.RutaRepository
	paraderoRepo domain.ParaderoRepository
}

func NewUseCase(rr domain.RutaRepository, pr domain.ParaderoRepository) *UseCase {
	return &UseCase{rr, pr}
}

func (uc *UseCase) CreateRuta(ctx context.Context, in CreateRutaInput) (*domain.Ruta, error) {
	if in.MargenM == 0 {
		in.MargenM = 200
	}
	return uc.rutaRepo.Create(ctx, &domain.Ruta{
		UniversidadID: in.UniversidadID,
		Nombre:        in.Nombre,
		ColorHex:      in.ColorHex,
		MargenM:       in.MargenM,
		Trazado:       in.Trazado,
		Activa:        true,
	})
}

func (uc *UseCase) GetRuta(ctx context.Context, id int, universidadID uuid.UUID) (*domain.Ruta, error) {
	r, err := uc.rutaRepo.GetByID(ctx, id, universidadID)
	if err != nil {
		return nil, err
	}
	if paraderos, err := uc.rutaRepo.GetParaderos(ctx, id); err == nil {
		r.Paraderos = paraderos
	}
	return r, nil
}

func (uc *UseCase) ListRutas(ctx context.Context, universidadID uuid.UUID) ([]domain.Ruta, error) {
	return uc.rutaRepo.List(ctx, universidadID)
}

func (uc *UseCase) UpdateRuta(ctx context.Context, in UpdateRutaInput) error {
	if in.MargenM == 0 {
		in.MargenM = 200
	}
	return uc.rutaRepo.Update(ctx, &domain.Ruta{
		ID:       in.ID,
		Nombre:   in.Nombre,
		ColorHex: in.ColorHex,
		MargenM:  in.MargenM,
		Activa:   in.Activa,
	})
}

func (uc *UseCase) AddParaderoARuta(ctx context.Context, rutaID, paraderoID int, orden int16) error {
	return uc.rutaRepo.AddParadero(ctx, rutaID, paraderoID, orden)
}

func (uc *UseCase) RemoveParaderoDeRuta(ctx context.Context, rutaID, paraderoID int) error {
	return uc.rutaRepo.RemoveParadero(ctx, rutaID, paraderoID)
}

func (uc *UseCase) CreateParadero(ctx context.Context, in CreateParaderoInput) (*domain.Paradero, error) {
	return uc.paraderoRepo.Create(ctx, &domain.Paradero{
		UniversidadID: in.UniversidadID,
		Nombre:        in.Nombre,
		Descripcion:   in.Descripcion,
		Lat:           in.Lat,
		Lng:           in.Lng,
		EsTerminal:    in.EsTerminal,
		Activo:        true,
	})
}

func (uc *UseCase) ListParaderos(ctx context.Context, universidadID uuid.UUID) ([]domain.Paradero, error) {
	return uc.paraderoRepo.List(ctx, universidadID)
}
