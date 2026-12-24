# Backend — Eneba marketplace API (Go)

Modular monolith, REST, raw SQL via `pgx` (no ORM). Each module is `handler.go` + `repo.go`;
cross-cutting concerns live in `httpx` (recover, request-id, logging, CORS, JSON/error envelope).

## Layout

```
cmd/api        entrypoint (config → db → router → serve)
cmd/migrate    applies migrations/*.sql once each (tracked in schema_migrations)
internal/
  config db httpx router model testutil
  catalog search product cart   # each: handler.go + repo.go
migrations/    0001_init.sql (schema + pg_trgm) · 0002_seed.sql (EUR seed)
```

## Run locally

Needs PostgreSQL with the `pg_trgm` extension available.

```bash
cp .env.example .env            # set DATABASE_URL, PORT, ALLOWED_ORIGIN
export DATABASE_URL="postgres://user@localhost:5432/eneba_dev"
go run ./cmd/migrate            # create schema + seed
ALLOWED_ORIGIN="http://localhost:5173" go run ./cmd/api
curl localhost:8080/api/v1/health
```

## Tests

DB-backed tests cover the three code-enforced rules (cart grouping, stock limit, key
status) and the fuzzy-search query. They **skip** unless `TEST_DATABASE_URL` is set, and
they wipe that database on each run — point it at a throwaway DB only.

```bash
createdb eneba_test
TEST_DATABASE_URL="postgres://user@localhost:5432/eneba_test" go test ./...
```

## Endpoints (base `/api/v1`)

| Method | Path | Purpose |
|--------|------|---------|
| GET | `/health` | liveness |
| GET | `/products` | catalog: filters, sort, pagination |
| GET | `/filters` | available platforms/regions/categories/price range |
| GET | `/search?q=` | typo/partial-tolerant search (pg_trgm) + suggestion |
| GET | `/products/{productTag}` | product detail (images, attributes) |
| GET | `/products/{productTag}/listings` | seller offers |
| POST | `/carts` | create cart (optional first item) → `{cartId, token}` |
| GET | `/carts/{cartId}` | read cart (needs `X-Cart-Token`) |
| POST | `/carts/{cartId}/items` | add item |
| PATCH | `/carts/{cartId}/items/{cartItemId}` | change quantity |
| DELETE | `/carts/{cartId}/items/{cartItemId}` | remove item |

Money is a decimal string + currency (EUR). Errors use `{ "error": { "code", "message" } }`.
