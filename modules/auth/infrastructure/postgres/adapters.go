package postgres

// Este archivo contiene adaptadores que hacen que los repositorios de otros
// módulos satisfagan los puertos definidos en auth/domain.
// De esta forma, auth no depende de los paquetes concretos de universidad/usuario.

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/helkore/rutas-backend/core/apperror"
	"github.com/helkore/rutas-backend/modules/auth/domain"
	shared "github.com/helkore/rutas-backend/shared/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// UniversidadAdapter adapta la tabla universidades al puerto domain.UniversidadPort.
type UniversidadAdapter struct{ db *pgxpool.Pool }

func NewUniversidadAdapter(db *pgxpool.Pool) *UniversidadAdapter { return &UniversidadAdapter{db} }

func (a *UniversidadAdapter) GetBySlug(ctx context.Context, slug string) (*domain.UniversidadInfo, error) {
	var u domain.UniversidadInfo
	err := a.db.QueryRow(ctx,
		`SELECT id, activa FROM universidades WHERE slug=$1`, slug,
	).Scan(&u.ID, &u.Activa)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	return &u, err
}

// UsuarioAdapter adapta la tabla usuarios al puerto domain.UsuarioPort.
type UsuarioAdapter struct{ db *pgxpool.Pool }

func NewUsuarioAdapter(db *pgxpool.Pool) *UsuarioAdapter { return &UsuarioAdapter{db} }

func (a *UsuarioAdapter) GetAuthInfo(ctx context.Context, universidadID uuid.UUID, correo string) (*domain.UsuarioInfo, error) {
	var u domain.UsuarioInfo
	err := a.db.QueryRow(ctx,
		`SELECT id, universidad_id, rol_id, password_hash, activo
		 FROM usuarios WHERE universidad_id=$1 AND correo=$2`,
		universidadID, correo,
	).Scan(&u.ID, &u.UniversidadID, &u.RolID, &u.PasswordHash, &u.Activo)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	return &u, err
}

// CreateUsuario inserta el usuario base y su perfil de rol en una transacción.
func (a *UsuarioAdapter) CreateUsuario(ctx context.Context, data *domain.NewUsuarioData) (*domain.UsuarioInfo, error) {
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return nil, apperror.ErrInternal
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	id  := uuid.New()
	now := time.Now()

	_, err = tx.Exec(ctx,
		`INSERT INTO usuarios
		 (id, universidad_id, rol_id, nombres, apellidos, correo, password_hash, activo, creado_en, actualizado_en)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,TRUE,$8,$8)`,
		id, data.UniversidadID, data.RolID,
		data.Nombres, data.Apellidos, data.Correo, data.PasswordHash, now,
	)
	if err != nil {
		return nil, apperror.New(409, "el correo ya está registrado en esta universidad")
	}

	switch data.RolID {
	case shared.RolEstudiante:
		_, err = tx.Exec(ctx,
			`INSERT INTO estudiantes (usuario_id, universidad_id, codigo_upn, facultad, objetos_alerta)
			 VALUES ($1,$2,$3,$4,'{}')`,
			id, data.UniversidadID, data.CodigoUPN, data.Facultad,
		)
	case shared.RolConductor:
		_, err = tx.Exec(ctx,
			`INSERT INTO conductores (usuario_id, universidad_id, licencia, telefono)
			 VALUES ($1,$2,$3,$4)`,
			id, data.UniversidadID, data.Licencia, data.Telefono,
		)
	}
	if err != nil {
		return nil, apperror.New(500, "error creando perfil de usuario")
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, apperror.ErrInternal
	}

	return &domain.UsuarioInfo{
		ID:            id,
		UniversidadID: data.UniversidadID,
		RolID:         data.RolID,
		PasswordHash:  data.PasswordHash,
		Activo:        true,
	}, nil
}
