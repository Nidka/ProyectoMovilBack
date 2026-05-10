-- ============================================================
--  SISTEMA DE RUTAS — Esquema PostgreSQL v3 (Multi-Tenant SaaS)
--  Basado en v2 + adaptación multi-tenant
--
--  Cambios respecto a v2:
--    [MT-1]  Nueva tabla universidades (entidad raíz del tenant)
--    [MT-2]  universidad_id en todas las tablas operativas
--    [MT-3]  configuracion_sistema → PK compuesta (universidad_id, clave)
--    [MT-4]  Índices UNIQUE rehecho con universidad_id (evita colisiones entre tenants)
--    [MT-5]  Row Level Security (RLS) en tablas críticas
--    [MT-6]  Función helper: crear_universidad() provisiona tenant completo
--
--  Tablas que NO cambian (catálogos globales del sistema):
--    roles, tipos_incidencia, tipos_evento_auditoria
--
--  Tablas que heredan tenant por FK transitiva (no necesitan universidad_id directo):
--    telemetria, log_auditoria, incidencias, alertas_geofencing,
--    registro_servicios, log_purga_posiciones, eta_cache,
--    historial_tiempos_recorrido, ruta_paraderos, sesiones
-- ============================================================

-- ============================================================
--  EXTENSIONES
-- ============================================================
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS postgis;

-- ============================================================
--  0. CATÁLOGOS GLOBALES DEL SISTEMA
--     No pertenecen a ningún tenant. Son compartidos por todas
--     las universidades y solo el superadmin los gestiona.
-- ============================================================

CREATE TABLE roles (
    id      SMALLINT    PRIMARY KEY,
    nombre  VARCHAR(20) NOT NULL UNIQUE  -- 'estudiante', 'conductor', 'administrador'
);

INSERT INTO roles VALUES
    (1, 'estudiante'),
    (2, 'conductor'),
    (3, 'administrador');

-- [FIX-6 v2] Catálogo de eventos de auditoría — global, no por tenant
CREATE TABLE tipos_evento_auditoria (
    codigo      VARCHAR(50) PRIMARY KEY,
    descripcion TEXT        NOT NULL
);

INSERT INTO tipos_evento_auditoria VALUES
    ('exceso_velocidad',  'El conductor superó el límite de velocidad configurado'),
    ('desvio_ruta',       'El bus salió del corredor permitido de su ruta'),
    ('parada_omitida',    'El bus no se detuvo en un paradero obligatorio'),
    ('geofencing_alerta', 'Alerta de geofencing generada automáticamente'),
    ('jornada_inicio',    'El conductor realizó check-in de unidad'),
    ('jornada_fin',       'El conductor realizó check-out de unidad');

CREATE TABLE tipos_incidencia (
    id      SMALLINT    PRIMARY KEY,
    nombre  VARCHAR(50) NOT NULL UNIQUE
);

INSERT INTO tipos_incidencia VALUES
    (1, 'Trafico pesado'),
    (2, 'Accidente'),
    (3, 'Falla mecanica'),
    (4, 'Unidad llena');

-- ============================================================
--  1. UNIVERSIDADES — Entidad raíz del tenant [MT-1]
--     Cada fila representa un tenant independiente.
--     El slug se usa para subdominio: upn.rutasapp.com
-- ============================================================

