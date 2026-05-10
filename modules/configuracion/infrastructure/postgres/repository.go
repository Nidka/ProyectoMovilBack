package postgres

import (
	"context"

	"github.com/helkore/rutas-backend/core/apperror"
	"github.com/helkore/rutas-backend/modules/configuracion/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db} }

func (r *Repository) Get(ctx context.Context, clave string) (*domain.Configuracion, error) {
	var c domain.Configuracion
	err := r.db.QueryRow(ctx,
		`SELECT clave,valor,descripcion,actualizado_en
		 FROM configuracion_sistema WHERE clave=$1`, clave,
	).Scan(&c.Clave, &c.Valor, &c.Descripcion, &c.ActualizadoEn)
	if err == pgx.ErrNoRows {
		return nil, apperror.ErrNotFound
	}
	return &c, err
}

func (r *Repository) Set(ctx context.Context, clave, valor string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE configuracion_sistema SET valor=$2, actualizado_en=NOW() WHERE clave=$1`,
		clave, valor)
	return err
}

func (r *Repository) List(ctx context.Context) ([]domain.Configuracion, error) {
	rows, err := r.db.Query(ctx,
		`SELECT clave,valor,descripcion,actualizado_en
		 FROM configuracion_sistema ORDER BY clave`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.Configuracion
	for rows.Next() {
		var c domain.Configuracion
		if err := rows.Scan(&c.Clave, &c.Valor, &c.Descripcion, &c.ActualizadoEn); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}
