# Phase 2 — Physical Data Model (PostgreSQL)

**Status:** APPROVED · **Host:** Neon (free) · **Search:** `pg_trgm`
**Reflects:** ADR-0013 (base schema), ADR-0015 (unique key codes), ADR-0017
(`category_id` nullable), ADR-0018 (`search_log` + trending). Integrity marked
*(code)* is enforced in the Go application by design, not by a DB constraint.

> Mirrors the live migrations: `0001_init.sql` (schema), `0002_seed.sql` (real-game
> seed, 249 products), `0003_search_log.sql` (trending). `category` columns are
> ordered `(id, tag, name)`, matching the migration.

## Extension

```sql
CREATE EXTENSION IF NOT EXISTS pg_trgm;    -- fuzzy / trigram search
```

## Schema (DDL)

```sql
CREATE TABLE platform (
  id   smallint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name varchar(128) NOT NULL
);

CREATE TABLE region (
  id   int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  code varchar(64) NOT NULL UNIQUE,
  name varchar(128) NOT NULL
);

CREATE TABLE category (
  id   smallint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  tag  text NOT NULL UNIQUE,          -- genre slug, e.g. 'rpg'
  name text NOT NULL                  -- display name, e.g. 'RPG'
);

CREATE TABLE seller (
  id           int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name         varchar(256) NOT NULL,
  handle       varchar(64)  NOT NULL UNIQUE,
  rating       numeric(2,1) NOT NULL DEFAULT 0,
  rating_count int          NOT NULL DEFAULT 0,
  is_active    boolean      NOT NULL DEFAULT true
);

CREATE TABLE product (
  id          int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  tag         varchar(64)  NOT NULL UNIQUE,
  title       varchar(256) NOT NULL,
  description text         NOT NULL DEFAULT '',
  platform_id smallint     NOT NULL REFERENCES platform(id),
  category_id smallint     REFERENCES category(id),   -- nullable (ADR-0017): gift cards/bundles may have no genre
  attributes  json         NOT NULL DEFAULT '{}',
  created_at  timestamptz  NOT NULL DEFAULT now()
);

CREATE TABLE product_image (
  id         int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  product_id int      NOT NULL REFERENCES product(id) ON DELETE CASCADE,
  url        text     NOT NULL,
  position   smallint NOT NULL DEFAULT 0      -- position 0 = cover image
);

CREATE TABLE listing (
  id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  product_id int           NOT NULL REFERENCES product(id) ON DELETE CASCADE,
  seller_id  int           NOT NULL REFERENCES seller(id),
  region_id  int           NOT NULL REFERENCES region(id),
  price      numeric(12,2) NOT NULL,
  currency   char(3)       NOT NULL DEFAULT 'EUR',
  created_at timestamptz   NOT NULL DEFAULT now()
);

CREATE TABLE activation_key (
  id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  listing_id bigint NOT NULL REFERENCES listing(id) ON DELETE CASCADE,
  code       text   NOT NULL UNIQUE,              -- globally unique key code (ADR-0015)
  status     text   NOT NULL DEFAULT 'available'   -- {'available','sold'} enforced in code
);

CREATE TABLE cart (
  id         int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  token      text        NOT NULL UNIQUE,
  created_at timestamptz NOT NULL DEFAULT now(),
  expires_at timestamptz NOT NULL DEFAULT (now() + interval '30 days')
);

CREATE TABLE cart_item (
  id         int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  cart_id    int           NOT NULL REFERENCES cart(id) ON DELETE CASCADE,
  listing_id bigint        NOT NULL REFERENCES listing(id),
  quantity   int           NOT NULL DEFAULT 1,
  unit_price numeric(12,2) NOT NULL
  -- grouping on (cart_id, listing_id) enforced in code (ADR-0013)
);

-- Trending searches (ADR-0018): one row per search, term stored normalized (lower, trimmed).
CREATE TABLE search_log (
  id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  term        text NOT NULL,
  searched_at timestamptz NOT NULL DEFAULT now()
);
```

## Indexes

