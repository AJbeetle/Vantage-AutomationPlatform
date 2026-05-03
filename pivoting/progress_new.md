# Progress Log — Automation Platform MVP

## How This File Works

Every time the Antigravity agent executes a task, it appends an entry here with:
- What was built
- Why decisions were made
- What changed from the plan and why
- What to do next

This file is the source of truth for development history.

---

## Session 001 — Project Definition
**Date:** 2026-05-04
**Status:** Complete

### What Was Done
- Defined core problem: silent automation failures with no visibility
- Scoped MVP to general-purpose automation runner
- Defined five-component architecture
- Selected Go + Redis + PostgreSQL + native K8s Jobs stack

### Key Decisions Made
- Go over FastAPI: systems-level concurrency for K8s watching and log streaming
- Native K8s Jobs over Argo: single containers, no DAG needed
- Redis for queue: lightweight, Helm-friendly
- Self-hosted Helm chart: security-team requirement

### Status at End of Session
Planning only. Nothing built.

---

## Session 002 — Phase 1: Foundation Setup
**Date:** 2026-05-04
**Status:** Complete

### What Was Built
- Go module initialized
- Full project directory structure
- docker-compose.yml for PostgreSQL and Redis
- Makefile with service targets
- PostgreSQL schema migration
- API server skeleton — all routes returning stubs

### Decisions Made
- Used Go 1.22 stdlib HTTP routing to avoid external router dependencies
- Standardized stub response: `{"status": "not implemented"}`

### How to Test
```bash
docker-compose up -d
make run-api
curl http://localhost:8080/api/v1/health
```

---

## Session 003 — DB + Redis Connection Packages
**Date:** 2026-05-04
**Status:** Complete

### What Was Built
- `internal/db/postgres.go` — pgxpool connection
- `internal/queue/redis.go` — go-redis v9 client

### Decisions Made
- pgxpool for connection pooling under concurrent controller load
- go-redis/v9 for context-aware Redis operations

---

## Session 004 — ARCHITECTURE PIVOT: Temporal Replaces Manual Controller
**Date:** 2026-05-04
**Status:** Decision recorded, rebuild starting

### What Changed and Why

After completing Phase 1 foundation, the team evaluated whether building a manual
Controller (queue consumer + state machine + crash recovery + retry logic) was the
right use of time for an MVP.

**Decision: Switch to Temporal as the execution engine.**

**Reasoning:**

The manual controller approach required building:
- Redis list-based queue
- State machine (pending → running → succeeded → failed)
- Crash recovery and orphan reconciliation
- Retry logic
- Concurrent worker goroutines

Temporal provides all of this out of the box, is self-hostable via official Helm chart,
runs on PostgreSQL (same DB we already have), and reduces the Controller to:
- One workflow function (~20 lines)
- One K8s activity function (~50 lines)

This saves approximately 2-3 weeks of plumbing work and lets development focus
on the actual differentiator: observability and failure reporting.

**What is discarded from Phase 1:**
- `internal/queue/redis.go` — no longer needed (Temporal owns the queue)
- Redis dependency in docker-compose.yml — removed
- Redis from Helm chart — removed

**What is kept:**
- `internal/db/postgres.go` — still used (Temporal also uses PostgreSQL)
- All API server skeleton routes — still valid
- Project folder structure — still valid

**New component map:**

| Old | New |
|---|---|
| Scheduler + Redis queue | Temporal task queue (built-in) |
| Controller state machine | Temporal workflow (you write ~20 lines) |
| Crash recovery | Temporal durability (built-in) |
| Retry logic | Temporal retry policy (config) |
| Log Streamer | Log Streamer (unchanged — still yours) |

### Next Steps
Rebuild Phase 2 with Temporal:
1. Get Temporal running locally via `temporal server start-dev`
2. Define Temporal worker, workflow, and K8s activity
3. Wire API trigger → Temporal workflow start
4. Verify end-to-end: POST /jobs/:id/run → K8s Job runs → status updates

---

<!-- APPEND NEW SESSIONS BELOW THIS LINE -->
