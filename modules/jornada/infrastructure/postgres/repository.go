// Package postgres implementa los repositorios del módulo jornada.
package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/helkore/rutas-backend/core/apperror"
	"github.com/helkore/rutas-backend/modules/jornada/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ─── Jornada ──────────────────────────────────────────────────────────────────

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db} }

func (r *Repository) Create(ctx context.Context, j *domain.Jornada) (*domain.Jornada, error) {
	err := r.db.QueryRow(ctx,
		`INSERT INTO jornadas (conductor_id,unidad_id,ruta_id,activa)
		 VALUES ($1,$2,$3,$4) RETURNING id,inicio_en`,
		j.ConductorID, j.UnidadID, j.RutaID, j.Activa,
	).Scan(&j.ID, &j.InicioEn)
	return j, err
}

func (r *Repository) GetByID(ctx context.Context, id int) (*domain.Jornada, error) {
	var j domain.Jornada
	err := r.db.QueryRow(ctx,
		`SELECT id,conductor_id,unidad_id,ruta_id,inicio_en,fin_en,activa
		 FROM jornadas WHERE id=$1`, id,
	).Scan(&j.ID, &j.ConductorID, &j.UnidadID, &j.RutaID, &j.InicioEn, &j.FinEn, &j.Activa)
	if err == pgx.ErrNoRows {
		return nil, apperror.ErrNotFound
	}
	return &j, err
}

func (r *Repository) GetActivaByConductor(ctx context.Context, conductorID uuid.UUID) (*domain.Jornada, error) {
	var j domain.Jornada
	err := r.db.QueryRow(ctx,
		`SELECT id,conductor_id,unidad_id,ruta_id,inicio_en,fin_en,activa
		 FROM jornadas WHERE conductor_id=$1 AND activa=TRUE`, conductorID,
	).Scan(&j.ID, &j.ConductorID, &j.UnidadID, &j.RutaID, &j.InicioEn, &j.FinEn, &j.Activa)
	if err == pgx.ErrNoRows {
		return nil, apperror.ErrNotFound
	}
	return &j, err
}

func (r *Repository) End(ctx context.Context, id int) error {
	_, err := r.db.Exec(ctx,
		`UPDATE jornadas SET activa=FALSE,fin_en=NOW() WHERE id=$1 AND activa=TRUE`, id)
	return err
}

func (r *Repository) List(ctx context.Context, universidadID uuid.UUID, soloActivas bool) ([]domain.Jornada, error) {
	q := `SELECT j.id,j.conductor_id,j.unidad_id,j.ruta_id,j.inicio_en,j.fin_en,j.activa
	      FROM jornadas j
	      JOIN conductores c ON c.usuario_id=j.conductor_id
	      WHERE c.universidad_id=$1`
	if soloActivas {
		q += " AND j.activa=TRUE"
	}
	q += " ORDER BY j.inicio_en DESC"

	rows, err := r.db.Query(ctx, q, universidadID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.Jornada
	for rows.Next() {
		var j domain.Jornada
		if err := rows.Scan(&j.ID, &j.ConductorID, &j.UnidadID, &j.RutaID,
			&j.InicioEn, &j.FinEn, &j.Activa); err != nil {
			return nil, err
		}
		list = append(list, j)
	}
	return list, rows.Err()
}

// ─── Auditoría ────────────────────────────────────────────────────────────────

type AuditoriaRepository struct{ db *pgxpool.Pool }

func NewAuditoriaRepository(db *pgxpool.Pool) *AuditoriaRepository {
	return &AuditoriaRepository{db}
}

func (r *AuditoriaRepository) Log(ctx context.Context, l *domain.LogAuditoria) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO log_auditoria (jornada_id,evento,detalle) VALUES ($1,$2,$3)`,
		l.JornadaID, l.Evento, l.Detalle)
	return err
}

func (r *AuditoriaRepository) List(ctx context.Context, jornadaID int) ([]domain.LogAuditoria, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id,jornada_id,evento,detalle,registrado_en
		 FROM log_auditoria WHERE jornada_id=$1 ORDER BY registrado_en DESC`, jornadaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.LogAuditoria
	for rows.Next() {
		var l domain.LogAuditoria
		if err := rows.Scan(&l.ID, &l.JornadaID, &l.Evento, &l.Detalle, &l.RegistradoEn); err != nil {
			return nil, err
		}
		list = append(list, l)
	}
	return list, rows.Err()
}
