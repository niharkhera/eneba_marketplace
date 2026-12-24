<!-- VARIANT 3 — Story / pitch. Narrative framing; good for a portfolio read. -->

<img src="assets/hero.svg" alt="Eneba marketplace" width="100%" />

# Eneba, rebuilt

On a game-key marketplace, two things decide whether you buy: **can you find the game**, and **can you trust the price**. This project rebuilds that core experience from Eneba — the finding and the comparing — end to end.

**[🌐 Try it live](#)** · **[💻 Read the code](#)**

### The problem
Shoppers mistype titles, and every game has a dozen sellers at different prices, regions and stock levels. A store lives or dies on handling both gracefully.

### What's built
- **Search that forgives typos.** `cybr qwest` still finds *Cyber Quest* — trigram matching with a spelling suggestion.
- **Offers you can compare.** Each game shows every seller's price, rating, region and live stock, side by side.
- **A cart that keeps its promises.** Live totals, editable quantities, and stock limits that can't be exceeded.
- **A search bar that learns.** Trending terms rise and fade on a time-decayed popularity score.

### How
A **React + TypeScript** front end, a **Go** REST API, and **PostgreSQL** doing the fuzzy search — each on a free tier (Vercel · Render · Neon).

> The full engineering story — architecture, data model, decisions, how to run it — is in **[README_DETAILED.md](README_DETAILED.md)**.