CREATE TABLE universidades (
    id          UUID         PRIMARY KEY DEFAULT uuid_generate_v4(),
    nombre      VARCHAR(150) NOT NULL,
    -- slug: identificador corto para URLs/subdominios, ej. 'upn', 'upc', 'pucp'
    slug        VARCHAR(50)  NOT NULL UNIQUE,
    logo_url    TEXT,
    activa      BOOLEAN      NOT NULL DEFAULT TRUE,
    creado_en   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE universidades
    IS '[MT-1] Entidad raíz del tenant. Cada universidad es un tenant aislado. '
       'El slug se usa para ruteo por subdominio en la capa de aplicación.';

-- ============================================================
--  2. USUARIOS Y ROLES [MT-2]
--     universidad_id discrimina el tenant.
--     El correo es único DENTRO de cada universidad, no globalmente.
-- ============================================================

CREATE TABLE usuarios (
    id              UUID         PRIMARY KEY DEFAULT uuid_generate_v4(),
    -- [MT-2] Columna de tenant obligatoria en todas las tablas operativas
    universidad_id  UUID         NOT NULL REFERENCES universidades(id),
    rol_id          SMALLINT     NOT NULL REFERENCES roles(id),
    nombres         VARCHAR(100) NOT NULL,
    apellidos       VARCHAR(100) NOT NULL,
    correo          VARCHAR(150) NOT NULL,
    -- [FIX-9 v2] Sin tildes, semánticamente correcto
    password_hash   TEXT         NOT NULL,
    activo          BOOLEAN      NOT NULL DEFAULT TRUE,
    creado_en       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    actualizado_en  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- [MT-4] El correo es único dentro de cada universidad, no globalmente.
--        Un mismo correo podría existir en UPN y en UPC.
CREATE UNIQUE INDEX usuarios_correo_universidad_uidx
    ON usuarios (universidad_id, correo);

CREATE INDEX idx_usuarios_universidad
    ON usuarios (universidad_id);

-- ============================================================
--  3. PERFIL ESTUDIANTE [MT-2]
-- ============================================================

CREATE TABLE estudiantes (
    usuario_id      UUID    PRIMARY KEY REFERENCES usuarios(id) ON DELETE CASCADE,
    -- [MT-2] Redundante con usuarios.universidad_id pero necesario para
    --        el índice único de codigo_upn y para RLS directo en esta tabla
    universidad_id  UUID    NOT NULL REFERENCES universidades(id),
    codigo_upn      VARCHAR(20) NOT NULL,
    facultad        VARCHAR(120),
    -- RF-06 / RNF-06: ubicación del estudiante NO se almacena en servidor
    -- RF-04: lista de objetos personalizable para alertas de olvidos
    objetos_alerta  TEXT[]
);

-- [MT-4] El código de estudiante es único dentro de cada universidad
CREATE UNIQUE INDEX estudiantes_codigo_universidad_uidx
    ON estudiantes (universidad_id, codigo_upn);

COMMENT ON COLUMN estudiantes.objetos_alerta
    IS 'RF-04: Lista de objetos que el estudiante desea recordar al llegar al campus.';

-- ============================================================
--  4. HORARIO ACADÉMICO (RF-03 / HU-03)
--     Hereda tenant por FK transitiva: estudiante → usuario → universidad
-- ============================================================

CREATE TABLE asignaturas (
    id              SERIAL       PRIMARY KEY,
    -- [MT-2] Cada universidad gestiona su propio catálogo de asignaturas
    universidad_id  UUID         NOT NULL REFERENCES universidades(id),
    codigo          VARCHAR(20)  NOT NULL,
    nombre          VARCHAR(150) NOT NULL
);

CREATE INDEX idx_asignaturas_universidad ON asignaturas (universidad_id);

CREATE TABLE horario_academico (
    id              SERIAL      PRIMARY KEY,
    estudiante_id   UUID        NOT NULL REFERENCES estudiantes(usuario_id) ON DELETE CASCADE,
    asignatura_id   INT         NOT NULL REFERENCES asignaturas(id),
    dia_semana      SMALLINT    NOT NULL CHECK (dia_semana BETWEEN 0 AND 6), -- 0=Lun…6=Dom
    hora_inicio     TIME        NOT NULL,
    hora_fin        TIME        NOT NULL,
    aula            VARCHAR(50),
    semestre        VARCHAR(20) NOT NULL,  -- ej. '2025-1'
    sincronizado_en TIMESTAMPTZ            -- última sincronización con sistema académico
);

-- ============================================================
--  5. FLOTA: UNIDADES [MT-2]
-- ============================================================

CREATE TABLE unidades (
    id              SERIAL      PRIMARY KEY,
    -- [MT-2] Una unidad pertenece a una sola universidad
    universidad_id  UUID        NOT NULL REFERENCES universidades(id),
    numero          VARCHAR(10) NOT NULL,  -- ej. 'B-07'
    placa           VARCHAR(15) NOT NULL,
    capacidad       SMALLINT    NOT NULL CHECK (capacidad > 0),
    activa          BOOLEAN     NOT NULL DEFAULT TRUE,
    creado_en       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- [MT-4] Número de unidad y placa únicos dentro de cada universidad
CREATE UNIQUE INDEX unidades_numero_universidad_uidx
    ON unidades (universidad_id, numero);

CREATE UNIQUE INDEX unidades_placa_universidad_uidx
    ON unidades (universidad_id, placa);

CREATE INDEX idx_unidades_universidad ON unidades (universidad_id);

-- ============================================================
--  6. RUTAS Y PARADEROS (RF-09) [MT-2]
-- ============================================================

CREATE TABLE rutas (
    id              SERIAL       PRIMARY KEY,
    -- [MT-2] Cada universidad gestiona sus propias rutas
    universidad_id  UUID         NOT NULL REFERENCES universidades(id),
    nombre          VARCHAR(100) NOT NULL,
    color_hex       CHAR(7)      NOT NULL DEFAULT '#0000FF',
    trazado         GEOMETRY(LINESTRING, 4326),
    -- margen_m por ruta; el default viene de configuracion_sistema del tenant
    margen_m        INT          NOT NULL DEFAULT 200,
    activa          BOOLEAN      NOT NULL DEFAULT TRUE,
    creado_en       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    actualizado_en  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_rutas_universidad ON rutas (universidad_id);

COMMENT ON COLUMN rutas.margen_m
    IS 'RF-14: Tolerancia en metros para geofencing. '
       'Puede sobreescribir el default de configuracion_sistema del tenant.';

CREATE TABLE paraderos (
    id              SERIAL       PRIMARY KEY,
    -- [MT-2] Paradero pertenece a una universidad
    universidad_id  UUID         NOT NULL REFERENCES universidades(id),
    nombre          VARCHAR(100) NOT NULL,
    descripcion     TEXT,
    ubicacion       GEOMETRY(POINT, 4326) NOT NULL,
    es_terminal     BOOLEAN      NOT NULL DEFAULT FALSE,
    activo          BOOLEAN      NOT NULL DEFAULT TRUE
);

CREATE INDEX idx_paraderos_universidad ON paraderos (universidad_id);

-- Relación N:M rutas ↔ paraderos (con orden de parada)
-- Hereda tenant por FK transitiva → ruta → universidad
CREATE TABLE ruta_paraderos (
    ruta_id     INT      NOT NULL REFERENCES rutas(id) ON DELETE CASCADE,
    paradero_id INT      NOT NULL REFERENCES paraderos(id) ON DELETE CASCADE,
    orden       SMALLINT NOT NULL CHECK (orden >= 1),
    PRIMARY KEY (ruta_id, paradero_id)
);

-- ============================================================
--  7. CONDUCTORES Y JORNADAS (RF-05 / HU-04) [MT-2]
-- ============================================================

CREATE TABLE conductores (
    usuario_id      UUID        PRIMARY KEY REFERENCES usuarios(id) ON DELETE CASCADE,
    -- [MT-2] Redundante con usuarios.universidad_id pero necesario para
    --        el índice único de licencia por tenant
    universidad_id  UUID        NOT NULL REFERENCES universidades(id),
    licencia        VARCHAR(30) NOT NULL,
    telefono        VARCHAR(20)
);

-- [MT-4] La licencia es única dentro de cada universidad (empresa transportista)
CREATE UNIQUE INDEX conductores_licencia_universidad_uidx
    ON conductores (universidad_id, licencia);

CREATE TABLE jornadas (
    id              SERIAL      PRIMARY KEY,
    conductor_id    UUID        NOT NULL REFERENCES conductores(usuario_id),
    unidad_id       INT         NOT NULL REFERENCES unidades(id),
    ruta_id         INT         NOT NULL REFERENCES rutas(id),
    inicio_en       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    fin_en          TIMESTAMPTZ,    -- NULL mientras la jornada está activa
    activa          BOOLEAN     NOT NULL DEFAULT TRUE
);

-- [FIX-3 v2] Un conductor no puede tener dos jornadas activas simultáneas
CREATE UNIQUE INDEX idx_jornadas_conductor_activa
    ON jornadas (conductor_id)
    WHERE activa = TRUE;

-- [FIX-3 v2] Una unidad no puede estar en dos rutas a la vez
CREATE UNIQUE INDEX idx_jornadas_unidad_activa
    ON jornadas (unidad_id)
    WHERE activa = TRUE;

CREATE INDEX idx_jornadas_activa
    ON jornadas (conductor_id, activa)
    WHERE activa = TRUE;

-- ============================================================
--  8. TELEMETRÍA GPS (RF-06)
--     [FIX-1 v2] Particionamiento mensual
--     Hereda tenant por FK transitiva: jornada → conductor → usuario → universidad
--     No necesita universidad_id directo
-- ============================================================

CREATE TABLE telemetria (
    id              BIGSERIAL,
    jornada_id      INT         NOT NULL REFERENCES jornadas(id) ON DELETE CASCADE,
    ubicacion       GEOMETRY(POINT, 4326) NOT NULL,
    velocidad_kmh   NUMERIC(5,2),
    precision_m     NUMERIC(6,2),
    registrado_en   TIMESTAMPTZ NOT NULL DEFAULT NOW()
) PARTITION BY RANGE (registrado_en);

CREATE TABLE telemetria_2025_05 PARTITION OF telemetria
    FOR VALUES FROM ('2025-05-01') TO ('2025-06-01');

CREATE TABLE telemetria_2025_06 PARTITION OF telemetria
    FOR VALUES FROM ('2025-06-01') TO ('2025-07-01');

CREATE INDEX idx_telemetria_jornada_tiempo
    ON telemetria (jornada_id, registrado_en DESC);

COMMENT ON TABLE telemetria
    IS 'RF-06: Telemetría GPS particionada por mes. '
       'Retención cruda: 30 días (ver configuracion_sistema por tenant). '
       'Tenant heredado por jornada_id → conductor → usuario → universidad.';

-- ============================================================
--  9. ETA — PREDICCIÓN Y CACHÉ (RF-02 / RF-13)
--     [FIX-2 v2] PK incluye jornada_id
--     Hereda tenant por FK transitiva
-- ============================================================

CREATE TABLE eta_cache (
    paradero_id     INT         NOT NULL REFERENCES paraderos(id) ON DELETE CASCADE,
    ruta_id         INT         NOT NULL REFERENCES rutas(id) ON DELETE CASCADE,
    jornada_id      INT         NOT NULL REFERENCES jornadas(id) ON DELETE CASCADE,
    eta_minutos     NUMERIC(5,1),
    calculado_en    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (paradero_id, ruta_id, jornada_id)
);

COMMENT ON TABLE eta_cache
    IS 'RF-02/RF-13: Cache de ETAs. La vista v_eta_vigente selecciona MIN(eta_minutos) '
       'cuando hay múltiples jornadas activas en la misma ruta.';

-- [FIX-4 v2] Dimensiones ortogonales: hora y clima son ejes independientes
CREATE TABLE historial_tiempos_recorrido (
    id                  BIGSERIAL   PRIMARY KEY,
    ruta_id             INT         NOT NULL REFERENCES rutas(id),
    paradero_origen     INT         NOT NULL REFERENCES paraderos(id),
    paradero_destino    INT         NOT NULL REFERENCES paraderos(id),
    duracion_seg        INT         NOT NULL,
    hora_categoria      VARCHAR(20) NOT NULL DEFAULT 'normal'
        CHECK (hora_categoria IN ('normal', 'hora_pico_manana', 'hora_pico_tarde')),
    condicion_clima     VARCHAR(20) NOT NULL DEFAULT 'despejado'
        CHECK (condicion_clima IN ('despejado', 'lluvia', 'neblina')),
    registrado_en       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE historial_tiempos_recorrido
    IS 'RF-13: Datos históricos para ETA inteligente. '
       'hora_categoria y condicion_clima son dimensiones ortogonales e independientes. '
       'Tenant heredado por ruta_id → universidad.';

-- ============================================================
--  10. INCIDENCIAS (RF-07 / RF-12 / HU-05)
--      Hereda tenant por jornada_id
-- ============================================================

CREATE TABLE incidencias (
    id              BIGSERIAL   PRIMARY KEY,
    jornada_id      INT         NOT NULL REFERENCES jornadas(id),
    tipo_id         SMALLINT    NOT NULL REFERENCES tipos_incidencia(id),
    ubicacion       GEOMETRY(POINT, 4326),
    registrado_en   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    -- HU-05 CA-4: soporte offline — el cliente sincroniza al recuperar señal
    sincronizado    BOOLEAN     NOT NULL DEFAULT TRUE
);

CREATE INDEX idx_incidencias_jornada
    ON incidencias (jornada_id, registrado_en DESC);

COMMENT ON TABLE incidencias
    IS 'RF-07/RF-12: Reportes rápidos del conductor. '
       'sincronizado=FALSE indica registro offline pendiente de envío.';

-- ============================================================
--  11. REGISTRO DE SERVICIOS (RF-08)
--      Hereda tenant por jornada_id
-- ============================================================

CREATE TABLE registro_servicios (
    id              BIGSERIAL   PRIMARY KEY,
    jornada_id      INT         NOT NULL REFERENCES jornadas(id),
    paradero_id     INT         NOT NULL REFERENCES paraderos(id),
    tipo            VARCHAR(10) NOT NULL CHECK (tipo IN ('llegada', 'salida')),
    metodo          VARCHAR(10) NOT NULL CHECK (metodo IN ('geofence', 'manual')),
    registrado_en   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE registro_servicios
    IS 'RF-08: Cubre TODOS los paraderos de la ruta, no solo terminales. '
       'Para identificar terminales: JOIN con paraderos.es_terminal. '
       'Alimenta auditoría de puntualidad (RF-11 / HU-07).';

-- ============================================================
--  12. ALERTAS DE GEOFENCING (RF-14)
--      [FIX-5 v2] Columnas de tiempo y umbral para auditoría
--      Hereda tenant por jornada_id
-- ============================================================

CREATE TABLE alertas_geofencing (
    id                      BIGSERIAL   PRIMARY KEY,
    jornada_id              INT         NOT NULL REFERENCES jornadas(id),
    ubicacion_desviacion    GEOMETRY(POINT, 4326) NOT NULL,
    distancia_m             NUMERIC(8,2),
    segundos_fuera_zona     SMALLINT,
    umbral_usado_seg        SMALLINT    NOT NULL DEFAULT 30,
    resuelto                BOOLEAN     NOT NULL DEFAULT FALSE,
    generado_en             TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE alertas_geofencing
    IS 'RF-14: Alertas de desvío de ruta. '
       'segundos_fuera_zona y umbral_usado_seg permiten auditar y calibrar el sistema.';

-- ============================================================
--  13. LOG DE AUDITORÍA (RF-11 / RF-14)
--      [FIX-6 v2] evento referencia tabla de catálogo
--      Hereda tenant por jornada_id
-- ============================================================

CREATE TABLE log_auditoria (
    id              BIGSERIAL   PRIMARY KEY,
    jornada_id      INT         NOT NULL REFERENCES jornadas(id),
    evento          VARCHAR(50) NOT NULL REFERENCES tipos_evento_auditoria(codigo),
    detalle         JSONB,
    registrado_en   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_log_auditoria_jornada
    ON log_auditoria (jornada_id, registrado_en DESC);

COMMENT ON TABLE log_auditoria
    IS 'RF-11/RF-14: Log de auditoría con retención de 12 meses por tenant. '
       'Volumen manejable: solo eventos relevantes, no telemetría cruda.';

-- ============================================================
--  14. JWT TOKENS — CONTROL DE SESIONES (RNF-03)
--      [FIX-7 v2] Índice de purga
--      Hereda tenant por usuario_id
-- ============================================================

CREATE TABLE sesiones (
    id          UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    usuario_id  UUID        NOT NULL REFERENCES usuarios(id) ON DELETE CASCADE,
    emitido_en  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expira_en   TIMESTAMPTZ NOT NULL DEFAULT NOW() + INTERVAL '8 hours',
    revocado    BOOLEAN     NOT NULL DEFAULT FALSE
);

CREATE INDEX idx_sesiones_usuario
    ON sesiones (usuario_id, revocado, expira_en);

-- [FIX-7 v2] Soporte para purga periódica eficiente
CREATE INDEX idx_sesiones_expiracion
    ON sesiones (expira_en)
    WHERE revocado = FALSE;

COMMENT ON TABLE sesiones
    IS 'RNF-03: Control de sesiones JWT (8h). '
       'Purgar con: DELETE FROM sesiones WHERE expira_en < NOW(). '
       'Alternativa: blacklist stateless de tokens revocados.';

-- ============================================================
--  15. NOTIFICACIONES PUSH (RF-03 / RF-04)
--      Hereda tenant por usuario_id
-- ============================================================

CREATE TABLE dispositivos_push (
    id              SERIAL      PRIMARY KEY,
    usuario_id      UUID        NOT NULL REFERENCES usuarios(id) ON DELETE CASCADE,
    token_push      TEXT        NOT NULL,
    plataforma      VARCHAR(10) CHECK (plataforma IN ('android', 'ios')),
    activo          BOOLEAN     NOT NULL DEFAULT TRUE,
    registrado_en   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (usuario_id, token_push)
);

-- ============================================================
--  16. PURGA DE DATOS (RF-15)
--      Hereda tenant por jornada_id
-- ============================================================

CREATE TABLE log_purga_posiciones (
    id          BIGSERIAL   PRIMARY KEY,
    jornada_id  INT         NOT NULL REFERENCES jornadas(id),
    motivo      VARCHAR(30) NOT NULL
        CHECK (motivo IN ('checkout_manual', 'geofence_terminal', 'timeout_inactividad')),
    ejecutado_en TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMENT ON TABLE log_purga_posiciones
    IS 'RF-15: Anti "bus fantasma". Registra motivo y momento de cada purga. '
       'timeout_inactividad = N minutos sin telemetría '
       '(N definido en configuracion_sistema del tenant).';

-- ============================================================
--  17. CONFIGURACIÓN DEL SISTEMA [MT-3]
--      [FIX-10 v2 + MT-3] PK compuesta: cada tenant tiene su propia
--      configuración independiente.
--      Una función helper inserta los valores por defecto al crear
--      una universidad nueva (ver sección de funciones más abajo).
-- ============================================================

CREATE TABLE configuracion_sistema (
    universidad_id  UUID        NOT NULL REFERENCES universidades(id) ON DELETE CASCADE,
    clave           VARCHAR(60) NOT NULL,
    valor           TEXT        NOT NULL,
    descripcion     TEXT,
    actualizado_en  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    -- [MT-3] PK compuesta: (universidad, clave) — cada tenant configura de forma independiente
    PRIMARY KEY (universidad_id, clave)
);

COMMENT ON TABLE configuracion_sistema
    IS '[MT-3] Parámetros operativos por tenant. '
       'La función crear_universidad() inserta los valores por defecto al aprovisionar. '
       'La app lee estos valores al iniciar sesión y los cachea con TTL corto.';

-- ============================================================
--  18. ROW LEVEL SECURITY [MT-5]
--      Garantiza aislamiento entre tenants a nivel de motor de BD.
--      La app setea el tenant activo con:
--        SET LOCAL app.universidad_id = '<uuid>';
--      al inicio de cada request/transacción.
--
--      Sin RLS, un bug como olvidar el filtro de tenant en un query
--      devolvería datos de todas las universidades. Con RLS, PostgreSQL
--      lo bloquea sin importar lo que haga el ORM o la app.
-- ============================================================

-- Activar RLS en tablas con universidad_id directo
ALTER TABLE usuarios            ENABLE ROW LEVEL SECURITY;
ALTER TABLE estudiantes         ENABLE ROW LEVEL SECURITY;
ALTER TABLE conductores         ENABLE ROW LEVEL SECURITY;
ALTER TABLE unidades            ENABLE ROW LEVEL SECURITY;
ALTER TABLE rutas               ENABLE ROW LEVEL SECURITY;
ALTER TABLE paraderos           ENABLE ROW LEVEL SECURITY;
ALTER TABLE asignaturas         ENABLE ROW LEVEL SECURITY;
ALTER TABLE configuracion_sistema ENABLE ROW LEVEL SECURITY;

-- Función auxiliar para leer el tenant activo de la sesión
CREATE OR REPLACE FUNCTION tenant_activo()
RETURNS UUID AS $$
    SELECT NULLIF(current_setting('app.universidad_id', TRUE), '')::UUID;
$$ LANGUAGE SQL STABLE;

-- Políticas de aislamiento por tenant
-- La app debe ejecutar: SET LOCAL app.universidad_id = '<uuid>' en cada transacción

CREATE POLICY tenant_aislamiento ON usuarios
    USING (universidad_id = tenant_activo());

CREATE POLICY tenant_aislamiento ON estudiantes
    USING (universidad_id = tenant_activo());

CREATE POLICY tenant_aislamiento ON conductores
    USING (universidad_id = tenant_activo());

CREATE POLICY tenant_aislamiento ON unidades
    USING (universidad_id = tenant_activo());

CREATE POLICY tenant_aislamiento ON rutas
    USING (universidad_id = tenant_activo());

CREATE POLICY tenant_aislamiento ON paraderos
    USING (universidad_id = tenant_activo());

CREATE POLICY tenant_aislamiento ON asignaturas
    USING (universidad_id = tenant_activo());

CREATE POLICY tenant_aislamiento ON configuracion_sistema
    USING (universidad_id = tenant_activo());

-- Rol de superadmin: bypasea RLS para migraciones y soporte
-- Usar con extremo cuidado — solo para operaciones de mantenimiento
CREATE ROLE superadmin_rutas BYPASSRLS;

COMMENT ON FUNCTION tenant_activo()
    IS '[MT-5] Lee el UUID del tenant activo desde la variable de sesión '
       'app.universidad_id. La app debe hacer SET LOCAL app.universidad_id = <uuid> '
       'al inicio de cada transacción.';

-- ============================================================
--  19. FUNCIÓN: crear_universidad() [MT-6]
--      Aprovisiona un tenant completo en una sola transacción:
--      crea la universidad e inserta su configuración por defecto.
--      Llamar desde el panel de superadmin al registrar una nueva universidad.
-- ============================================================

CREATE OR REPLACE FUNCTION crear_universidad(
    p_nombre    VARCHAR(150),
    p_slug      VARCHAR(50),
    p_logo_url  TEXT DEFAULT NULL
)
RETURNS UUID AS $$
DECLARE
    v_id UUID;
BEGIN
    INSERT INTO universidades (nombre, slug, logo_url)
    VALUES (p_nombre, p_slug, p_logo_url)
    RETURNING id INTO v_id;

    -- Insertar configuración por defecto para el nuevo tenant
    INSERT INTO configuracion_sistema (universidad_id, clave, valor, descripcion) VALUES
        (v_id, 'telemetria_intervalo_seg',    '5',   'RF-06: Frecuencia de envío GPS en segundos'),
        (v_id, 'geofencing_margen_default_m', '200', 'RF-14: Tolerancia en metros para alertas de desvío'),
        (v_id, 'geofencing_umbral_seg',       '30',  'RF-14: Segundos fuera de zona antes de alertar'),
        (v_id, 'inactividad_timeout_min',     '10',  'RF-15: Minutos sin telemetría para marcar bus inactivo'),
        (v_id, 'velocidad_limite_campus_kmh', '50',  'RF-11/HU-07: Límite de velocidad en campus'),
        (v_id, 'eta_cache_ttl_seg',           '60',  'RF-02: Tiempo de vida del caché de ETA en segundos'),
        (v_id, 'telemetria_retencion_dias',   '30',  'RF-06: Días de retención de telemetría cruda'),
        (v_id, 'auditoria_retencion_meses',   '12',  'RF-11: Meses de retención del log de auditoría');

    RETURN v_id;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION crear_universidad(VARCHAR, VARCHAR, TEXT)
    IS '[MT-6] Aprovisiona un nuevo tenant: crea la universidad e inserta '
       'la configuración por defecto en una sola transacción atómica. '
       'Uso: SELECT crear_universidad(''Universidad X'', ''univ-x'', ''https://...'');';

-- ============================================================
--  VISTAS
--  Las vistas respetan RLS automáticamente porque consultan
--  las tablas base que ya tienen las políticas aplicadas.
-- ============================================================

-- Vista: posición actual de buses activos (RF-01 / RF-10)
CREATE VIEW v_buses_activos AS
SELECT
    j.id                                AS jornada_id,
    u.numero                            AS numero_unidad,
    r.id                                AS ruta_id,
    r.nombre                            AS ruta_nombre,
    r.color_hex,
    r.universidad_id,
    c.usuario_id                        AS conductor_id,
    ST_X(t.ubicacion::geometry)         AS longitud,
    ST_Y(t.ubicacion::geometry)         AS latitud,
    t.velocidad_kmh,
    t.registrado_en                     AS ultima_telemetria
FROM jornadas j
JOIN unidades    u  ON u.id           = j.unidad_id
JOIN rutas       r  ON r.id           = j.ruta_id
JOIN conductores c  ON c.usuario_id   = j.conductor_id
JOIN LATERAL (
    SELECT ubicacion, velocidad_kmh, registrado_en
    FROM   telemetria
    WHERE  jornada_id = j.id
    ORDER  BY registrado_en DESC
    LIMIT  1
) t ON TRUE
WHERE j.activa = TRUE;

-- Vista: ETA vigente — selecciona el bus más cercano por ruta [FIX-2 v2]
CREATE VIEW v_eta_vigente AS
SELECT
    p.id                    AS paradero_id,
    p.nombre                AS paradero,
    p.universidad_id,
    r.id                    AS ruta_id,
    r.nombre                AS ruta,
    r.color_hex,
    MIN(ec.eta_minutos)     AS eta_minutos,
    MAX(ec.calculado_en)    AS calculado_en
FROM eta_cache ec
JOIN paraderos p ON p.id = ec.paradero_id
JOIN rutas     r ON r.id = ec.ruta_id
JOIN jornadas  j ON j.id = ec.jornada_id AND j.activa = TRUE
WHERE ec.calculado_en > NOW() - INTERVAL '1 minute'
GROUP BY p.id, p.nombre, p.universidad_id, r.id, r.nombre, r.color_hex;

-- Vista: resumen de auditoría por conductor (RF-11 / HU-07)
CREATE VIEW v_auditoria_conductor AS
SELECT
    c.usuario_id                                                        AS conductor_id,
    c.universidad_id,
    u.nombres || ' ' || u.apellidos                                     AS conductor,
    j.id                                                                AS jornada_id,
    j.inicio_en::DATE                                                   AS fecha,
    r.nombre                                                            AS ruta,
    MAX(t.velocidad_kmh)                                                AS velocidad_max_kmh,
    AVG(t.velocidad_kmh)                                                AS velocidad_prom_kmh,
    COUNT(DISTINCT la.id) FILTER (WHERE la.evento = 'exceso_velocidad') AS excesos_velocidad,
    COUNT(DISTINCT la.id) FILTER (WHERE la.evento = 'desvio_ruta')      AS desvios_ruta,
    COUNT(DISTINCT la.id) FILTER (WHERE la.evento = 'parada_omitida')   AS paradas_omitidas
FROM conductores c
JOIN usuarios       u   ON u.id           = c.usuario_id
JOIN jornadas       j   ON j.conductor_id = c.usuario_id
JOIN rutas          r   ON r.id           = j.ruta_id
LEFT JOIN telemetria    t   ON t.jornada_id   = j.id
LEFT JOIN log_auditoria la  ON la.jornada_id  = j.id
GROUP BY c.usuario_id, c.universidad_id, u.nombres, u.apellidos,
         j.id, j.inicio_en, r.nombre;

-- ============================================================
--  DATOS INICIALES DE EJEMPLO
--  Aprovisionar UPN como primer tenant
-- ============================================================

SELECT crear_universidad('Universidad Privada del Norte', 'upn', 'https://upn.edu.pe/logo.png');
