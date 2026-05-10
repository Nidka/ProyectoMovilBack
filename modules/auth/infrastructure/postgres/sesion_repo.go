// Package postgres implementa los puertos de persistencia del módulo auth.
package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/helkore/rutas-backend/modules/auth/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SesionRepository implementa domain.SesionRepository usando PostgreSQL.
type SesionRepository struct{ db *pgxpool.Pool }

func NewSesionRepository(db *pgxpool.Pool) *SesionRepository { return &SesionRepository{db} }

func (r *SesionRepository) Create(ctx context.Context, s *domain.Sesion) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO sesiones (id, usuario_id, emitido_en, expira_en, revocado)
		 VALUES ($1,$2,$3,$4,$5)`,
		s.ID, s.UsuarioID, s.EmitidoEn, s.ExpiraEn, s.Revocado)
	return err
}

func (r *SesionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Sesion, error) {
	var s domain.Sesion
	err := r.db.QueryRow(ctx,
		`SELECT id, usuario_id, emitido_en, expira_en, revocado FROM sesiones WHERE id=$1`, id,
	).Scan(&s.ID, &s.UsuarioID, &s.EmitidoEn, &s.ExpiraEn, &s.Revocado)
	return &s, err
}

func (r *SesionRepository) Revoke(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `UPDATE sesiones SET revocado=TRUE WHERE id=$1`, id)
	return err
}
