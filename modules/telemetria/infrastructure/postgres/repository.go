package postgres

import (
	"context"

	"github.com/helkore/rutas-backend/core/apperror"
	"github.com/helkore/rutas-backend/modules/telemetria/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db} }

func (r *Repository) Insert(ctx context.Context, t *domain.Telemetria) (*domain.Telemetria, error) {
	err := r.db.QueryRow(ctx,
		`INSERT INTO telemetria (jornada_id, ubicacion, velocidad_kmh, precision_m)
		 VALUES ($1, ST_SetSRID(ST_MakePoint($3, $2), 4326), $4, $5)
		 RETURNING id, registrado_en`,
		t.JornadaID, t.Lat, t.Lng, t.Velocidad, t.Precision,
	).Scan(&t.ID, &t.RegistradoEn)
	return t, err
}

func (r *Repository) ListByJornada(ctx context.Context, jornadaID, limit int) ([]domain.Telemetria, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, jornada_id,
		        ST_Y(ubicacion::geometry) AS lat, ST_X(ubicacion::geometry) AS lng,
		        COALESCE(velocidad_kmh, 0), COALESCE(precision_m, 0), registrado_en
		 FROM telemetria WHERE jornada_id=$1
		 ORDER BY registrado_en DESC LIMIT $2`, jornadaID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.Telemetria
	for rows.Next() {
		var t domain.Telemetria
		if err := rows.Scan(&t.ID, &t.JornadaID, &t.Lat, &t.Lng,
			&t.Velocidad, &t.Precision, &t.RegistradoEn); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

func (r *Repository) GetLatest(ctx context.Context, jornadaID int) (*domain.Telemetria, error) {
	var t domain.Telemetria
	err := r.db.QueryRow(ctx,
		`SELECT id, jornada_id,
		        ST_Y(ubicacion::geometry) AS lat, ST_X(ubicacion::geometry) AS lng,
		        COALESCE(velocidad_kmh, 0), COALESCE(precision_m, 0), registrado_en
		 FROM telemetria WHERE jornada_id=$1
		 ORDER BY registrado_en DESC LIMIT 1`, jornadaID,
	).Scan(&t.ID, &t.JornadaID, &t.Lat, &t.Lng,
		&t.Velocidad, &t.Precision, &t.RegistradoEn)
	if err == pgx.ErrNoRows {
		return nil, apperror.ErrNotFound
	}
	return &t, err
}
