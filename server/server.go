// Package server wires all modules together and owns the HTTP server lifecycle.
package server

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/helkore/rutas-backend/docs"
	"github.com/helkore/rutas-backend/core/config"
	"github.com/helkore/rutas-backend/core/database"
	"github.com/helkore/rutas-backend/core/jwt"
	"github.com/helkore/rutas-backend/core/middleware"

	authApp   "github.com/helkore/rutas-backend/modules/auth/application"
	authDel   "github.com/helkore/rutas-backend/modules/auth/delivery"
	authInfra "github.com/helkore/rutas-backend/modules/auth/infrastructure/postgres"

	configApp   "github.com/helkore/rutas-backend/modules/configuracion/application"
	configDel   "github.com/helkore/rutas-backend/modules/configuracion/delivery"
	configInfra "github.com/helkore/rutas-backend/modules/configuracion/infrastructure/postgres"

	etaApp   "github.com/helkore/rutas-backend/modules/eta/application"
	etaDel   "github.com/helkore/rutas-backend/modules/eta/delivery"
	etaInfra "github.com/helkore/rutas-backend/modules/eta/infrastructure/postgres"

	flotaApp   "github.com/helkore/rutas-backend/modules/flota/application"
	flotaDel   "github.com/helkore/rutas-backend/modules/flota/delivery"
	flotaInfra "github.com/helkore/rutas-backend/modules/flota/infrastructure/postgres"

	incidenciaApp   "github.com/helkore/rutas-backend/modules/incidencia/application"
	incidenciaDel   "github.com/helkore/rutas-backend/modules/incidencia/delivery"
	incidenciaInfra "github.com/helkore/rutas-backend/modules/incidencia/infrastructure/postgres"

	jornadaApp   "github.com/helkore/rutas-backend/modules/jornada/application"
	jornadaDel   "github.com/helkore/rutas-backend/modules/jornada/delivery"
	jornadaInfra "github.com/helkore/rutas-backend/modules/jornada/infrastructure/postgres"

	rutaApp   "github.com/helkore/rutas-backend/modules/ruta/application"
	rutaDel   "github.com/helkore/rutas-backend/modules/ruta/delivery"
	rutaInfra "github.com/helkore/rutas-backend/modules/ruta/infrastructure/postgres"

	telemetriaApp   "github.com/helkore/rutas-backend/modules/telemetria/application"
	telemetriaDel   "github.com/helkore/rutas-backend/modules/telemetria/delivery"
	telemetriaInfra "github.com/helkore/rutas-backend/modules/telemetria/infrastructure/postgres"
	telemetriaWS    "github.com/helkore/rutas-backend/modules/telemetria/delivery/websocket"

	univApp   "github.com/helkore/rutas-backend/modules/universidad/application"
	univDel   "github.com/helkore/rutas-backend/modules/universidad/delivery"
	univInfra "github.com/helkore/rutas-backend/modules/universidad/infrastructure/postgres"

	usuarioApp   "github.com/helkore/rutas-backend/modules/usuario/application"
	usuarioDel   "github.com/helkore/rutas-backend/modules/usuario/delivery"
	usuarioInfra "github.com/helkore/rutas-backend/modules/usuario/infrastructure/postgres"
)

type Server struct {
	httpSrv *http.Server
}

