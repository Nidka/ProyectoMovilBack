// Package postgres es el adaptador de salida (driven adapter) para el módulo universidad.
// Implementa domain.Repository usando PostgreSQL.
package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/helkore/rutas-backend/modules/universidad/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db} }

func (r *Repository) Create(ctx context.Context, nombre, slug string, logoURL *string) (*domain.Universidad, error) {
	var id uuid.UUID
	if err := r.db.QueryRow(ctx, `SELECT crear_universidad($1,$2,$3)`, nombre, slug, logoURL).Scan(&id); err != nil {
		return nil, err
	}
	return r.GetByID(ctx, id)
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Universidad, error) {
	var u domain.Universidad
	err := r.db.QueryRow(ctx,
		`SELECT id, nombre, slug, logo_url, activa, creado_en FROM universidades WHERE id=$1`, id,
	).Scan(&u.ID, &u.Nombre, &u.Slug, &u.LogoURL, &u.Activa, &u.CreadoEn)
	return &u, err
}

func (r *Repository) GetBySlug(ctx context.Context, slug string) (*domain.Universidad, error) {
	var u domain.Universidad
	err := r.db.QueryRow(ctx,
		`SELECT id, nombre, slug, logo_url, activa, creado_en FROM universidades WHERE slug=$1`, slug,
	).Scan(&u.ID, &u.Nombre, &u.Slug, &u.LogoURL, &u.Activa, &u.CreadoEn)
	return &u, err
}

func (r *Repository) List(ctx context.Context) ([]domain.Universidad, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, nombre, slug, logo_url, activa, creado_en FROM universidades ORDER BY nombre`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.Universidad
	for rows.Next() {
		var u domain.Universidad
		if err := rows.Scan(&u.ID, &u.Nombre, &u.Slug, &u.LogoURL, &u.Activa, &u.CreadoEn); err != nil {
			return nil, err
		}
		list = append(list, u)
	}
	return list, rows.Err()
}

func (r *Repository) Update(ctx context.Context, u *domain.Universidad) error {
	_, err := r.db.Exec(ctx,
		`UPDATE universidades SET nombre=$1, logo_url=$2, activa=$3 WHERE id=$4`,
		u.Nombre, u.LogoURL, u.Activa, u.ID)
	return err
}
