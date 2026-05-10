// Package postgres implementa el repositorio del módulo flota.
package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/helkore/rutas-backend/core/apperror"
	"github.com/helkore/rutas-backend/modules/flota/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db} }

func (r *Repository) Create(ctx context.Context, u *domain.Unidad) (*domain.Unidad, error) {
	err := r.db.QueryRow(ctx,
		`INSERT INTO unidades (universidad_id,numero,placa,capacidad,activa)
		 VALUES ($1,$2,$3,$4,$5) RETURNING id,creado_en`,
		u.UniversidadID, u.Numero, u.Placa, u.Capacidad, u.Activa,
	).Scan(&u.ID, &u.CreadoEn)
	return u, err
}

func (r *Repository) GetByID(ctx context.Context, id int, universidadID uuid.UUID) (*domain.Unidad, error) {
	var u domain.Unidad
	err := r.db.QueryRow(ctx,
		`SELECT id,universidad_id,numero,placa,capacidad,activa,creado_en
		 FROM unidades WHERE id=$1 AND universidad_id=$2`, id, universidadID,
	).Scan(&u.ID, &u.UniversidadID, &u.Numero, &u.Placa, &u.Capacidad, &u.Activa, &u.CreadoEn)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	return &u, err
}

func (r *Repository) List(ctx context.Context, universidadID uuid.UUID) ([]domain.Unidad, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id,universidad_id,numero,placa,capacidad,activa,creado_en
		 FROM unidades WHERE universidad_id=$1 ORDER BY numero`, universidadID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.Unidad
	for rows.Next() {
		var u domain.Unidad
		if err := rows.Scan(&u.ID, &u.UniversidadID, &u.Numero, &u.Placa,
			&u.Capacidad, &u.Activa, &u.CreadoEn); err != nil {
			return nil, err
		}
		list = append(list, u)
	}
	return list, rows.Err()
}

func (r *Repository) Update(ctx context.Context, u *domain.Unidad) error {
	tag, err := r.db.Exec(ctx,
		`UPDATE unidades SET numero=$1,placa=$2,capacidad=$3,activa=$4 WHERE id=$5`,
		u.Numero, u.Placa, u.Capacidad, u.Activa, u.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperror.ErrNotFound
	}
	return nil
}
