// Package postgres implementa los repositorios del módulo usuario.
package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/helkore/rutas-backend/core/apperror"
	"github.com/helkore/rutas-backend/modules/usuario/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UsuarioRepository struct{ db *pgxpool.Pool }

func NewUsuarioRepository(db *pgxpool.Pool) *UsuarioRepository { return &UsuarioRepository{db} }

func (r *UsuarioRepository) Create(ctx context.Context, u *domain.Usuario) error {
	now := time.Now()
	u.CreadoEn, u.ActualizadoEn = now, now
	_, err := r.db.Exec(ctx,
		`INSERT INTO usuarios (id,universidad_id,rol_id,nombres,apellidos,correo,password_hash,activo,creado_en,actualizado_en)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		u.ID, u.UniversidadID, u.RolID, u.Nombres, u.Apellidos,
		u.Correo, u.PasswordHash, u.Activo, u.CreadoEn, u.ActualizadoEn)
	return err
}

func (r *UsuarioRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Usuario, error) {
	var u domain.Usuario
	err := r.db.QueryRow(ctx,
		`SELECT id,universidad_id,rol_id,nombres,apellidos,correo,password_hash,activo,creado_en,actualizado_en
		 FROM usuarios WHERE id=$1`, id,
	).Scan(&u.ID, &u.UniversidadID, &u.RolID, &u.Nombres, &u.Apellidos,
		&u.Correo, &u.PasswordHash, &u.Activo, &u.CreadoEn, &u.ActualizadoEn)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	return &u, err
}

func (r *UsuarioRepository) GetByCorreo(ctx context.Context, universidadID uuid.UUID, correo string) (*domain.Usuario, error) {
	var u domain.Usuario
	err := r.db.QueryRow(ctx,
		`SELECT id,universidad_id,rol_id,nombres,apellidos,correo,password_hash,activo,creado_en,actualizado_en
		 FROM usuarios WHERE universidad_id=$1 AND correo=$2`,
		universidadID, correo,
	).Scan(&u.ID, &u.UniversidadID, &u.RolID, &u.Nombres, &u.Apellidos,
		&u.Correo, &u.PasswordHash, &u.Activo, &u.CreadoEn, &u.ActualizadoEn)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	return &u, err
}

func (r *UsuarioRepository) List(ctx context.Context, universidadID uuid.UUID) ([]domain.Usuario, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id,universidad_id,rol_id,nombres,apellidos,correo,password_hash,activo,creado_en,actualizado_en
		 FROM usuarios WHERE universidad_id=$1 ORDER BY apellidos,nombres`, universidadID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.Usuario
	for rows.Next() {
		var u domain.Usuario
		if err := rows.Scan(&u.ID, &u.UniversidadID, &u.RolID, &u.Nombres, &u.Apellidos,
			&u.Correo, &u.PasswordHash, &u.Activo, &u.CreadoEn, &u.ActualizadoEn); err != nil {
			return nil, err
		}
		list = append(list, u)
	}
	return list, rows.Err()
}

func (r *UsuarioRepository) Update(ctx context.Context, u *domain.Usuario) error {
	_, err := r.db.Exec(ctx,
		`UPDATE usuarios SET nombres=$1,apellidos=$2,activo=$3,actualizado_en=NOW() WHERE id=$4`,
		u.Nombres, u.Apellidos, u.Activo, u.ID)
	return err
}

func (r *UsuarioRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `UPDATE usuarios SET activo=FALSE,actualizado_en=NOW() WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperror.ErrNotFound
	}
	return nil
}

// ─── Estudiante ───────────────────────────────────────────────────────────────

type EstudianteRepository struct{ db *pgxpool.Pool }

func NewEstudianteRepository(db *pgxpool.Pool) *EstudianteRepository { return &EstudianteRepository{db} }

func (r *EstudianteRepository) Create(ctx context.Context, e *domain.Estudiante) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO estudiantes (usuario_id,universidad_id,codigo_upn,facultad,objetos_alerta)
		 VALUES ($1,$2,$3,$4,$5)`,
		e.UsuarioID, e.UniversidadID, e.CodigoUPN, e.Facultad, e.ObjetosAlerta)
	return err
}

