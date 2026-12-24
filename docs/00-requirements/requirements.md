# Phase 0 — Requirements & Scope

**Status:** APPROVED · **Updated:** 2026-12-24

> **MVP delivered so far:** Store/catalog (filters, sort, pagination, 249 real-game
> products), typo-tolerant Search with **trending-search dropdown** (ADR-0018),
> Product page with multi-seller offers and **live stock / add-to-cart**, and a Cart
> with editable quantities. Checkout, Auth and the Homepage-blocks architecture are
> the next phases (deploy first, then extend). A holiday theme toggle is a bonus.

## 1. Objective

Build a digital-key marketplace web app in Eneba's style. Visitors browse a catalog,
land on a block-assembled homepage, search (typo-tolerant), open a product page with
offers from multiple sellers, and — once signed in — buy a key via a simulated
checkout and view order history.

## 2. Scope (spec is intentionally vague — we bound it and justify)

| In scope | Notes |
|----------|-------|
| Store / catalog | Filters (platform, region, price), sort, pagination, name search |
| Homepage | Assembled from independent blocks, each fed by its own backend module/table |
| Search | Name search, typo-tolerant + partial match, app-wide |
| Product page | Details + multiple seller offers to compare |
| Checkout | Cart → simulated payment → digital key delivery |
| Authentication | Register/sign-in; checkout + order history gated |
| Eneba styling | Applied to every screen |

| Out of scope | Justification |
|--------------|---------------|
| Real payments / real money | Spec says simulated / test-mode only |
| Seller onboarding & dashboards | Seed seller + offer data; buyer-side compare is what's graded |
| Reviews, wishlist, refunds, messaging | Not required; spend the time on depth features |
| Admin panel | Content seeded via migrations/fixtures |
| Email delivery | Keys shown in-app + in order history instead |
| Multi-currency/i18n logic | Display-only; full i18n out of scope |

**MVP focus (see ADR-0007):** build only **Search**, **Product page**, and **Cart**
end-to-end first (deep + polished). Multi-seller offers live on the product page and
stay in MVP; fuzzy search stays in MVP. **Deferred** and extended later in order:
Checkout + simulated payment → Auth + order history → Homepage-blocks architecture.

## 3. Actors

| Actor | Can do |
|-------|--------|
| Visitor (anonymous) | Browse store, homepage, search, view product pages |
| Buyer (authenticated) | All of the above + cart, checkout, order history, keys |
| Seed data | Sellers, offers, catalog products, homepage block content |

## 4. Functional requirements

| ID | Area | Requirement |
|----|------|-------------|
| FR-1 | Store | List products (image, title, platform, region, lowest price); filter by platform/region/price; sort by price/name/popularity; paginate; name search |
| FR-2 | Homepage | Render from a backend-supplied list of blocks (type + payload); block types `banner`, `best_sellers`, `deals` (extensible); each type has its own module/endpoint/data source; nothing hardcoded in frontend |
| FR-3 | Search | App-wide search box; results page; typo-tolerant + partial match (trigram); ranked; empty-state handled; **trending-search dropdown** ranked by a time-decayed popularity score (ADR-0018) |
| FR-4 | Product page | Product details (title, description, image gallery, platform, genre); list seller offers with price, seller, rating, region; **live stock** ("N of M left", "in cart"); add chosen offer to cart |
| FR-5 | Checkout | Cart add/remove + totals; checkout requires sign-in; simulated/test payment; on success deliver key(s) + record order |
| FR-6 | Auth | Register + sign in (email + hashed password); token/session auth; protect checkout + order history; order history lists orders and their keys |
| FR-7 | Styling | Dark Eneba theme: palette, typography, spacing, consistent components, responsive |

## 5. Non-functional requirements

| ID | Category | Requirement |
|----|----------|-------------|
| NFR-1 | Cost | Free-tier only, zero paid services (ADR-0006) |
| NFR-2 | Footprint | Low memory (single Go binary), cold-start tolerant, one Postgres |
| NFR-3 | Security | Hashed passwords, auth on protected routes, input validation, secrets in env vars only |
| NFR-4 | Explainability | Simple idiomatic code the author can defend line-by-line |
| NFR-5 | Performance | Indexed catalog/search queries; pagination to bound payloads |
| NFR-6 | Observability | Basic request logging on the backend |

## 6. Assumptions

| # | Assumption |
|---|------------|
| A1 | Products are digital keys/gift cards; "inventory" = a pool of key codes per offer |
| A2 | One product → many offers; each offer belongs to one seller |
| A3 | Keys pre-seeded; delivery = assigning an unused key to the order |
| A4 | Catalog, sellers, offers, block content seeded via migrations/fixtures |

## 7. Success criteria (maps to deliverables)

| # | Criterion |
|---|-----------|
| S1 | All seven parts work end-to-end on the deployed URL |
| S2 | Three standout features demonstrably deeper than baseline |
| S3 | Public URLs live (Vercel + Render); GitHub repo public |
| S4 | `ai-log/conversation-log.md` has the full agent history |
| S5 | Author can explain architecture, data model, and any file |

## 8. Open questions (defaults in bold)

| # | Question | Options | Default |
|---|----------|---------|---------|
| Q1 | Postgres host | Neon / Supabase | **Neon** |
| Q2 | Auth approach | Own email+password JWT/session / provider | **Own JWT/session** |
| Q3 | Catalog content | Realistic Eneba-like seed / generic placeholders | **Realistic seed** |
