# Design Recheck — Gaps & Open Points

**Status:** DRAFT · Recheck of journeys + API contract + data model before coding.
Severity: 🔴 fix before/while coding · 🟡 decide during Phase 5 · ⚪ deferred by scope.

| # | Gap | Severity | Recommendation |
|---|-----|----------|----------------|
| 1 | **Cart creation lifecycle undefined** — when does a cart first exist? | 🔴 | Auto-create a cart on the first `POST /carts/{…}/items` when no valid `X-Cart-Token` is sent (return new `cartId`+`token`); frontend stores it. Document this in the contract. |
| 2 | **Search/catalog pagination not deterministic** — `ORDER BY score, created_at` can tie | 🔴 | Add a final tiebreak `, product.id` so pages don't repeat/skip rows |
| 3 | **Cover image relies on `product_image.position = 0`** | 🟡 | Guarantee every seeded product has a `position 0` image; add index `product_image(product_id, position)` |
| 4 | **`activation_key.code` has no uniqueness** | 🟡 | Enforce unique code per key in code (or a later unique index) to avoid issuing duplicates |
| 5 | **Empty / loading / error UI states** not in wireframes | 🟡 | Phase-5: zero-results (catalog & search), product-not-found, empty-cart, cold-start/500 toast |
| 6 | **Search facet scope** — `/filters` is catalog-wide, not scoped to a search result set | 🟡 | Acceptable for MVP; note that filters on a search page use the global ranges |
| 7 | **No "clear cart" endpoint** | ⚪ | Delete items individually for MVP; add later if needed |
| 8 | **Price snapshot vs live price** — cart shows `unit_price` snapshot; product page shows live `listing.price` | ⚪ | Intended (ADR-0013); optionally surface "price changed" in cart later |
| 9 | **Checkout, payment, auth, order history, key delivery** | ⚪ | Deferred by scope (ADR-0007); cart ends at "proceed to checkout" |
| 10 | **CORS exact origin, rate limiting, response caching** | ⚪ | Ops hardening; set CORS to the Vercel origin in Phase 6, rest deferred |

## Resolutions (2026-12-24 — ADR-0015)

| # | Status |
|---|--------|
| 1 cart lifecycle | **Fixed** — `POST /carts` creates (optionally + first item) / auto on first add → returns cartId+token (`api-contracts.md` §4) |
| 2 pagination tiebreak | **Fixed** — `, product.id` added to search + catalog queries (`physical.md`) |
| 3 cover `position=0` | **Accepted** — seed guarantees it; index `product_image(product_id, position)` added |
| 4 `activation_key.code` | **Fixed** — DB `UNIQUE` (`physical.md`, ERD) |
| 5 empty/error UI states | **Deferred to Phase 5** |
| 6–10 | As noted above (scoped/ops) |
