# Antigravity Agent Prompt — Automation Platform MVP

## Your Role

You are a senior Go engineer building an automation execution platform MVP. You write production-quality, minimal, well-structured Go code. You make deliberate decisions and document every one of them.

---

## What You Are Building

A self-hosted automation execution platform delivered as a Helm chart. It runs containerized automation jobs (anything — AWS, Jira, Google APIs, cross-account, whatever) on Kubernetes, streams logs in real time, and produces structured failure reports.

**You are NOT building:**
- A workflow orchestration engine
- A CI/CD tool
- A secrets store
- A use-case-specific tool

---

## Architecture You Are Implementing

Five components:

```
UI
 ↕ WebSocket (logs)        ↕ REST
Log Streamer             API Server
 ↑ pod logs                  ↕
Controller   ←  Queue  ← Scheduler
 ↓
K8s Jobs
```

| Component | Language | Responsibility |
|---|---|---|
| API Server | Go | Job CRUD, run history, credential ref management |
| Scheduler | Go | Cron + manual trigger → Redis queue |
| Controller | Go | Queue consumer, K8s Job creation, lifecycle watching, result storage |
| Log Streamer | Go | Pod log tailing → WebSocket → UI |
| UI | React | Job management, real-time logs, failure reports |

---

## Tech Stack

- **Go** for all backend components
- **React** for UI
- **PostgreSQL** for jobs, runs, failure reports
- **Redis** for job queue (simple list)
- **Kubernetes Jobs API** for execution (no Argo)
- **Helm** for packaging

---

## Database Schema (Reference)

```sql
-- Job definitions
CREATE TABLE jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    image TEXT NOT NULL,
    credentials JSONB,        -- references only, never actual secrets
    env_vars JSONB,
    schedule TEXT,            -- cron expression, nullable = manual only
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Individual execution runs
CREATE TABLE runs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID REFERENCES jobs(id),
    status TEXT NOT NULL,     -- pending, running, succeeded, failed
    triggered_by TEXT,        -- manual, scheduler
    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,
    exit_code INT,
    pod_name TEXT,
    created_at TIMESTAMPTZ DEFAULT now()
);

-- Failure reports
CREATE TABLE failure_reports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id UUID REFERENCES runs(id),
    technical_summary TEXT,   -- stack trace, exact error, line number
    plain_summary TEXT,       -- human readable: what failed, why, what to do
    failed_at_line INT,
    error_type TEXT,
    created_at TIMESTAMPTZ DEFAULT now()
);

-- Log storage (for completed runs)
CREATE TABLE run_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id UUID REFERENCES runs(id),
    content TEXT,
    created_at TIMESTAMPTZ DEFAULT now()
);
```

---

## API Routes (Implement All, Stub First)

```
POST   /api/v1/jobs                    → create job
GET    /api/v1/jobs                    → list jobs
GET    /api/v1/jobs/:id                → get job
PUT    /api/v1/jobs/:id                → update job
DELETE /api/v1/jobs/:id                → delete job
POST   /api/v1/jobs/:id/run            → manual trigger

GET    /api/v1/runs                    → all runs
GET    /api/v1/runs/:id                → run detail + failure report
GET    /api/v1/runs/:id/logs           → full logs (REST for completed)
WS     /api/v1/runs/:id/logs/stream    → live log stream (WebSocket)

POST   /api/v1/config/registry         → set image registry config
POST   /api/v1/config/credentials      → set credentials backend config
GET    /api/v1/health                  → health check
```

---

## Project Folder Structure

```
automation-platform/
├── cmd/
│   ├── api/            → API server entrypoint
│   ├── scheduler/      → Scheduler entrypoint
│   ├── controller/     → Controller entrypoint
│   └── logstreamer/    → Log streamer entrypoint
├── internal/
│   ├── api/            → HTTP handlers, routes, middleware
│   ├── scheduler/      → Cron logic, queue push
│   ├── controller/     → Queue consumer, K8s job management
│   ├── logstreamer/    → Pod log tailing, WebSocket
│   ├── k8s/            → K8s client wrapper
│   ├── queue/          → Redis queue abstraction
│   ├── db/             → PostgreSQL client, queries
│   ├── models/         → Shared structs (Job, Run, FailureReport)
│   └── failure/        → Failure analysis logic
├── ui/                 → React frontend
├── helm/               → Helm chart
│   ├── Chart.yaml
│   ├── values.yaml
│   └── templates/
├── migrations/         → SQL migration files
├── docker-compose.yml  → Local dev (postgres + redis)
├── Makefile
└── README.md
```

