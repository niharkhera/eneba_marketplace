-- 0001_init: schema for the Eneba marketplace MVP (physical model, ADR-0013/0015).
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE IF NOT EXISTS platform (
    id   smallint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL
);

CREATE TABLE IF NOT EXISTS region (
    id   int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code text NOT NULL UNIQUE,
    name text NOT NULL
);

CREATE TABLE IF NOT EXISTS category (
    id   smallint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tag  text NOT NULL UNIQUE,
    name text NOT NULL
);

CREATE TABLE IF NOT EXISTS seller (
    id           int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name         text NOT NULL,
    handle       text NOT NULL UNIQUE,
    rating       numeric(2,1) NOT NULL DEFAULT 0,
    rating_count int NOT NULL DEFAULT 0,
    is_active    boolean NOT NULL DEFAULT true
);

CREATE TABLE IF NOT EXISTS product (
    id          int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tag         text NOT NULL UNIQUE,
    title       text NOT NULL,
    description text NOT NULL DEFAULT '',
    platform_id smallint NOT NULL REFERENCES platform(id),
    category_id smallint REFERENCES category(id), -- nullable: some items (e.g. gift cards) have no category
    attributes  json NOT NULL DEFAULT '{}',
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS product_image (
    id         int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    product_id int NOT NULL REFERENCES product(id),
    url        text NOT NULL,
    position   smallint NOT NULL DEFAULT 0 -- position 0 = cover
);

CREATE TABLE IF NOT EXISTS listing (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    product_id int NOT NULL REFERENCES product(id),
    seller_id  int NOT NULL REFERENCES seller(id),
    region_id  int NOT NULL REFERENCES region(id),
    price      numeric(12,2) NOT NULL,
    currency   char(3) NOT NULL DEFAULT 'EUR'
);

CREATE TABLE IF NOT EXISTS activation_key (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    listing_id bigint NOT NULL REFERENCES listing(id),
    code       text NOT NULL UNIQUE, -- ADR-0015: codes are globally unique
    status     text NOT NULL DEFAULT 'available'
);

CREATE TABLE IF NOT EXISTS cart (
    id         int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    token      text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS cart_item (
    id         int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    cart_id    int NOT NULL REFERENCES cart(id),
    listing_id bigint NOT NULL REFERENCES listing(id),
    quantity   int NOT NULL DEFAULT 1,
    unit_price numeric(12,2) NOT NULL
);

-- Fuzzy search on product titles (pg_trgm).
CREATE INDEX IF NOT EXISTS idx_product_title_trgm ON product USING gin (title gin_trgm_ops);
-- Common lookups.
CREATE INDEX IF NOT EXISTS idx_listing_product ON listing (product_id);
CREATE INDEX IF NOT EXISTS idx_key_listing_status ON activation_key (listing_id, status);
CREATE INDEX IF NOT EXISTS idx_image_product_pos ON product_image (product_id, position);
CREATE INDEX IF NOT EXISTS idx_cart_item_cart ON cart_item (cart_id);
