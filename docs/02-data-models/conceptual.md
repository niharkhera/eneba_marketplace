# Phase 2 — Conceptual Data Model

**Status:** APPROVED · **Reflects:** ADR-0013, ADR-0017 (nullable category), ADR-0018 (search_log)

Business entities and how they relate — no types/keys (see [logical.md](logical.md) /
[physical.md](physical.md)). Entity names match the backend tables.

## Entities (business meaning)

| Entity | Meaning |
|--------|---------|
| Platform | Where a game runs / where the key redeems (Steam, Xbox, PSN …) |
| Region | Where a key is valid (EU, US, Global …) |
| Category | Genre grouping for browsing/filtering (RPG, Shooter …); optional — gift cards/bundles have none |
| Seller | A merchant publishing listings on the marketplace |
| Product | A game / gift card title shown in the catalog |
| Product image | One picture in a product's gallery (`position 0` = cover) |
| Listing | A seller's offer of a product, for a price, in a region |
| Activation key | One redeemable code belonging to a listing (its stock) |
| Cart | An anonymous shopping cart (identified by a token) |
| Cart item | A line in a cart: a listing + quantity |
| Search log | A record of one search term + when; feeds the "trending searches" list |

## Relationships

| Relationship | Cardinality | Reading |
|--------------|-------------|---------|
| Platform → Product | 1 : many | a product runs on one platform |
| Category → Product | 1 : many (optional) | a product belongs to at most one category |
| Product → Product image | 1 : many | a product has many gallery images |
| Product → Listing | 1 : many | a product is sold via many seller listings |
| Seller → Listing | 1 : many | a seller publishes many listings |
| Region → Listing | 1 : many | a listing is valid in one region |
| Listing → Activation key | 1 : many | a listing holds a pool of keys (its stock) |
| Cart → Cart item | 1 : many | a cart holds many lines |
| Listing → Cart item | 1 : many | a listing can appear in many carts |

## How the model serves each page

| Page | Uses |
|------|------|
| Catalog / Search | Product (fuzzy match on title) → lowest Listing price, filters (platform, region, category, price) |
| Product | Product + Product images + its Listings (with Seller, Region, key stock) |
| Cart | Cart + Cart items → their Listings (price, seller) |

See the ERD in [logical.md](logical.md) for attributes and keys.
