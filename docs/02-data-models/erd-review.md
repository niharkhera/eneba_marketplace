# ERD v2 — Drawbacks & Recommendations

**Status:** DRAFT · Review of the revised data model ([diagrams/erd.png](diagrams/erd.png)).
Resolve these (or accept them) **before** writing the physical DDL / migration.

## Resolutions (decided 2026-12-23 — ADR-0013)

| # | Decision |
|---|----------|
| 1 region | **Fixed** — `region_id` FK added to `listing` |
| 2 popularity | **Accepted as-is** — omitted by design; catalog sorts by newest |
| 3 cover_image | **Accepted as-is** — derived from `product_image.position=0` |
| 4 cart_item unique | **By design** — grouping enforced in Go code, not DB |
| 5 status CHECK | **By design** — validity enforced in Go code |
| 6 currency mixing | **Scoped out** — MVP seeds all listings in EUR |
| 7 json vs jsonb | **Accepted as-is** — stays `json` |
| 8 category.tag UNIQUE | **By design** — enforced in code |
| 9 PK widths | **Accepted** — matched FK types to referenced PKs |
| 10 ON DELETE / FK indexes | **Fixed** — defined in `physical.md` |

Items below are the original findings for reference.

| # | Drawback | Impact | Recommendation |
|---|----------|--------|----------------|
| 1 | **`region` is orphaned** — no FK references it | Can't filter/search by region; key region-locking (a core Eneba trait) is unrepresentable | Add `region_id` FK on **`listing`** (region is per-offer) — or drop the `region` table if region is out of scope |
| 2 | **`product` lost `popularity`** | FR-1 "sort by popularity" has no backing column | Re-add `popularity int` (or derive from sales/clicks later); otherwise drop that sort option |
| 3 | **`product` lost `cover_image`** | Catalog/search cards need a thumbnail | Derive cover from `product_image` where `position = 0`, or re-add `cover_image` for a cheap single-image read |
| 4 | **`cart_item` has no `UNIQUE(cart_id, listing_id)`** | "Add again" creates duplicate lines instead of incrementing qty — contradicts the add-to-cart journey | Add composite UNIQUE constraint |
| 5 | **`activation_key.status` is unbounded `text`** | Typos/invalid states slip in; stock count (`status='available'`) becomes unreliable | Add `CHECK (status IN ('available','sold'))` (or an enum/lookup) |
| 6 | **Currency lives on `listing`; cart can mix currencies** | A cart with EUR + USD lines has an ambiguous subtotal | Either enforce one currency per cart, or store `currency` on `cart_item` and total per-currency |
| 7 | **`attributes` is `json`, not `jsonb`** | `json` can't be indexed/queried efficiently | Use `jsonb` |
| 8 | **`category.tag` not marked UNIQUE** | Duplicate category tags; unstable lookup by tag | Add UNIQUE on `category.tag` (like `product.tag`, `seller.handle`) |
| 9 | **Mixed PK widths** (`smallint`/`int`/`bigint`) | Fine, but FK columns must match exactly (done in ERD); `cart.id int` caps carts at ~2.1B | Acceptable for scope; revisit `cart`/`cart_item` to `bigint` only if churn is huge |
| 10 | **No `ON DELETE` / FK indexes defined yet** | Orphan rows on delete; slow joins | Define in `physical.md`: `ON DELETE CASCADE` for dependent rows + index every FK |

## Also changed vs v1 (not drawbacks, just noting)
- Money moved from integer `*_cents` → `numeric(12,2)`. Both are exact (no float error);
  `numeric` is fine. Pick one convention and keep it everywhere.
- Good additions: `category` (enables category browsing/filter), `seller.rating_count`,
  `seller.is_active`.

**Top 3 to fix before DDL:** #1 (region), #4 (cart_item unique), #6 (cart currency).
