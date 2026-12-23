// Package config loads settings from environment variables (ADR-0006: no secrets in code).
package config

import "os"

type Config struct {
	DatabaseURL   string
	Port          string
	AllowedOrigin string
}

func Load() Config {
	return Config{
		DatabaseURL:   env("DATABASE_URL", ""),
		Port:          env("PORT", "8080"),
		AllowedOrigin: env("ALLOWED_ORIGIN", "*"),
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
