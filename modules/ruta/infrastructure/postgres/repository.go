// Package postgres implementa los repositorios del módulo ruta con PostGIS.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/helkore/rutas-backend/core/apperror"
	"github.com/helkore/rutas-backend/modules/ruta/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ─── Ruta ─────────────────────────────────────────────────────────────────────

type RutaRepository struct{ db *pgxpool.Pool }

func NewRutaRepository(db *pgxpool.Pool) *RutaRepository { return &RutaRepository{db} }

func coordsToWKT(coords []domain.Coordenada) string {
	if len(coords) < 2 {
		return ""
	}
	parts := make([]string, len(coords))
	for i, c := range coords {
		parts[i] = fmt.Sprintf("%f %f", c.Lng, c.Lat)
	}
	return "LINESTRING(" + strings.Join(parts, ",") + ")"
}

func parseGeoJSONLine(raw string) []domain.Coordenada {
	var gj struct {
		Coordinates [][]float64 `json:"coordinates"`
	}
	if err := json.Unmarshal([]byte(raw), &gj); err != nil {
		return nil
	}
	out := make([]domain.Coordenada, len(gj.Coordinates))
	for i, c := range gj.Coordinates {
		if len(c) >= 2 {
			out[i] = domain.Coordenada{Lng: c[0], Lat: c[1]}
		}
	}
	return out
}

func (r *RutaRepository) Create(ctx context.Context, ruta *domain.Ruta) (*domain.Ruta, error) {
	wkt := coordsToWKT(ruta.Trazado)
	var geoJSON *string
	var err error
	if wkt != "" {
		err = r.db.QueryRow(ctx,
			`INSERT INTO rutas (universidad_id,nombre,color_hex,trazado,margen_m,activa)
			 VALUES ($1,$2,$3,ST_GeomFromText($4,4326),$5,$6)
			 RETURNING id,creado_en,actualizado_en,ST_AsGeoJSON(trazado)`,
			ruta.UniversidadID, ruta.Nombre, ruta.ColorHex, wkt, ruta.MargenM, ruta.Activa,
		).Scan(&ruta.ID, &ruta.CreadoEn, &ruta.ActualizadoEn, &geoJSON)
	} else {
		err = r.db.QueryRow(ctx,
			`INSERT INTO rutas (universidad_id,nombre,color_hex,margen_m,activa)
			 VALUES ($1,$2,$3,$4,$5)
			 RETURNING id,creado_en,actualizado_en`,
			ruta.UniversidadID, ruta.Nombre, ruta.ColorHex, ruta.MargenM, ruta.Activa,
		).Scan(&ruta.ID, &ruta.CreadoEn, &ruta.ActualizadoEn)
	}
	if err != nil {
		return nil, err
	}
	if geoJSON != nil {
		ruta.Trazado = parseGeoJSONLine(*geoJSON)
	}
	return ruta, nil
}

func (r *RutaRepository) GetByID(ctx context.Context, id int, universidadID uuid.UUID) (*domain.Ruta, error) {
	var ruta domain.Ruta
	var geoJSON *string
	err := r.db.QueryRow(ctx,
		`SELECT id,universidad_id,nombre,color_hex,margen_m,activa,creado_en,actualizado_en,
		        CASE WHEN trazado IS NOT NULL THEN ST_AsGeoJSON(trazado) END
		 FROM rutas WHERE id=$1 AND universidad_id=$2`, id, universidadID,
	).Scan(&ruta.ID, &ruta.UniversidadID, &ruta.Nombre, &ruta.ColorHex,
		&ruta.MargenM, &ruta.Activa, &ruta.CreadoEn, &ruta.ActualizadoEn, &geoJSON)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if geoJSON != nil {
		ruta.Trazado = parseGeoJSONLine(*geoJSON)
	}
	return &ruta, nil
}

func (r *RutaRepository) List(ctx context.Context, universidadID uuid.UUID) ([]domain.Ruta, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id,universidad_id,nombre,color_hex,margen_m,activa,creado_en,actualizado_en
		 FROM rutas WHERE universidad_id=$1 ORDER BY nombre`, universidadID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.Ruta
	for rows.Next() {
		var ruta domain.Ruta
		if err := rows.Scan(&ruta.ID, &ruta.UniversidadID, &ruta.Nombre, &ruta.ColorHex,
			&ruta.MargenM, &ruta.Activa, &ruta.CreadoEn, &ruta.ActualizadoEn); err != nil {
			return nil, err
		}
		list = append(list, ruta)
	}
	return list, rows.Err()
}

func (r *RutaRepository) Update(ctx context.Context, ruta *domain.Ruta) error {
	tag, err := r.db.Exec(ctx,
		`UPDATE rutas SET nombre=$1,color_hex=$2,margen_m=$3,activa=$4,actualizado_en=NOW() WHERE id=$5`,
		ruta.Nombre, ruta.ColorHex, ruta.MargenM, ruta.Activa, ruta.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperror.ErrNotFound
	}
	return nil
}

func (r *RutaRepository) AddParadero(ctx context.Context, rutaID, paraderoID int, orden int16) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO ruta_paraderos (ruta_id,paradero_id,orden) VALUES ($1,$2,$3)
		 ON CONFLICT (ruta_id,paradero_id) DO UPDATE SET orden=$3`, rutaID, paraderoID, orden)
	return err
}

