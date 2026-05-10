package postgres

import (
	"context"

	"github.com/helkore/rutas-backend/core/apperror"
	"github.com/helkore/rutas-backend/modules/eta/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db} }

func (r *Repository) Upsert(ctx context.Context, e *domain.ETACache) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO eta_cache (jornada_id,paradero_id,eta_segundos)
		 VALUES ($1,$2,$3)
		 ON CONFLICT (jornada_id,paradero_id)
		 DO UPDATE SET eta_segundos=$3, actualizado_en=NOW()`,
		e.JornadaID, e.ParaderoID, e.ETASegundos)
	return err
}

func (r *Repository) GetByJornada(ctx context.Context, jornadaID int) ([]domain.ETACache, error) {
	rows, err := r.db.Query(ctx,
		`SELECT jornada_id,paradero_id,eta_segundos,actualizado_en
		 FROM eta_cache WHERE jornada_id=$1
		 ORDER BY paradero_id`, jornadaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.ETACache
	for rows.Next() {
		var e domain.ETACache
		if err := rows.Scan(&e.JornadaID, &e.ParaderoID, &e.ETASegundos, &e.ActualizadoEn); err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, rows.Err()
}

func (r *Repository) GetForParadero(ctx context.Context, jornadaID, paraderoID int) (*domain.ETACache, error) {
	var e domain.ETACache
	err := r.db.QueryRow(ctx,
		`SELECT jornada_id,paradero_id,eta_segundos,actualizado_en
		 FROM eta_cache WHERE jornada_id=$1 AND paradero_id=$2`,
		jornadaID, paraderoID,
	).Scan(&e.JornadaID, &e.ParaderoID, &e.ETASegundos, &e.ActualizadoEn)
	if err == pgx.ErrNoRows {
		return nil, apperror.ErrNotFound
	}
	return &e, err
}
