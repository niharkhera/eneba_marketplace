# Eneba Marketplace — Technical README

A digital game-key marketplace in Eneba's style. Monorepo, split deploy.

<img src="assets/architecture.svg" alt="Architecture" width="100%" />

## Stack

| Layer | Choice | Host (free tier) |
|-------|--------|------------------|
| Frontend | React + TypeScript (Vite), react-router, plain `fetch` | Vercel |
| Backend | Go, REST, modular monolith, raw SQL via `pgx` (no ORM) | Render |
| Database | PostgreSQL + `pg_trgm` (trigram fuzzy search) | Neon |

Principles: DRY · YAGNI · KISS. Thin modules (`handler.go` + `repo.go`), cross-cutting
concerns in `httpx` (recover, request-id, logging, CORS, JSON/error envelope).

## Repository layout

```
backend/                 Go REST API
  cmd/api  cmd/migrate
  internal/ config db httpx router model testutil
            catalog search product cart     # handler.go + repo.go each
  migrations/ 0001_init 0002_seed 0003_search_log
frontend/                React + TS (Vite)
  src/ api  cart  components  pages  theme
docs/                    requirements, architecture, data models, ADRs, UI
ai-log/                  full AI build log (graded deliverable)
```

## Run locally

**Prerequisites:** Go 1.27+, Node 20+, PostgreSQL 15+ (with `pg_trgm`).

```bash
# 1) Database
createdb eneba_dev

# 2) Backend  (http://localhost:8080)
cd backend
export DATABASE_URL="postgres://<user>@localhost:5432/eneba_dev"
go run ./cmd/migrate                      # schema + seed (real games, gift cards)
ALLOWED_ORIGIN="http://localhost:5173" go run ./cmd/api

# 3) Frontend (http://localhost:5173)
cd frontend
cp .env.example .env                       # VITE_API_BASE_URL=http://localhost:8080/api/v1
npm install && npm run dev
```

## Tests

DB-backed Go tests cover the three code-enforced rules (cart grouping, stock limit,
key status) and the fuzzy-search query. They **skip** unless `TEST_DATABASE_URL` is set.

```bash
createdb eneba_test
cd backend
TEST_DATABASE_URL="postgres://<user>@localhost:5432/eneba_test" go test ./...
```

## API (base `/api/v1`)

| Method | Path | Purpose |
|--------|------|---------|
| GET | `/health` | liveness |
| GET | `/products` | catalog: filters (platform, category, region, price), sort, pagination |
| GET | `/filters` | available filter values + price range |
| GET | `/search?q=` | typo/partial-tolerant search (`pg_trgm`) + suggestion |
| GET | `/search/trending` | popular terms, time-decayed (half-life 7 days) |
| GET | `/products/{productTag}` | product detail (images, attributes) |
| GET | `/products/{productTag}/listings` | seller offers |
| POST | `/carts` | create cart (optional first item) → `{cartId, token}` |
| GET | `/carts/{cartId}` | read cart (`X-Cart-Token`) |
| POST | `/carts/{cartId}/items` | add item |
| PATCH | `/carts/{cartId}/items/{cartItemId}` | change quantity |
| DELETE | `/carts/{cartId}/items/{cartItemId}` | remove item |

Money is a **decimal string + currency** (EUR). Errors: `{ "error": { "code", "message" } }`
with codes `validation_error` (400), `invalid_cart_token` (401), `product_not_found` /
`listing_not_found` / `cart_not_found` (404), `insufficient_stock` (409), `internal` (500).

## Key design decisions

- **Integrity in code, not constraints** (ADR-0013): cart-line grouping, stock limits and
  `activation_key.status` are enforced in Go and covered by tests.
- **Category is nullable** (ADR-0017): gift cards / bundles can have no genre.
- **Trending = time-decayed searches** (ADR-0018): `score = Σ 0.5^(age_days / 7)`.
- Full log: [`docs/decisions/DECISIONS.md`](docs/decisions/DECISIONS.md).

## Deploy (free tier)

1. **Neon** — create DB, run `cmd/migrate` against its `DATABASE_URL`.
2. **Render** — Go web service; set `DATABASE_URL`, `ALLOWED_ORIGIN` (the Vercel URL), `PORT`.
3. **Vercel** — import `frontend/`; set `VITE_API_BASE_URL` (the Render URL + `/api/v1`); SPA rewrite to `index.html`.