func (r *EstudianteRepository) GetByID(ctx context.Context, usuarioID uuid.UUID) (*domain.Estudiante, error) {
	e := &domain.Estudiante{}
	u := &domain.Usuario{}
	err := r.db.QueryRow(ctx,
		`SELECT e.usuario_id,e.universidad_id,e.codigo_upn,e.facultad,e.objetos_alerta,
		        u.nombres,u.apellidos,u.correo,u.activo,u.rol_id,u.creado_en,u.actualizado_en
		 FROM estudiantes e JOIN usuarios u ON u.id=e.usuario_id
		 WHERE e.usuario_id=$1`, usuarioID,
	).Scan(&e.UsuarioID, &e.UniversidadID, &e.CodigoUPN, &e.Facultad, &e.ObjetosAlerta,
		&u.Nombres, &u.Apellidos, &u.Correo, &u.Activo, &u.RolID, &u.CreadoEn, &u.ActualizadoEn)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	e.Usuario = u
	return e, nil
}

func (r *EstudianteRepository) Update(ctx context.Context, e *domain.Estudiante) error {
	_, err := r.db.Exec(ctx,
		`UPDATE estudiantes SET facultad=$1,objetos_alerta=$2 WHERE usuario_id=$3`,
		e.Facultad, e.ObjetosAlerta, e.UsuarioID)
	return err
}

// ─── Conductor ────────────────────────────────────────────────────────────────

type ConductorRepository struct{ db *pgxpool.Pool }

func NewConductorRepository(db *pgxpool.Pool) *ConductorRepository { return &ConductorRepository{db} }

func (r *ConductorRepository) Create(ctx context.Context, c *domain.Conductor) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO conductores (usuario_id,universidad_id,licencia,telefono) VALUES ($1,$2,$3,$4)`,
		c.UsuarioID, c.UniversidadID, c.Licencia, c.Telefono)
	return err
}

func (r *ConductorRepository) GetByID(ctx context.Context, usuarioID uuid.UUID) (*domain.Conductor, error) {
	c := &domain.Conductor{}
	u := &domain.Usuario{}
	err := r.db.QueryRow(ctx,
		`SELECT c.usuario_id,c.universidad_id,c.licencia,c.telefono,
		        u.nombres,u.apellidos,u.correo,u.activo,u.rol_id,u.creado_en,u.actualizado_en
		 FROM conductores c JOIN usuarios u ON u.id=c.usuario_id
		 WHERE c.usuario_id=$1`, usuarioID,
	).Scan(&c.UsuarioID, &c.UniversidadID, &c.Licencia, &c.Telefono,
		&u.Nombres, &u.Apellidos, &u.Correo, &u.Activo, &u.RolID, &u.CreadoEn, &u.ActualizadoEn)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	c.Usuario = u
	return c, nil
}

func (r *ConductorRepository) List(ctx context.Context, universidadID uuid.UUID) ([]domain.Conductor, error) {
	rows, err := r.db.Query(ctx,
		`SELECT c.usuario_id,c.universidad_id,c.licencia,c.telefono,
		        u.nombres,u.apellidos,u.correo,u.activo,u.rol_id,u.creado_en,u.actualizado_en
		 FROM conductores c JOIN usuarios u ON u.id=c.usuario_id
		 WHERE c.universidad_id=$1 AND u.activo=TRUE ORDER BY u.apellidos`, universidadID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.Conductor
	for rows.Next() {
		c := domain.Conductor{}
		u := domain.Usuario{}
		if err := rows.Scan(&c.UsuarioID, &c.UniversidadID, &c.Licencia, &c.Telefono,
			&u.Nombres, &u.Apellidos, &u.Correo, &u.Activo, &u.RolID, &u.CreadoEn, &u.ActualizadoEn); err != nil {
			return nil, err
		}
		c.Usuario = &u
		list = append(list, c)
	}
	return list, rows.Err()
}
