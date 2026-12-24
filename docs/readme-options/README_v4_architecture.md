<!-- VARIANT 4 — Architecture-forward but friendly. Shows the system shape up top. -->

<img src="assets/hero.svg" alt="Eneba marketplace" width="100%" />

# Eneba — Game-Key Marketplace

A digital marketplace in Eneba's style: **search, compare sellers, and buy** game keys and gift cards.

**[🌐 Live demo](#)** · **[💻 Source](#)** · **[📖 Tech details](README_DETAILED.md)**

## 🗺️ At a glance

<img src="assets/architecture.svg" alt="Architecture" width="100%" />

Three small pieces, each on a free tier: a **React** front end talks to a **Go** REST API, which reads a **PostgreSQL** database. Fuzzy search runs in the database itself (`pg_trgm`), so there's no extra search service to run.

## ✨ What you can do

| | |
|---|---|
| 🔎 **Search** | Typo-tolerant, with suggestions |
| 🏷️ **Compare** | Multiple seller offers per game |
| 🛒 **Cart** | Live totals, editable quantity, stock limits |
| 🔥 **Discover** | Trending searches, filters, sort |
| 🎄 **Delight** | One-tap holiday theme |

Real catalog, real cover art, decimal-accurate pricing in EUR.
