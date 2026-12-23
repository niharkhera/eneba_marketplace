# Phase 1/2 — REST API Contract (v2, final schema)

**Status:** DRAFT — awaiting approval (Gate 2) · **Scope:** Catalog · Search · Product · Cart
**Base URL:** `/api/v1` · **Format:** JSON · **Reflects:** ADR-0013 + journey error codes

> Naming matches the data model. The entity is **`listing`** (a seller's offer); the API
> resource is `listings` and the UI labels them "offers / sellers". Products are addressed
> in paths by their **`tag`** (the unique human id); path params are named after the model
> (`productTag`, `cartId`, `cartItemId`, `listingId`).

## Conventions

| Topic | Rule |
|-------|------|
| Versioning | path prefix `/api/v1` |
| Pagination | `page` (default 1), `pageSize` (default 24, max 60); response has `page`, `pageSize`, `total` |
| Sorting | `sort` ∈ `price_asc`, `price_desc`, `name`, `newest` (default `newest`; no popularity — ADR-0013) |
| Money | `numeric(12,2)` sent as a **decimal string** + `currency` (e.g. `"price":"19.99","currency":"EUR"`). MVP is EUR-only |
| Addressing | products by `tag` in paths; internal ids are integers (`product.id` int, `listing.id` bigint) |
| Cart auth | opaque token in header `X-Cart-Token` (no user auth in MVP) |
| Health | `GET /health` → `{ "status": "ok" }` |

## Error envelope & codes

```json
{ "error": { "code": "snake_case", "message": "human readable" } }
```

| HTTP | code | When |
|------|------|------|
| 400 | `validation_error` | missing/invalid query or body (e.g. empty `q`, bad filter) |
| 401 | `invalid_cart_token` | cart token missing / wrong / expired |
| 404 | `product_not_found` | unknown product `tag` |
| 404 | `listing_not_found` | adding/referencing an unknown `listingId` |
| 404 | `cart_not_found` | unknown cart id |
| 409 | `insufficient_stock` | requested qty > available keys (body includes `available`) |
| 500 | `internal` | unexpected server/DB error |

## 1. Catalog

### `GET /products`
| Query | Notes |
|-------|-------|
| `platform` | repeatable |
| `region` | repeatable (products having a listing in that region) |
| `category` | repeatable (by category `tag`) |
| `priceMin` / `priceMax` | decimal |
| `sort` | see enum |
| `q` | optional exact-ish name filter |
| `page` / `pageSize` | pagination |

```json
{
  "items": [
    { "id": 123, "tag": "cyber-quest", "title": "Cyber Quest",
      "cover": "https://.../cq.jpg", "platform": "steam", "category": "rpg",
      "lowestPrice": "19.99", "currency": "EUR", "listingsCount": 7 }
  ],
  "page": 1, "pageSize": 24, "total": 142
}
```
`cover` = image at `position=0`.

### `GET /filters`
Filter options for the Catalog/Search filter rail.
```json
{ "platforms": ["steam","xbox","psn"], "regions": ["EU","US","GLOBAL"],
  "categories": [{"tag":"rpg","name":"RPG"}],
  "priceRange": { "min": "0.99", "max": "99.99", "currency": "EUR" } }
```

## 2. Search  *(standout)*

### `GET /search?q=...&page=&pageSize=`
Typo/partial tolerant (`pg_trgm` similarity + `ILIKE`). `q` required (else `400 validation_error`).
Also accepts the **same optional filters/sort as `/products`** (`platform`, `region`, `category`,
`priceMin`, `priceMax`, `sort`), so Catalog and Search share one grid+filter UI (ADR-0014).
```json
{
  "query": "cybr qwest",
  "suggestion": "cyber quest",
  "items": [
    { "id": 123, "tag": "cyber-quest", "title": "Cyber Quest",
      "cover": "https://.../cq.jpg", "lowestPrice": "19.99", "currency": "EUR",
      "matchScore": 0.52 }
  ],
  "page": 1, "pageSize": 24, "total": 3
}
```

## 3. Product + Listings  *(standout)*

### `GET /products/{productTag}`
```json
{
  "id": 123, "tag": "cyber-quest", "title": "Cyber Quest", "description": "…",
  "platform": "steam", "category": "rpg",
  "images": ["https://.../1.jpg","https://.../2.jpg"],
  "attributes": { "genre": "RPG", "releaseYear": 2026 },
  "lowestPrice": "19.99", "currency": "EUR", "listingsCount": 7
}
```
`404 product_not_found` if missing.

### `GET /products/{productTag}/listings?sort=price_asc`
Seller offers to compare.
```json
{
  "items": [
    { "listingId": 90017, "seller": { "id": 2, "handle": "keyvault", "name": "KeyVault",
      "rating": "4.8", "ratingCount": 1203 },
      "region": "EU", "price": "19.99", "currency": "EUR", "stock": 34 }
  ],
  "total": 7
}
```
`stock` = count of `activation_key` with `status='available'`.

## 4. Cart

**Cart lifecycle (gap #1):** the client holds a cart `token`. With no token, the first add
calls `POST /carts` (optionally including a first item in the body), which **creates the
cart** and returns `cartId` + `token`; later adds use `POST /carts/{cartId}/items` with the
`X-Cart-Token` header. An unknown/expired token → `401 invalid_cart_token`, after which the
client starts a fresh cart.

### `POST /carts` → `201`
Optional body to create **and** add in one call: `{ "listingId": 90017, "quantity": 1 }`.
```json
{ "cartId": 55, "token": "a1b2c3…" }
```

### `GET /carts/{cartId}` · header `X-Cart-Token`
```json
{
  "cartId": 55,
  "items": [
    { "cartItemId": 7, "listingId": 90017, "productTitle": "Cyber Quest",
      "seller": "KeyVault", "unitPrice": "19.99", "quantity": 2,
      "lineTotal": "39.98", "currency": "EUR" }
  ],
  "subtotal": "39.98", "currency": "EUR", "itemCount": 2
}
```
Errors: `401 invalid_cart_token`, `404 cart_not_found`.

### `POST /carts/{cartId}/items` · header `X-Cart-Token`
Body `{ "listingId": 90017, "quantity": 1 }`.
Adds, or **increments** if that listing is already in the cart (grouping in code, ADR-0013).
Validates stock → `409 insufficient_stock` (`{ "error": {...}, "available": 0 }`).
Unknown listing → `404 listing_not_found`. Returns the updated cart.

### `PATCH /carts/{cartId}/items/{cartItemId}` · header `X-Cart-Token`
Body `{ "quantity": 3 }` (0 removes). Stock-checked. Returns updated cart.

### `DELETE /carts/{cartId}/items/{cartItemId}` · header `X-Cart-Token`
Removes the line. Returns updated cart.

## 5. Endpoint summary

| Method | Path | Page |
|--------|------|------|
| GET | `/health` | infra |
| GET | `/products` | Catalog |
| GET | `/filters` | Catalog |
| GET | `/search` | Search |
| GET | `/products/{productTag}` | Product |
| GET | `/products/{productTag}/listings` | Product |
| POST | `/carts` | Cart |
| GET | `/carts/{cartId}` | Cart |
| POST | `/carts/{cartId}/items` | Cart |
| PATCH | `/carts/{cartId}/items/{cartItemId}` | Cart |
| DELETE | `/carts/{cartId}/items/{cartItemId}` | Cart |
