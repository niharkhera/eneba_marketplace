// Package testutil provides a reset Postgres pool and tiny seed helpers for tests.
// Tests skip themselves when TEST_DATABASE_URL is not set, so a DB-less CI stays green.
package testutil

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NewTestPool connects to TEST_DATABASE_URL, wipes the schema, and reapplies 0001_init.
// WARNING: it drops everything in that database, so point it at a throwaway test DB only.
func NewTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping DB-backed test")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	if _, err := pool.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		pool.Close()
		t.Fatalf("reset schema: %v", err)
	}
	schema, err := os.ReadFile(schemaPath())
	if err != nil {
		pool.Close()
		t.Fatalf("read schema: %v", err)
	}
	conn, err := pool.Acquire(ctx)
	if err != nil {
		pool.Close()
		t.Fatalf("acquire: %v", err)
	}
	_, err = conn.Conn().PgConn().Exec(ctx, string(schema)).ReadAll() // multi-statement file
	conn.Release()
	if err != nil {
		pool.Close()
		t.Fatalf("apply schema: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func schemaPath() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "migrations", "0001_init.sql")
}

func mustExec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("exec failed: %v\nSQL: %s", err, sql)
	}
}

// SeedBasics inserts one platform, region, category and seller (all id = 1).
func SeedBasics(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	mustExec(t, pool, `INSERT INTO platform (id,name) OVERRIDING SYSTEM VALUE VALUES (1,'Steam')`)
	mustExec(t, pool, `INSERT INTO region (id,code,name) OVERRIDING SYSTEM VALUE VALUES (1,'EU','Europe')`)
	mustExec(t, pool, `INSERT INTO category (id,tag,name) OVERRIDING SYSTEM VALUE VALUES (1,'rpg','RPG')`)
	mustExec(t, pool, `INSERT INTO seller (id,name,handle,rating,rating_count) OVERRIDING SYSTEM VALUE VALUES (1,'KeyVault','keyvault',4.8,100)`)
}

// AddProduct inserts a product tied to platform/category 1.
func AddProduct(t *testing.T, pool *pgxpool.Pool, id int, tag, title string) {
	t.Helper()
	mustExec(t, pool,
		`INSERT INTO product (id,tag,title,description,platform_id,category_id) OVERRIDING SYSTEM VALUE VALUES ($1,$2,$3,'',1,1)`,
		id, tag, title)
}

// AddListing inserts a listing for a product with `available` + `sold` activation keys,
// and returns the new listing id.
func AddListing(t *testing.T, pool *pgxpool.Pool, productID int, price string, available, sold int) int64 {
	t.Helper()
	ctx := context.Background()
	var id int64
	if err := pool.QueryRow(ctx,
		`INSERT INTO listing (product_id,seller_id,region_id,price) VALUES ($1,1,1,$2::numeric) RETURNING id`,
		productID, price).Scan(&id); err != nil {
		t.Fatalf("insert listing: %v", err)
	}
	mustExec(t, pool,
		`INSERT INTO activation_key (listing_id,code,status) SELECT $1::bigint,'A-'||$1::bigint||'-'||g,'available' FROM generate_series(1,$2::int) g`,
		id, available)
	mustExec(t, pool,
		`INSERT INTO activation_key (listing_id,code,status) SELECT $1::bigint,'S-'||$1::bigint||'-'||g,'sold' FROM generate_series(1,$2::int) g`,
		id, sold)
	return id
}
