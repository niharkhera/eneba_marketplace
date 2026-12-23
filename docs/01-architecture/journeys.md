# Customer Journeys — Happy & Alternate Paths (post-UI)

**Status:** DRAFT · **Scope:** Catalog · Search · Product · Cart · **Layouts:** ADR-0010

Detailed flows for the selected layouts, each showing the **happy path** and the
**alternate paths** (non-happy branches). These drive the API error codes (§5).

**Frontend reuse:** Catalog and Search render via the **same shared grid + filter view**
(the `search.html` layout) — they differ only by data source (all products vs. search
results) and Search's "did you mean" banner (ADR-0014).

## 1. Catalog (browse)

![Catalog journey](diagrams/journey-catalog.png)
Source: [`diagrams/journey-catalog.puml`](diagrams/journey-catalog.puml)

| Path | Outcome |
|------|---------|
| Happy | Products load + filter rail → apply platform/region/category/price, sort, paginate |
| Alternate — filter combo empty | `200` with `items:[]` → "no products match" + clear-filters |
| Alternate — invalid filter value | `400 validation_error` → ignore bad filter / hint |
| Alternate — server error | `500 internal` → retry toast |

## 2. Search

![Search journey](diagrams/journey-search.png)
Source: [`diagrams/journey-search.puml`](diagrams/journey-search.puml)

| Path | Outcome |
|------|---------|
| Happy | Matches found → grid + "did you mean" suggestion |
| Alternate — fuzzy miss | No strong match → empty state + closest suggestion |
| Alternate — empty query | `400 validation_error` → inline hint |
| Alternate — server error | `500 internal` → retry toast |

## 3. Product → Add to cart

![Product/cart journey](diagrams/journey-product-cart.png)
Source: [`diagrams/journey-product-cart.puml`](diagrams/journey-product-cart.puml)

| Path | Outcome |
|------|---------|
| Happy | Product + listings load → add listing → cart badge +1 |
| Alternate — out of stock | `409 insufficient_stock` → "choose another seller" |
| Alternate — product missing | `404 product_not_found` → empty state |
| Alternate — listing missing | `404 listing_not_found` → refresh the listings table |

## 4. View / update cart

![Cart journey](diagrams/journey-cart.png)
Source: [`diagrams/journey-cart.puml`](diagrams/journey-cart.puml)

| Path | Outcome |
|------|---------|
| Happy | Valid token → items + sticky summary; qty update recomputes total |
| Alternate — exceeds stock | `409 insufficient_stock` (with `available`) → quantity capped |
| Alternate — invalid/expired token | `401 invalid_cart_token` → start fresh cart |
| Alternate — cart not found | `404 cart_not_found` → empty cart state |

## 5. Error codes (align with api-contracts.md)

| HTTP | `error.code` | When |
|------|--------------|------|
| 400 | `validation_error` | missing/invalid query or body (empty `q`, bad filter) |
| 401 | `invalid_cart_token` | cart token missing/wrong/expired |
| 404 | `product_not_found` | unknown product `tag` |
| 404 | `listing_not_found` | unknown `listingId` |
| 404 | `cart_not_found` | unknown cart id |
| 409 | `insufficient_stock` | requested qty > available keys (returns `available`) |
| 500 | `internal` | unexpected server/DB error |
