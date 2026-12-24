
<img src="assets/hero.svg" alt="Eneba marketplace" width="100%" />

# Eneba — Digital Game-Key Marketplace

Browse thousands of game keys and gift cards, compare offers from multiple sellers, and check out — a focused clone of **eneba.com**, built end-to-end.

**[🌐 Live demo](https://eneba-marketplace-liard.vercel.app)** · **[💻 Source](https://github.com/niharkhera/eneba_marketplace)** · **[📓 Build log](ai-log/conversation-log.md)**

> **Live:** frontend on [Vercel](https://eneba-marketplace-liard.vercel.app) · API on [Render](https://eneba-api-aihy.onrender.com/api/v1/health) · database on Neon.
> _The API runs on Render's free tier, which sleeps after ~15 min idle — the first request may take 30–50s to wake._

---

<img src="assets/features.svg" alt="Features" width="100%" />

## ✨ Highlights

- 🔎 **Typo-tolerant search** — type `cyberpnk`, get *Cyberpunk 2077*, with a "did you mean".
- 🏷️ **Compare sellers** — every game lists multiple offers with rating, region, price and live stock.
- 🛒 **Smart cart** — live totals, editable quantities, stock limits enforced.
- 🔥 **Trending searches** — a popularity-ranked dropdown, right in the search bar.
- 🎄 **Holiday theme** — a one-tap festive skin over the real Eneba palette.

## 🧱 Built with

**React + TypeScript** (Vercel) · **Go REST API** (Render) · **PostgreSQL + pg_trgm** (Neon)

> Real catalog data with real cover art. For how it's built and how to run it, see **[README_DETAILED.md](README_DETAILED.md)**.
