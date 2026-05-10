// Rutas Backend API — entrada principal del servidor.
//
//	@title			Rutas Backend API
//	@version		1.0
//	@description	API REST y WebSocket para sistema de transporte universitario en bus.\n\n**Autenticación**: incluye el JWT en el header `Authorization: Bearer <token>`.
//	@contact.name	Helkore Support
//	@contact.email	pepo.kadin@gmail.com
//	@host			localhost:8080
//	@BasePath		/api/v1
//
//	@securityDefinitions.apikey	BearerAuth
//	@in							header
//	@name						Authorization
//	@description				JWT obtenido en POST /auth/login. Formato: Bearer <token>
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/helkore/rutas-backend/docs"

	"github.com/helkore/rutas-backend/core/config"
	"github.com/helkore/rutas-backend/server"
)

func main() {
	cfg := config.Load()

	srv, err := server.New(cfg)
	if err != nil {
		log.Fatalf("error inicializando servidor: %v", err)
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("error servidor: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Apagando servidor...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("error al apagar: %v", err)
	}
	log.Println("Servidor detenido")
}
