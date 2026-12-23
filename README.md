# Eneba Intern Assignment 2027 — Marketplace

A digital-key marketplace web app in Eneba's style.

- **Frontend:** React + TypeScript (Vite) → Vercel
- **Backend:** Go, REST, modular monolith → Render
- **Database:** PostgreSQL (+ `pg_trgm` for fuzzy search)

## Repository layout

```
.
├── CLAUDE.md                 # how we work on this project (read first)
├── docs/
│   ├── 00-requirements/      # Phase 0: scope & requirements
│   ├── 01-architecture/      # Phase 1: HLD, API contracts, diagrams
│   ├── 02-data-models/       # Phase 2: conceptual / logical / physical
│   ├── decisions/            # append-only architecture decision log (ADRs)
│   └── ui-ux/                # Eneba design system / palette
├── ai-log/                   # full agent chat history (graded deliverable)
├── frontend/                 # React app (added in Phase 3)
└── backend/                  # Go API (added in Phase 3)
```

## Status

Phase 0 (requirements) — in review. No application code yet; see `CLAUDE.md` for the
phase gates.

## Deliverables (per assignment)

- [ ] GitHub repo link
- [ ] Public deployed URL (Vercel + Render)
- [ ] Full agent chat history (`ai-log/conversation-log.md`)
