# Project Context — Automation Platform MVP (Temporal Edition)

## The Problem

Teams running automations via Jenkins, cron jobs, or raw scripts face a consistent pain:

- Job exits 0 → Jenkins says ✅ → but nothing actually happened
- Silent failures are the norm, not the exception
- Debugging means grepping through raw logs with no structure
- No real-time visibility into what a running job is doing
- Rundeck POCs at CK have failed (exact reason unknown, but gap is confirmed real)

**The core pain: automation jobs run, but you don't actually know if they succeeded.**

---

## What We Are Building

A **self-hosted automation execution platform** delivered as a **Helm chart**.

Clients install it into their own Kubernetes cluster. They bring:
- Their own container images (the automation scripts)
- Their own credentials backend (AWS Secrets Manager, Vault, K8s Secrets)
- Their own image registry (ECR, GCR, DockerHub)

We bring:
- Temporal-backed execution engine (durable, crash-safe)
- Real-time log streaming
- Structured failure reporting (two-level: technical + plain english)
- A clean UI for both DevOps engineers and platform team members

---

## What We Are NOT Building

- A workflow orchestration engine from scratch (Temporal handles this)
- A CI/CD tool
- A secrets store
- An image registry
- A use-case-specific tool (any automation, any target system)

---

## Architecture

```
UI (React)
 ↕ REST                    ↕ WebSocket (live logs)
API Server (Go)          Log Streamer (Go)
 ↓ start workflow            ↑ pod logs
Temporal Server + Worker (Go)
 ↓ execute activity
K8s Job (any container image)
 ↓
External Systems (AWS, Jira, Google, any API)
```

### What Temporal Owns (You Write Zero of This)
- Job queue
- State machine (pending → running → succeeded → failed)
- Retry logic
- Crash recovery
- Workflow history and audit trail
- Concurrent execution management

### What You Own (Your Differentiator)
- API Server — job CRUD, run trigger, failure report API
- Temporal Worker — defines the workflow and K8s activity
- Log Streamer — pod log tailing → WebSocket → UI
- Failure analysis — parse stderr + exit code → structured report
- UI — jobs list, live log view, two-level failure report
- Helm chart — umbrella chart packaging everything

---

## Components

| Component | Language | Responsibility |
|---|---|---|
| API Server | Go | Job CRUD, trigger, run history, failure reports |
| Temporal Worker | Go | Workflow definition + K8s Job activity |
| Log Streamer | Go | Pod log tailing → WebSocket → UI |
| UI | React | Jobs list, run trigger, live logs, failure reports |
| Temporal Server | Temporal (Helm) | Durable execution, state, retries — not your code |
| PostgreSQL | — | Job definitions, run metadata, failure reports, logs |

---

## Target Users

Two personas, one UI:

**DevOps Engineer** — wrote the automation, needs raw technical detail on failure (stack trace, exact line, error code)

**Platform Team Member** — monitors automations they didn't write, needs plain-english summary (what failed, why, what to do)

Default view is human-readable. Technical drill-down is always one click away.

---

## Delivery Model

**Self-hosted Helm umbrella chart.**

```bash
helm install autoplatform your-repo/autoplatform \
  --set imageRegistry=client-ecr-url \
  --set credentialsBackend=aws-secrets-manager \
  --namespace autoplatform --create-namespace
```

- Runs entirely inside client's cluster
- Temporal + PostgreSQL bundled inside umbrella chart
- No data leaves their infrastructure
- Security-team friendly
- Client configures only: image registry, credentials backend

---

## Tech Stack

| Layer | Choice | Reason |
|---|---|---|
| Backend | Go | Concurrency for log streaming + K8s watching, mentor preference |
| Workflow engine | Temporal | Replaces Redis queue + Controller state machine entirely |
| UI | React | WebSocket support, component-based |
| Database | PostgreSQL | Job definitions, run history, failure reports |
| Execution | Kubernetes Jobs API | Native, cluster-agnostic, no Argo |
| Packaging | Helm (umbrella) | Bundles your services + Temporal + Postgres |

---

## What Temporal Eliminates vs Previous Plan

| Previous (manual) | Now (Temporal) |
|---|---|
| Redis queue | Gone — Temporal task queue |
| Controller state machine | Gone — Temporal workflow state |
| Crash recovery + reconciliation | Gone — Temporal durability |
| Retry logic | Gone — Temporal retry policy |
| Orphan job detection | Gone — Temporal handles it |
| ~3 weeks of Controller work | ~2 days of workflow + activity code |

---

## MVP Scope

### In Scope
- Submit a job (container image + credential references + env vars)
- Manual trigger
- Temporal workflow per run (durable, crash-safe)
- Real-time log streaming to UI via WebSocket
- Job run history
- Structured failure report (two-level)
- Pluggable credentials backend (config-driven)
- Helm umbrella chart

### Out of Scope (Post-MVP)
- Cron scheduling
- Multi-step workflow DAGs
- AI-based failure analysis
- Multi-cluster support
- RBAC / multi-tenancy
- Alerting / notifications

---

## Database Schema

```sql
CREATE TABLE jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    image TEXT NOT NULL,
    credentials JSONB,
    env_vars JSONB,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE runs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID REFERENCES jobs(id),
    workflow_id TEXT,
    status TEXT NOT NULL,
    triggered_by TEXT,
    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,
    exit_code INT,
    pod_name TEXT,
    created_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE failure_reports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id UUID REFERENCES runs(id),
    technical_summary TEXT,
    plain_summary TEXT,
    error_type TEXT,
    created_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE run_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id UUID REFERENCES runs(id),
    content TEXT,
    created_at TIMESTAMPTZ DEFAULT now()
);
```

---

## API Surface

```
POST   /api/v1/jobs                 → create job
GET    /api/v1/jobs                 → list jobs
GET    /api/v1/jobs/:id             → get job
PUT    /api/v1/jobs/:id             → update job
DELETE /api/v1/jobs/:id             → delete job
POST   /api/v1/jobs/:id/run         → manual trigger

GET    /api/v1/runs                 → all runs
GET    /api/v1/runs/:id             → run detail + failure report
GET    /api/v1/runs/:id/logs        → full logs (REST)
WS     /api/v1/runs/:id/logs/stream → live logs (WebSocket)

GET    /api/v1/health               → health check
```

---

## Key Design Principles

1. Platform is a black-box runner — does not care what the automation does
2. Credentials are never stored — only references, resolved at runtime
3. Failure reports are first-class output
4. Temporal owns execution reliability — you own observability
5. Cluster-agnostic — EKS for MVP testing, standard K8s APIs throughout

---

## Testing Environment

- Local: `temporal server start-dev` + kind or minikube
- MVP demo: EKS
