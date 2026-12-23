# Latency, Throughput & CAP

**Status:** DRAFT · Rough, order-of-magnitude figures for our **free-tier** stack.
Treat as design expectations to **measure in Phase 6**, not guarantees.

## Assumptions
- Frontend: static SPA on Vercel edge CDN.
- Backend: Go API on Render **free** web service (~0.1 shared vCPU, 512 MB, **spins down after ~15 min idle**).
- DB: Postgres on Neon **free** (compute **autosuspends** when idle; resumes on demand).
- Dataset: small (≤ ~100k products); indexed queries (incl. GIN trigram for search).
- Load: a handful of concurrent users (demo/assignment), read-heavy.

## Latency (per request)

| Phase | Warm | Cold (after idle) |
|-------|------|-------------------|
| SPA assets (Vercel CDN) | 20–50 ms | same (static, edge-cached) |
| Network: client → Render | 30–150 ms (geo-dependent) | same |
| Go handler compute | < 5 ms | same |
| Neon query (indexed, small data) | 1–10 ms | +resume: 0.3–3 s |
| Render instance wake | — | up to ~50 s (first hit) |
| **End-to-end API p50 (warm)** | **~80–250 ms** | — |
| **End-to-end API p95 (warm)** | **~400–800 ms** | — |
| **First request after idle (cold)** | — | **seconds → up to ~1 min** |

Fuzzy search (`pg_trgm` + GIN) on a small catalog: single-digit to tens of ms.

## Throughput (sustained)

| Component | Rough capacity | Bottleneck |
|-----------|----------------|-----------|
| Go API on Render free | ~10–50 simple req/s | 0.1 shared vCPU |
| Neon free | ~tens of queries/s | compute + connection cap (use a pooler) |
| Vercel static | very high | edge CDN |

More than enough for the assignment demo; **not** production scale. The free-tier CPU
cap and cold starts dominate — not our code.

## CAP theorem — what applies to us

CAP says: when a **network partition** splits a *distributed* data store, you can keep
at most one of **Consistency** or **Availability** (Partition-tolerance is a given).

**Our case:** the data layer is a **single-node Postgres** (one Neon primary, no
replicas). There is nothing to partition at the DB level, so the CAP trilemma does not
really bite. We deliberately choose **Consistency**: one source of truth, ACID
transactions (e.g. the stock check + `cart_item` write happen atomically). We are
effectively **CP** in spirit.

**Our real weak point is Availability — but not because of CAP.** It comes from
single instances on a free tier: if the Render instance or Neon compute is down /
cold, the API is briefly unavailable (no failover, no replica).

| Property | Us |
|----------|-----|
| Consistency | **Strong** (single primary, ACID) |
| Availability | **Limited** (single instance + free-tier autosuspend/cold starts) |
| Partition tolerance | N/A at DB level (no distribution) |

**If we scaled later** (read replicas / multi-region), *then* CAP would force a real
trade-off: during a partition, serve possibly-stale reads from a replica (**AP**) or
refuse them to stay consistent (**CP**). Given our read-heavy catalog, mild staleness
would be acceptable there.

## Mitigations (cheap, free-tier friendly)
- Graceful handling + retry/UI messaging on cold-start timeouts (see alternate-path journeys).
- Short-TTL caching of catalog/search responses to cut DB hits.
- Use Neon's connection pooler; keep queries indexed.
- `/health` endpoint; optional keep-warm ping (within free-tier limits).
