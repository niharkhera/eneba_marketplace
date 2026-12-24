# Phase 1 — High-Level Design (HLD)

**Status:** APPROVED (live) · **Scope:** Catalog · Search (+ trending) · Product page · Cart (ADR-0007)

## 1. Architecture style

A **modular monolith**: one React SPA (frontend) and one Go REST service (backend)
whose internal packages (Catalog, Search, Product/Listings, Cart) have clean
boundaries, backed by one PostgreSQL database. Chosen for free-tier fit, simplicity,
and explainability (ADR-0001, 0002, 0006). The module seams mean a block or feature
*could* be split into its own service later without rewrites.

## 2. Use cases

![Use cases](diagrams/use-case.png)

Source: [`diagrams/use-case.puml`](diagrams/use-case.puml)

## 3. Customer journey

![Customer journey](diagrams/customer-journey.png)

Source: [`diagrams/customer-journey.puml`](diagrams/customer-journey.puml)

## 4. Container / component view

![HLD container view](diagrams/hld-container.png)

Source: [`diagrams/hld-container.puml`](diagrams/hld-container.puml)

## 5. Containers & responsibilities

| Container | Tech | Host | Responsibility |
|-----------|------|------|----------------|
| Frontend SPA | React + TypeScript (Vite) | Vercel | Render Catalog/Search/Product/Cart views; call REST API; hold anonymous cart token |
| Backend API | Go, REST, modular monolith | Render | Serve catalog, fuzzy search, product+listings, cart; validation; business rules |
| Database | PostgreSQL + `pg_trgm` | Neon | Persist products, sellers, listings, activation_keys, carts, cart_items, search_log; trigram search index |

## 6. Backend modules

| Module | Owns | Key endpoints |
|--------|------|---------------|
| HTTP/router + middleware | CORS, request logging, error envelope, JSON | — |
| Catalog | Product listing, filters, sorting | `GET /products`, `GET /filters` |
| Search | Typo-tolerant/partial name search (`pg_trgm` similarity + `ILIKE`); logs each query and ranks trending terms by a time-decayed score (ADR-0018) | `GET /search`, `GET /search/trending` |
| Product + Listings | Product detail, multi-seller listings | `GET /products/{productTag}`, `GET /products/{productTag}/listings` |
| Cart | Anonymous cart (token), items, totals, stock checks | `POST /carts`, `GET/POST/PATCH/DELETE /carts/...` |

## 7. Data flow (per MVP page)

| Page | Flow |
|------|------|
| **Search** | SPA → `GET /search?q=` → Search module runs trigram similarity + partial match, ranks → paginated product summaries → results grid |
| **Product** | SPA → `GET /products/{productTag}` (detail) + `GET /products/{productTag}/listings?sort=price_asc` → compare listings → choose one |
| **Cart** | SPA (with cart token) → `POST /carts/{cartId}/items {listingId, qty}` → Cart module validates stock → returns cart with line items + total |

## 8. Cross-cutting concerns

| Concern | Approach |
|---------|----------|
| Config / secrets | Environment variables only (DB URL, allowed origins); nothing in repo (ADR-0006, NFR-3) |
| CORS | Allow the Vercel frontend origin |
| Errors | Uniform JSON envelope `{ "error": { "code", "message" } }` + proper HTTP status |
| Pagination | `page` + `pageSize` query params; response carries `total` |
| Logging | Structured request logging (method, path, status, latency) |
| Validation | Validate query/body at the handler edge; reject with 400 + error code |
| Cart identity | Anonymous `cartId` + opaque `token` (sent as `X-Cart-Token`); no auth in MVP |

### 8.1 Why a router + middleware (rationale & impact)

Request path: `browser → [middleware chain] → router → handler → DB`.

| Component | Why | Impact if removed |
|-----------|-----|-------------------|
| HTTP router | Maps `method + path` to a handler; extracts path params (`/products/{productTag}`); groups `/api/v1` | Hand-written URL `if/else`; no clean param extraction |
| Middleware | Runs cross-cutting work once for all routes | Logging/CORS/recovery copy-pasted into every handler |
| **CORS** | Frontend (Vercel) and backend (Render) are **different origins**; browsers block cross-origin `fetch` unless the server returns `Access-Control-Allow-Origin` | **Whole app breaks in the browser** (every API call fails) |
| Recover | Converts a panic into a 500 instead of crashing the process | One bad request kills the free-tier server |

Middleware chain order: `Recover → RequestID → Logger → CORS → Router → Handler`.
Handlers stay trivial (read input → query → return JSON); the chain owns the rest.

### 8.2 Logging format

Structured JSON, one line per request (readable in Render's log viewer):
```json
{"ts":"2026-12-22T17:03:01Z","level":"info","msg":"http_request","method":"GET",
 "path":"/api/v1/search","status":200,"latency_ms":12,"request_id":"req_a1b2","ip":"203.0.113.4"}
```

| Field | Meaning |
|-------|---------|
| `ts` | ISO-8601 UTC timestamp |
| `level` | `info` / `warn` / `error` |
| `msg` | event type (`http_request`) |
| `method` / `path` / `status` | request line + response status |
| `latency_ms` | handler duration |
| `request_id` | correlation id (from RequestID middleware; also returned as `X-Request-Id`) |
| `ip` | client IP |

## 9. Deployment topology

| Piece | Service | Free-tier notes |
|-------|---------|-----------------|
| Frontend | Vercel | Static SPA build; env `VITE_API_BASE_URL` → Render URL |
| Backend | Render Web Service | Single Go binary; tolerate cold starts; `/health` for probes |
| Database | Neon Postgres | `pg_trgm` enabled via migration; connection string in env |

## 10. Resolved in Phase 2
- Entities & relationships finalized (product ↔ listing ↔ seller ↔ activation_key; cart ↔ cart_item) — see `../02-data-models/`.
- Product URLs use `tag` (ADR-0013).
- Indexes: GIN trigram on `product.title`; btree on filter/FK columns — see `physical.md`.