```sql
CREATE INDEX idx_product_title_trgm  ON product USING gin (title gin_trgm_ops); -- fuzzy
CREATE INDEX idx_product_platform    ON product(platform_id);
CREATE INDEX idx_product_category    ON product(category_id);
CREATE INDEX idx_listing_product     ON listing(product_id);
CREATE INDEX idx_listing_seller      ON listing(seller_id);
CREATE INDEX idx_listing_region      ON listing(region_id);
CREATE INDEX idx_listing_price       ON listing(price);
CREATE INDEX idx_key_listing_status  ON activation_key(listing_id, status);
CREATE INDEX idx_cartitem_cart       ON cart_item(cart_id);
CREATE INDEX idx_image_product_pos   ON product_image(product_id, position); -- cover/gallery
CREATE INDEX idx_search_log_recent   ON search_log(searched_at);             -- trending window
CREATE INDEX idx_search_log_term     ON search_log(term);
-- (activation_key.code UNIQUE already creates a unique index)
```

## Key queries (feed the API)

```sql
-- Fuzzy search (typo/partial tolerant). :q is the raw term.
SELECT p.*, similarity(p.title, :q) AS score
FROM product p
WHERE p.title % :q OR p.title ILIKE '%' || :q || '%'
ORDER BY score DESC, p.created_at DESC, p.id DESC   -- p.id = stable tiebreak (ADR-0015)
LIMIT :limit OFFSET :offset;
-- tune: SELECT set_limit(0.3);   -- pg_trgm similarity threshold

-- Catalog: lowest price + listings count
SELECT p.*, MIN(l.price) AS lowest_price, COUNT(l.id) AS listings_count
FROM product p JOIN listing l ON l.product_id = p.id
GROUP BY p.id
ORDER BY p.created_at DESC, p.id DESC;   -- stable pagination (ADR-0015)

-- Listing stock
SELECT COUNT(*) FROM activation_key
WHERE listing_id = :listing_id AND status = 'available';

-- Trending searches (ADR-0018): time-decayed score, half-life 7 days.
-- score = Σ 0.5 ^ (age_days / 7)  — a search today weighs 1.0, 7 days ago 0.5, 14 days ago 0.25.
SELECT term,
       SUM(power(0.5, EXTRACT(EPOCH FROM (now() - searched_at)) / (7 * 86400.0))) AS score
FROM search_log
WHERE searched_at > now() - interval '60 days'
GROUP BY term
ORDER BY score DESC
LIMIT :limit;
```

## Integrity enforced in Go code (ADR-0013)

| Rule | Where |
|------|-------|
| Add same listing again → increment quantity (no duplicate line) | Cart module, on `POST /items` |
| Reject `quantity > available keys` → `409 insufficient_stock` | Cart module |
| `activation_key.status` ∈ {available, sold} | Key/stock logic |
| `category.tag` uniqueness | Seed/admin path |

Each rule is covered by unit/integration tests in Phase 5.

## Notes
- All timestamps `timestamptz` (store UTC).
- `cover_image` derived from `product_image` where `position = 0` (ADR-0013).
- MVP seeds all listings in **EUR**, so a cart never mixes currencies.

## Seed data (`0002_seed.sql`, ADR-0017/0018)
- **249 products**: 241 real games + 8 extras (gift cards + bundles).
- Taxonomy: **9 platforms** (Steam, Xbox, PlayStation, Nintendo, GOG, Epic Games,
  Ubisoft Connect, EA App, Battle.net), **5 regions** (GLOBAL, EU, NA, US, UK — ROW removed),
  **16 categories** (15 genres + `giftcard`).
- Cover art: real **Steam CDN** images for games (`library_600x900.jpg` cover,
  `library_hero.jpg` + `capsule_616x353.jpg` gallery, appid in `attributes`);
  placeholder for gift cards/bundles.
- Edge cases baked in for testing: 2 null-category bundles, sold-out products
  (`id % 17 = 0`), one very long title, prices from €0.99 to €199.99.
- `search_log` is pre-seeded with starter terms so the trending dropdown is populated
  before real traffic.
