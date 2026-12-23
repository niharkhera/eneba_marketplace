// Command api starts the Eneba marketplace REST API.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"eneba/backend/internal/config"
	"eneba/backend/internal/db"
	"eneba/backend/internal/httpx"
	"eneba/backend/internal/router"
)

func main() {
	cfg := config.Load()
	if cfg.DatabaseURL == "" {
		slog.Error("DATABASE_URL is required")
		os.Exit(1)
	}

	ctx := context.Background()
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("db connect failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	handler := httpx.Chain(router.New(pool),
		httpx.Recover, httpx.RequestID, httpx.Logger, httpx.CORS(cfg.AllowedOrigin))

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
	}
	slog.Info("listening", "port", cfg.Port)
	if err := srv.ListenAndServe(); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
