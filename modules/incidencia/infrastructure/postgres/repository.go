package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/helkore/rutas-backend/core/apperror"
	"github.com/helkore/rutas-backend/modules/incidencia/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db} }

const selectIncidencia = `
	SELECT i.id, i.jornada_id, i.tipo_id, t.nombre,
	       COALESCE(ST_Y(i.ubicacion::geometry), 0),
	       COALESCE(ST_X(i.ubicacion::geometry), 0),
	       i.resuelto, i.registrado_en
	FROM incidencias i
	JOIN tipos_incidencia t ON t.id = i.tipo_id`

func scanIncidencia(row pgx.Row, i *domain.Incidencia) error {
	return row.Scan(&i.ID, &i.JornadaID, &i.TipoID, &i.TipoNombre,
		&i.Lat, &i.Lng, &i.Resuelto, &i.RegistradoEn)
}

func (r *Repository) Create(ctx context.Context, i *domain.Incidencia) (*domain.Incidencia, error) {
	var err error
	if i.Lat != 0 || i.Lng != 0 {
		err = r.db.QueryRow(ctx,
			`INSERT INTO incidencias (jornada_id, tipo_id, ubicacion)
			 VALUES ($1, $2, ST_SetSRID(ST_MakePoint($4, $3), 4326))
			 RETURNING id, resuelto, registrado_en`,
			i.JornadaID, i.TipoID, i.Lat, i.Lng,
		).Scan(&i.ID, &i.Resuelto, &i.RegistradoEn)
	} else {
		err = r.db.QueryRow(ctx,
			`INSERT INTO incidencias (jornada_id, tipo_id)
			 VALUES ($1, $2)
			 RETURNING id, resuelto, registrado_en`,
			i.JornadaID, i.TipoID,
		).Scan(&i.ID, &i.Resuelto, &i.RegistradoEn)
	}
	if err != nil {
		return nil, err
	}
	// Retrieve tipo_nombre
	r.db.QueryRow(ctx,
		`SELECT nombre FROM tipos_incidencia WHERE id=$1`, i.TipoID,
	).Scan(&i.TipoNombre) //nolint:errcheck
	return i, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*domain.Incidencia, error) {
	var i domain.Incidencia
	err := scanIncidencia(r.db.QueryRow(ctx,
		selectIncidencia+` WHERE i.id=$1`, id), &i)
	if err == pgx.ErrNoRows {
		return nil, apperror.ErrNotFound
	}
	return &i, err
}

func (r *Repository) Resolve(ctx context.Context, id int64) error {
	_, err := r.db.Exec(ctx,
		`UPDATE incidencias SET resuelto=TRUE WHERE id=$1`, id)
	return err
}

func (r *Repository) ListByJornada(ctx context.Context, jornadaID int) ([]domain.Incidencia, error) {
	rows, err := r.db.Query(ctx,
		selectIncidencia+` WHERE i.jornada_id=$1 ORDER BY i.registrado_en DESC`, jornadaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanRows(rows)
}

func (r *Repository) ListAll(ctx context.Context, universidadID uuid.UUID) ([]domain.Incidencia, error) {
	rows, err := r.db.Query(ctx,
		selectIncidencia+`
		JOIN jornadas j ON j.id = i.jornada_id
		JOIN conductores c ON c.usuario_id = j.conductor_id
		WHERE c.universidad_id=$1
		ORDER BY i.registrado_en DESC LIMIT 200`, universidadID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanRows(rows)
}

func scanRows(rows pgx.Rows) ([]domain.Incidencia, error) {
	var list []domain.Incidencia
	for rows.Next() {
		var i domain.Incidencia
		if err := rows.Scan(&i.ID, &i.JornadaID, &i.TipoID, &i.TipoNombre,
			&i.Lat, &i.Lng, &i.Resuelto, &i.RegistradoEn); err != nil {
			return nil, err
		}
		list = append(list, i)
	}
	return list, rows.Err()
}
