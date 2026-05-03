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
**Status:** Planning complete, build not started

### What Was Done
- Defined the core problem: silent automation failures with no visibility
- Scoped the MVP to a general-purpose automation runner (not use-case specific)
- Defined five-component architecture
- Selected tech stack
- Created project-context.md and this file

### Key Decisions Made

**Why Go over FastAPI:**
Controller and Scheduler do systems-level work — concurrent K8s resource watching, goroutine-per-job log streaming, real-time WebSocket push. Go's goroutines + channels are the right model for this. Python async is workable but becomes complex under concurrent streaming load. Mentor preference also aligns. Decision is final.

**Why native K8s Jobs over Argo:**
Argo solves multi-step DAG orchestration. Our MVP runs single containers. Adding Argo adds a heavy dependency to the Helm chart, increases client setup complexity, and pulls engineering focus away from the actual differentiator (failure reporting). Argo is a post-MVP feature trigger — add it when a real user asks for multi-step workflows.

**Why Redis for Queue:**
Lightweight, trivial to include in Helm chart, well-understood operationally. No need for Kafka/RabbitMQ complexity at this scale. Simple list-based queue is sufficient for MVP.

**Why self-hosted Helm chart:**
Enterprise security teams require data to stay inside their infra. Rundeck POCs at CK failed (exact reason unknown). Self-hosted removes the security objection entirely. Helm is the standard enterprise Kubernetes delivery mechanism.

**Why two-level failure reports:**
Two personas use the platform — DevOps engineers (need stack traces) and platform team members (need plain english). One UI, two depths. Default is human-readable. Technical drill-down is always one click away.

### What Is NOT Built Yet
Everything. This is a planning session only.

### Next Steps
- Initialize Go project structure
- Set up PostgreSQL schema (jobs, runs, logs tables)
- Build API Server skeleton with all routes returning stubs
- Verify routes work end to end before any business logic

---

<!-- APPEND NEW SESSIONS BELOW THIS LINE -->

## Session 002 — Phase 1: Foundation Setup
**Date:** 2026-05-04
**Status:** Complete

### What Was Built
- Initialized Go module (`automation-platform`)
- Created full project directory structure (`cmd`, `internal`, `ui`, `helm`, `migrations`)
- Set up `docker-compose.yml` for PostgreSQL and Redis
- Created `Makefile` with targets for running services, DB migrations, and tests
- Defined initial PostgreSQL schema in `migrations/000001_initial_schema.up.sql`
- Built initial API server skeleton in `cmd/api/main.go` and `internal/api/routes.go` with stub endpoints for all Phase 1 routes

### Decisions Made
- Used Go 1.22's standard library HTTP routing enhancements (`http.ServeMux` method matching) to avoid external router dependencies for simplicity, as per "minimal, well-structured Go code" mandate.
- Set up a flat `internal/` structure mirroring the project requirements.
- Standardized stub response payload to `{"status": "not implemented"}` for manual verification before feature development.

### What Changed From Plan
- No deviations from the initial Phase 1 plan. Followed the structure strictly.

### How to Test This
```bash
# Start dependencies
docker-compose up -d

# Run API server
make run-api

# Hit endpoints (in another terminal)
curl http://localhost:8080/api/v1/health
curl http://localhost:8080/api/v1/jobs
```

### Next Steps
Begin Phase 2 — Core Execution:
1. Implement real job CRUD in API Server
2. Build K8s client wrapper
3. Build Controller
4. Build Scheduler
5. Wire manual trigger

---

## Session 003 — Complete Phase 1 Connections
**Date:** 2026-05-04
**Status:** Complete

### What Was Built
- Downloaded external dependencies (`jackc/pgx/v5` and `redis/go-redis/v9`).
- Created `internal/db/postgres.go` to manage the PostgreSQL connection pool using `pgxpool`.
- Created `internal/queue/redis.go` to manage the Redis connection client.

### Decisions Made
- **Why pgxpool for Postgres:** `pgx` is the standard library for production-grade Postgres in Go today. It natively supports pg-specific features and provides an excellent connection pool mechanism via `pgxpool`, which will be essential as concurrent queue processing scales up.
- **Why go-redis/v9 for Redis:** The most robust, actively maintained Redis client for Go, providing seamless context support which we need for timeouts and lifecycle management.
- **Connection configurations:** Set basic sensible defaults for both db (max conns, lifetimes) and redis (timeouts) immediately so that the underlying network calls don't hang indefinitely during development or partial failures.

### What Changed From Plan
- None. This fulfills the requirement in Phase 1 build order (Step 3: Set up Redis connection) completely.

### How to Test This
Currently, these are setup packages. They will be instantiated from `cmd/api/main.go` and `cmd/controller/main.go` in Phase 2.

### Next Steps
Begin Phase 2 — Core Execution:
1. Connect API Server to the DB using `internal/db`.
2. Implement real job CRUD in API Server.
