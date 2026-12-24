# Phase 2 — Logical Data Model

**Status:** APPROVED · **Reflects:** ADR-0013, ADR-0017 (nullable category), ADR-0018 (search_log)

Attributes, keys, normalization. Concrete Postgres types in [physical.md](physical.md).

## ERD

![ERD](diagrams/erd.png)
Source: [`diagrams/erd.puml`](diagrams/erd.puml)

## Entities & attributes

| Entity | PK (type) | Attributes | Notes |
|--------|-----------|------------|-------|
| platform | id (smallint) | name | lookup |
| region | id (int) | code (UK), name | lookup; referenced by `listing` |
| category | id (smallint) | tag (UK), name | lookup (genre); `tag` UNIQUE in DB |
| seller | id (int) | name, handle (UK), rating, rating_count, is_active | — |
| product | id (int) | tag (UK), title, description, platform_id (FK), category_id (FK, **nullable**), attributes (json), created_at | `category_id` nullable (ADR-0017): gift cards/bundles have no genre |
| product_image | id (int) | product_id (FK), url, position | `position=0` = cover |
| listing | id (bigint) | product_id (FK), seller_id (FK), region_id (FK), price numeric(12,2), currency, created_at | a seller's offer of a product in a region |
| activation_key | id (bigint) | listing_id (FK), code (UK), status | rows = stock; `code` UNIQUE in DB; status in {available,sold} (code) |
| cart | id (int) | token (UK), created_at, expires_at | anonymous identity |
| cart_item | id (int) | cart_id (FK), listing_id (FK), quantity, unit_price numeric(12,2) | grouping by (cart_id,listing_id) in code |
| search_log | id (bigint) | term, searched_at | one row per search; feeds trending (ADR-0018); no FK |

**FK types match their referenced PK:** `platform_id`/`category_id` smallint, `region_id`/`seller_id`/`product_id`(in listing) int, `listing_id` bigint, `cart_id` int.

## Enumerations (validated in code, not DB)

| Field | Values |
|-------|--------|
| activation_key.status | `available`, `sold` |

## Derived values (computed, not stored)

| Value | Computation |
|-------|-------------|
| Product cover image | `product_image` where `position = 0` |
| Product lowest price | `MIN(listing.price)` per product |
| Product listings count | `COUNT(listing)` per product |
| Listing stock | `COUNT(activation_key WHERE status='available')` |
| Cart subtotal | `SUM(cart_item.quantity × unit_price)` |

## Normalization
- **1NF:** gallery images are separate rows (`product_image`).
- **2NF/3NF:** surrogate single-column PKs; platform/region/category/seller extracted
  to lookup tables (no transitive dependencies).
- **Intentional denormalization:** `cart_item.unit_price` snapshots the price at add
  time, so a later `listing.price` change doesn't rewrite an existing cart line.

## Scope assumptions (ADR-0013)
- Integrity for cart grouping, stock limits, and key status is enforced in Go code.
- `popularity` omitted → catalog default sort is **newest** (`created_at`), not popularity.
- All listings seeded in **EUR** → cart never mixes currencies.