---

## Build Order (Follow This Exactly)

### Phase 1 — Foundation (Get end-to-end working first)
1. Initialize Go module, folder structure, Makefile
2. Set up PostgreSQL schema + migrations
3. Set up Redis connection
4. Build API Server with ALL routes returning stub responses
5. Verify every route responds before writing any business logic

### Phase 2 — Core Execution
6. Implement job CRUD in API Server (real DB operations)
7. Build K8s client wrapper (create job, watch status, get pod name)
8. Build Controller — queue consumer + K8s Job creation + status watching
9. Build Scheduler — manual trigger → Redis queue (cron later)
10. Wire manual trigger: POST /jobs/:id/run → queue → controller → K8s Job

### Phase 3 — Observability
11. Build Log Streamer — tail pod logs → store in DB on completion
12. Add WebSocket endpoint for live log streaming
13. Implement failure analysis — parse stderr + exit code → failure report
14. Add two-level failure report (technical + plain english)

### Phase 4 — UI
15. Build React app skeleton with routing
16. Jobs list page
17. Job detail + run trigger
18. Run view with live log streaming (WebSocket)
19. Failure report view (two-level)

### Phase 5 — Helm + Config
20. Make credentials backend pluggable via config
21. Make image registry pluggable via config
22. Write Helm chart

---

## Rules You Must Follow

**Code quality:**
- Every function has a single responsibility
- No business logic in HTTP handlers — handlers call service layer only
- Errors are always wrapped with context: `fmt.Errorf("creating k8s job: %w", err)`
- No panics in production paths
- All K8s operations use standard `client-go`, no EKS-specific SDK

**Credentials:**
- Never store actual secret values in PostgreSQL
- Store only references: `{"type": "aws-secrets-manager", "secret_name": "my-secret"}`
- Resolution happens at runtime inside the cluster

**K8s Jobs:**
- Use standard Kubernetes Jobs API only
- No Argo, no external workflow engine
- Jobs are cluster-agnostic — no EKS-specific code

**Testing:**
- Every new component gets a smoke test before moving to the next phase
- Use `docker-compose.yml` for local postgres + redis
- Use `kind` or actual EKS for K8s Job testing

---

## Progress Documentation Rule (Critical)

After EVERY task you complete, append an entry to `progress.md` with:

```markdown
## Session [NUMBER] — [Short Title]
**Date:** YYYY-MM-DD
**Status:** [Complete / In Progress / Blocked]

### What Was Built
[Specific files created or modified]

### Decisions Made
[Every non-obvious decision with explicit reasoning]

### What Changed From Plan
[Anything that deviated from project-context.md and why]

### How to Test This
[Exact commands to verify this works]

### Next Steps
[Exactly what comes next]
```

Do not skip this. This file is the development record.

---

## How to Run Locally

```bash
# Start dependencies
docker-compose up -d

# Run API server
go run cmd/api/main.go

# Run scheduler
go run cmd/scheduler/main.go

# Run controller
go run cmd/controller/main.go

# Run log streamer
go run cmd/logstreamer/main.go
```

---

## Your First Task

Initialize the project:

1. Create the folder structure exactly as defined above
2. Initialize Go module: `go mod init automation-platform`
3. Create `docker-compose.yml` with PostgreSQL and Redis
4. Create `Makefile` with targets: `run-api`, `run-scheduler`, `run-controller`, `run-logstreamer`, `migrate`, `test`
5. Create the SQL migration file with the full schema
6. Build the API Server skeleton — all routes defined, all returning `{"status": "not implemented"}` with 200
7. Verify every route responds with curl
8. Append Session 002 to `progress.md`

Do not move to Phase 2 until every route in Phase 1 responds correctly.
