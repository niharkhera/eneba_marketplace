// Command migrate applies SQL files in ./migrations once each (tracked in schema_migrations).
// Usage: DATABASE_URL=... go run ./cmd/migrate [migrationsDir]
package main

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"eneba/backend/internal/config"

	"github.com/jackc/pgx/v5"
)

func main() {
	cfg := config.Load()
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	dir := "migrations"
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer conn.Close(ctx)

	if _, err := conn.Exec(ctx,
		`CREATE TABLE IF NOT EXISTS schema_migrations (
			version text PRIMARY KEY,
			applied_at timestamptz NOT NULL DEFAULT now()
		)`); err != nil {
		log.Fatalf("ensure schema_migrations: %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		log.Fatalf("read dir %q: %v", dir, err)
	}
	var files []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)

	for _, f := range files {
		version := strings.TrimSuffix(f, ".sql")
		var applied bool
		if err := conn.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)`, version).Scan(&applied); err != nil {
			log.Fatalf("check %s: %v", version, err)
		}
		if applied {
			log.Printf("skip  %s (already applied)", version)
			continue
		}
		body, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil {
			log.Fatalf("read %s: %v", f, err)
		}
		// Simple-protocol Exec runs a whole multi-statement file in one call.
		if _, err := conn.PgConn().Exec(ctx, string(body)).ReadAll(); err != nil {
			log.Fatalf("apply %s: %v", f, err)
		}
		if _, err := conn.Exec(ctx, `INSERT INTO schema_migrations(version) VALUES($1)`, version); err != nil {
			log.Fatalf("record %s: %v", version, err)
		}
		log.Printf("applied %s", version)
	}
	log.Println("migrations done")
}
