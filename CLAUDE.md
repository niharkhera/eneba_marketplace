# CLAUDE.md — Eneba Intern Assignment 2027

This file is the source of truth for how we work on this project. Read it at the
start of every session.

## 1. What we are building

A marketplace web application in **Eneba's style** (matches eneba.com), per the
assignment in `Eneba Internship Assignment.pdf`. Users browse a catalog of digital
game keys / gift cards, compare offers from multiple sellers, and buy keys via a
simulated/test-mode checkout.

## 2. Locked stack (see docs/decisions/DECISIONS.md for rationale)

| Layer    | Choice                                   | Deploy (free tier) |
|----------|------------------------------------------|--------------------|
| Frontend | React + TypeScript (Vite)                | Vercel             |
| Backend  | Go, REST API, modular monolith           | Render             |
| Database | PostgreSQL + `pg_trgm` (fuzzy search)    | Neon or Supabase   |

Repo layout: **monorepo**, split deploy.

## 3. Scope — MVP first (see ADR-0007)

Build only three pages end-to-end first, deep and polished:
1. **Search** — typo-tolerant + partial-name search via Postgres `pg_trgm`.
2. **Product page** — one product, multiple seller offers to compare.
3. **Cart** — add/remove offers, totals (anonymous/local cart for now).

Supporting minimum: a catalog/store listing to reach products; seed data for
products, sellers, offers.

Deferred, extended later in this order: Checkout + simulated payment → Auth + order
history → Homepage-blocks architecture.

## 4. Workflow — hard gates (NO CODE until gates pass)

```
Phase 0  Requirements & scope      docs/00-requirements/   [GATE: user approves]
Phase 1  HLD + API contracts       docs/01-architecture/   [GATE: user approves]
Phase 2  Data models C/L/P         docs/02-data-models/    [GATE: user approves]
───────────────── app code begins ONLY after Phase 2 approval ─────────────────
Phase 3  Vertical slice #1 (one standout) → tested → deployed
Phase 4  Slices #2 and #3
Phase 5  Remaining parts + polish
```

Rule: **do not write application code until the user approves Phase 2.** Docs are
not code. Advance one gate at a time; never skip ahead without explicit approval.

## 5. Decision log discipline

Every architectural choice + its tradeoff goes in `docs/decisions/DECISIONS.md`
immediately. It is **append-only, newest entry at the bottom** (Kafka-log style),
numbered `ADR-000N`, dated. Never rewrite past entries; supersede them with a new
one that references the old.

## 6. Mandatory deliverables (no evaluation without these)

1. GitHub repo link(s).
2. Public URL on a free-tier host (frontend on Vercel, backend on Render).
3. **Full agent chat history** (prompts + responses) as markdown in
   `ai-log/conversation-log.md`. Keep this updated; it is graded.

## 7. Eneba styling

Colors, typography, spacing and components follow eneba.com. Extract the real
palette into `docs/ui-ux/design-system.md` before building UI (Phase 1/3).

## 8. Working with Claude

- Discuss and finalize in docs before coding; use plan mode for design turns.
- Keep code simple and explainable — the author must be able to defend every line.
- Commit per phase once code starts, so progress is auditable.

## 9. Git commit messages

Conventional style: `type(scope): imperative summary`
(e.g. `feat(search): add trigram fuzzy matching`). Types: feat, fix, docs, refactor,
test, chore, style, build. One logical change per commit; body explains *why* when
not obvious. **No AI attribution or co-author trailer** in commit messages.

Commit (and push/PR) only when the user asks.

## 10. Diagrams (see ADR-0008, ADR-0009)

- **Engineering diagrams** (use-case, customer journey, HLD container/component,
  sequence, class / data-model LLD) → PlantUML (`.puml`), rendered headlessly:
  `plantuml -tpng -tsvg file.puml`.
- **UI wireframes** (Phase 3) → draw.io (`.drawio`), **5 layout options per page**
  (Search, Product, Cart).

Keep editable source in `docs/` plus rendered images for review. Tooling is local
(plantuml, drawio, java installed); kroki.io is an OSS fallback.

## 11. Code principles (Phase 4+)

Simple and working first. **DRY · YAGNI · KISS.** University-project friendly:
readable over clever; the author must be able to explain every line.

- **Backend (Go):** raw SQL via `pgx` (no ORM — explicit and explainable). Thin
  modules: each is `handler.go` + `repo.go`. Cross-cutting lives in `httpx`
  (CORS, logging, recover, request-id, JSON + error envelope). No premature
  interfaces/abstractions; add them only when a second caller needs them.
- **Frontend (React + TS):** plain `fetch` + small hooks + shared components. One
  `ProductGrid` page serves both `/catalog` and `/search` (ADR-0014). No Redux.
- **Tests:** cover the three code-enforced rules (cart grouping, stock limit,
  key status) + the fuzzy-search query. Don't chase 100% coverage (YAGNI).
- Secrets only via env vars; nothing hardcoded.

## 12. Repository layout (Phase 4+)

```
backend/                     # Go REST API (modular monolith) → Render
  cmd/api/main.go            # entrypoint: config → db → router → serve
  internal/
    config/  db/  httpx/  router/
    catalog/ search/ product/ cart/   # each: handler.go + repo.go
  migrations/ 0001_init.sql  0002_seed.sql
  .env.example
frontend/                    # React + TS (Vite) → Vercel
  src/
    api/         # fetch client + types
    theme/       # Eneba tokens (CSS vars from design-system.md)
    components/  # Header, ProductCard, FilterRail, …
    pages/ CatalogSearch.tsx  Product.tsx  Cart.tsx
  .env.example               # VITE_API_BASE_URL
docs/ · ai-log/ · README.md · CLAUDE.md
```
