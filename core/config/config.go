package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	JWTSecret   string
	Port        string
	Env         string
}

func Load() *Config {
	_ = godotenv.Load()
	return &Config{
		DatabaseURL: env("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/rutas_db?sslmode=disable"),
		JWTSecret:   env("JWT_SECRET", "secret-change-in-production-min-32-chars"),
		Port:        env("PORT", "8080"),
		Env:         env("ENV", "development"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
