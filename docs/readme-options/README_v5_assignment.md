<!-- VARIANT 5 — Assignment-aligned. Maps the build to the brief; recruiter-oriented. -->

<img src="assets/hero.svg" alt="Eneba marketplace" width="100%" />

# Eneba Marketplace — Internship Assignment

A marketplace web app in **Eneba's style**: browse game keys, compare seller offers, and buy via cart.

**[🌐 Live demo](#)** &nbsp;·&nbsp; **[💻 Source](#)** &nbsp;·&nbsp; **[📓 AI build log](ai-log/conversation-log.md)** &nbsp;·&nbsp; **[📖 Tech details](README_DETAILED.md)**

## ✅ What's delivered

| Area | Status |
|------|--------|
| 🏬 Catalog with filters, sort, pagination | ✅ |
| 🔎 Typo-tolerant search (+ "did you mean", trending) | ✅ |
| 🎮 Product page with multi-seller offers | ✅ |
| 🛒 Cart (live totals, stock limits, editable qty) | ✅ |
| 🎨 Eneba-styled UI (+ holiday theme) | ✅ |
| 💳 Checkout · 👤 Auth · 🏠 Homepage blocks | ⏳ next |

## 🧱 Stack & hosting

| Layer | Tech | Host |
|-------|------|------|
| Frontend | React + TypeScript (Vite) | Vercel |
| Backend | Go REST API (modular monolith) | Render |
| Database | PostgreSQL + `pg_trgm` | Neon |

## 📐 How it was built
Requirements → architecture → data model → code → tests → deploy, with every
decision recorded in **[docs/decisions/DECISIONS.md](docs/decisions/DECISIONS.md)**.
Run it yourself from **[README_DETAILED.md](README_DETAILED.md)**.