func (r *RutaRepository) RemoveParadero(ctx context.Context, rutaID, paraderoID int) error {
	_, err := r.db.Exec(ctx,
		`DELETE FROM ruta_paraderos WHERE ruta_id=$1 AND paradero_id=$2`, rutaID, paraderoID)
	return err
}

func (r *RutaRepository) GetParaderos(ctx context.Context, rutaID int) ([]domain.RutaParadero, error) {
	rows, err := r.db.Query(ctx,
		`SELECT rp.ruta_id,rp.paradero_id,rp.orden,
		        p.nombre,p.descripcion,ST_Y(p.ubicacion::geometry),ST_X(p.ubicacion::geometry),
		        p.es_terminal,p.activo,p.universidad_id
		 FROM ruta_paraderos rp JOIN paraderos p ON p.id=rp.paradero_id
		 WHERE rp.ruta_id=$1 ORDER BY rp.orden`, rutaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.RutaParadero
	for rows.Next() {
		rp := domain.RutaParadero{Paradero: &domain.Paradero{}}
		if err := rows.Scan(&rp.RutaID, &rp.ParaderoID, &rp.Orden,
			&rp.Paradero.Nombre, &rp.Paradero.Descripcion,
			&rp.Paradero.Lat, &rp.Paradero.Lng,
			&rp.Paradero.EsTerminal, &rp.Paradero.Activo, &rp.Paradero.UniversidadID); err != nil {
			return nil, err
		}
		rp.Paradero.ID = rp.ParaderoID
		list = append(list, rp)
	}
	return list, rows.Err()
}

// ─── Paradero ─────────────────────────────────────────────────────────────────

type ParaderoRepository struct{ db *pgxpool.Pool }

func NewParaderoRepository(db *pgxpool.Pool) *ParaderoRepository { return &ParaderoRepository{db} }

func (r *ParaderoRepository) Create(ctx context.Context, p *domain.Paradero) (*domain.Paradero, error) {
	err := r.db.QueryRow(ctx,
		`INSERT INTO paraderos (universidad_id,nombre,descripcion,ubicacion,es_terminal,activo)
		 VALUES ($1,$2,$3,ST_SetSRID(ST_MakePoint($5,$4),4326),$6,$7)
		 RETURNING id`,
		p.UniversidadID, p.Nombre, p.Descripcion, p.Lat, p.Lng, p.EsTerminal, p.Activo,
	).Scan(&p.ID)
	return p, err
}

func (r *ParaderoRepository) GetByID(ctx context.Context, id int, universidadID uuid.UUID) (*domain.Paradero, error) {
	var p domain.Paradero
	err := r.db.QueryRow(ctx,
		`SELECT id,universidad_id,nombre,descripcion,
		        ST_Y(ubicacion::geometry),ST_X(ubicacion::geometry),es_terminal,activo
		 FROM paraderos WHERE id=$1 AND universidad_id=$2`, id, universidadID,
	).Scan(&p.ID, &p.UniversidadID, &p.Nombre, &p.Descripcion, &p.Lat, &p.Lng, &p.EsTerminal, &p.Activo)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	return &p, err
}

func (r *ParaderoRepository) List(ctx context.Context, universidadID uuid.UUID) ([]domain.Paradero, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id,universidad_id,nombre,descripcion,
		        ST_Y(ubicacion::geometry),ST_X(ubicacion::geometry),es_terminal,activo
		 FROM paraderos WHERE universidad_id=$1 AND activo=TRUE ORDER BY nombre`, universidadID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.Paradero
	for rows.Next() {
		var p domain.Paradero
		if err := rows.Scan(&p.ID, &p.UniversidadID, &p.Nombre, &p.Descripcion,
			&p.Lat, &p.Lng, &p.EsTerminal, &p.Activo); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (r *ParaderoRepository) Update(ctx context.Context, p *domain.Paradero) error {
	tag, err := r.db.Exec(ctx,
		`UPDATE paraderos SET nombre=$1,descripcion=$2,
		        ubicacion=ST_SetSRID(ST_MakePoint($4,$3),4326),es_terminal=$5,activo=$6
		 WHERE id=$7`,
		p.Nombre, p.Descripcion, p.Lat, p.Lng, p.EsTerminal, p.Activo, p.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperror.ErrNotFound
	}
	return nil
}