func New(cfg *config.Config) (*Server, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	log.Println("✓ PostgreSQL conectado")

	jwtSvc := jwt.NewService(cfg.JWTSecret)

	// ── Auth ─────────────────────────────────────────────────────────────────
	uniAdapter     := authInfra.NewUniversidadAdapter(db)
	usuarioAdapter := authInfra.NewUsuarioAdapter(db)
	sesionRepo     := authInfra.NewSesionRepository(db)
	authUC         := authApp.NewUseCase(uniAdapter, usuarioAdapter, sesionRepo, jwtSvc)
	authHandler    := authDel.NewHandler(authUC)

	// ── Universidad ───────────────────────────────────────────────────────────
	univRepo    := univInfra.NewRepository(db)
	univUC      := univApp.NewUseCase(univRepo)
	univHandler := univDel.NewHandler(univUC)

	// ── Usuario ───────────────────────────────────────────────────────────────
	usuarioRepo    := usuarioInfra.NewUsuarioRepository(db)
	estudianteRepo := usuarioInfra.NewEstudianteRepository(db)
	conductorRepo  := usuarioInfra.NewConductorRepository(db)
	usuarioUC      := usuarioApp.NewUseCase(usuarioRepo, estudianteRepo, conductorRepo)
	usuarioHandler := usuarioDel.NewHandler(usuarioUC)

	// ── Ruta ──────────────────────────────────────────────────────────────────
	rutaRepo     := rutaInfra.NewRutaRepository(db)
	paraderoRepo := rutaInfra.NewParaderoRepository(db)
	rutaUC       := rutaApp.NewUseCase(rutaRepo, paraderoRepo)
	rutaHandler  := rutaDel.NewHandler(rutaUC)

	// ── Flota ─────────────────────────────────────────────────────────────────
	unidadRepo   := flotaInfra.NewRepository(db)
	flotaUC      := flotaApp.NewUseCase(unidadRepo)
	flotaHandler := flotaDel.NewHandler(flotaUC)

	// ── Jornada ───────────────────────────────────────────────────────────────
	jornadaRepo    := jornadaInfra.NewRepository(db)
	auditoriaRepo  := jornadaInfra.NewAuditoriaRepository(db)
	jornadaUC      := jornadaApp.NewUseCase(jornadaRepo, auditoriaRepo)
	jornadaHandler := jornadaDel.NewHandler(jornadaUC)

	// ── Telemetria ────────────────────────────────────────────────────────────
	wsHub             := telemetriaWS.NewHub()
	telemetriaRepo    := telemetriaInfra.NewRepository(db)
	telemetriaUC      := telemetriaApp.NewUseCase(telemetriaRepo, wsHub)
	telemetriaHandler := telemetriaDel.NewHandler(telemetriaUC, wsHub)

	// ── ETA ───────────────────────────────────────────────────────────────────
	etaRepo    := etaInfra.NewRepository(db)
	etaUC      := etaApp.NewUseCase(etaRepo)
	etaHandler := etaDel.NewHandler(etaUC)

	// ── Incidencia ────────────────────────────────────────────────────────────
	incidenciaRepo    := incidenciaInfra.NewRepository(db)
	incidenciaUC      := incidenciaApp.NewUseCase(incidenciaRepo)
	incidenciaHandler := incidenciaDel.NewHandler(incidenciaUC)

	// ── Configuracion ─────────────────────────────────────────────────────────
	configRepo    := configInfra.NewRepository(db)
	configUC      := configApp.NewUseCase(configRepo)
	configHandler := configDel.NewHandler(configUC)

	// ── Router ────────────────────────────────────────────────────────────────
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Recovery(), middleware.CORS())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	r.StaticFile("/test", "./test-client.html")

	api := r.Group("/api/v1")

	// Public routes (no auth required)
	authDel.RegisterRoutes(api, api.Group(""), authHandler, jwtSvc)

	// Protected routes (valid JWT required)
	protected := api.Group("")
	protected.Use(middleware.Auth(jwtSvc))

	univDel.RegisterRoutes(protected, univHandler)
	usuarioDel.RegisterRoutes(protected, usuarioHandler)
	rutaDel.RegisterRoutes(protected, rutaHandler)
	flotaDel.RegisterRoutes(protected, flotaHandler)
	jornadaDel.RegisterRoutes(protected, jornadaHandler)
	telemetriaDel.RegisterRoutes(protected, telemetriaHandler)
	etaDel.RegisterRoutes(protected, etaHandler)
	incidenciaDel.RegisterRoutes(protected, incidenciaHandler)
	configDel.RegisterRoutes(protected, configHandler)

	return &Server{
		httpSrv: &http.Server{
			Addr:         ":" + cfg.Port,
			Handler:      r,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
	}, nil
}

func (s *Server) ListenAndServe() error {
	log.Printf("✓ Servidor escuchando en %s", s.httpSrv.Addr)
	return s.httpSrv.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpSrv.Shutdown(ctx)
}
