# Project Context — Automation Platform MVP

## The Problem

Teams running automations via Jenkins, cron jobs, or raw scripts face a consistent pain:

- Job exits 0 → Jenkins says ✅ → but nothing actually happened
- Silent failures are the norm, not the exception
- Debugging means grepping through raw logs with no structure
- No real-time visibility into what a running job is doing
- Rundeck POCs at CK have failed (exact reason unknown, but the gap is confirmed real)

**The core pain: automation jobs run, but you don't actually know if they succeeded in any meaningful way.**

---

## What We Are Building

A **self-hosted automation execution platform** delivered as a **Helm chart**.

Clients install it into their own Kubernetes cluster. They bring:
- Their own container images (automation scripts)
- Their own credentials backend (AWS Secrets Manager, Vault, K8s Secrets)
- Their own image registry (ECR, GCR, DockerHub)

We bring:
- Job execution engine (K8s Jobs)
- Real-time log streaming
- Structured failure reporting
- A clean UI for both DevOps engineers and platform team members

---

## What We Are NOT Building

- A workflow orchestration engine (not Argo, not Airflow)
- A CI/CD tool
- A secrets store
- An image registry
- A use-case-specific tool (not just EBS cleanup — any automation)

---

## Target Users

Two personas, one UI:

**DevOps Engineer** — wrote the automation, needs raw technical detail on failure (stack trace, exact line, error code)

**Platform Team Member** — monitors automations they didn't write, needs plain-english summary (what failed, why, what action is needed)

The UI serves both. Default view is human-readable. Drill-down is always available.

---

## Delivery Model

**Self-hosted Helm chart.**

```bash
helm install automation-platform your-repo/platform \
  --set imageRegistry=client-ecr-url \
  --set credentialsBackend=aws-secrets-manager
```

- Runs entirely inside client's cluster
- No data leaves their infrastructure
- Security-team friendly
- Low maintenance footprint

---

## MVP Scope

### In Scope
- Submit a job (container image + credential references + env vars)
- Manual trigger + cron-based scheduling
- Real-time log streaming to UI via WebSocket
- Job run history
- Structured failure report (two-level: technical + plain english)
- Pluggable credentials backend (config-driven)
- Pluggable image registry (config-driven)
- Helm chart for installation

### Out of Scope (Post-MVP)
- Multi-step workflow DAGs (Argo integration)
- AI-based failure analysis
- Multi-cluster support
- RBAC / multi-tenancy
- Alerting / notifications

---

## Architecture

Five components:

```
UI
 ↕ WebSocket (logs)        ↕ REST
Log Streamer             API Server
 ↑ pod logs                  ↕
Controller   ←  Queue  ← Scheduler
 ↓
K8s Jobs (EKS for MVP, cluster-agnostic by design)
```

### Components

| Component | Responsibility |
|---|---|
| **UI** | Job management, config, real-time log view, failure reports |
| **API Server** | Business logic, job CRUD, run history, credential reference management |
| **Scheduler** | Watches cron schedules + manual triggers, pushes to queue |
| **Controller** | Picks from queue, creates K8s Job, watches lifecycle, captures exit code, stores result |
| **Log Streamer** | Tails pod logs, pushes to UI via WebSocket |

---

## Tech Stack

| Layer | Choice | Reason |
|---|---|---|
| Backend (API + Controller + Scheduler) | **Go** | Superior concurrency for K8s watching + log streaming, mentor preference, production-grade |
| UI | **React** | Component-based, good WebSocket support |
| Queue | **Redis** (simple list) | Lightweight, no heavy infra, works well in Helm |
| Database | **PostgreSQL** | Job definitions, run history, structured failure reports |
| Execution | **Kubernetes Jobs API** | Native, no extra dependencies, cluster-agnostic |
| Packaging | **Helm** | Standard enterprise delivery |

---

## API Surface (MVP)

```
POST   /jobs              → create job definition
GET    /jobs              → list all jobs
GET    /jobs/:id          → get job detail
POST   /jobs/:id/run      → manual trigger
GET    /runs              → all run history
GET    /runs/:id          → specific run detail + failure report
GET    /runs/:id/logs     → full log for a run (WebSocket for live)
POST   /config/registry   → configure image registry
POST   /config/credentials → configure credentials backend
```

---

## Key Design Principles

1. **Platform is a black box runner** — it does not need to understand what the automation does
2. **Credentials are never stored** — only references are stored, resolution happens at runtime via client's backend
3. **Failure reports are first-class** — not an afterthought, the primary output of every run
4. **Two-level failure view** — technical detail for engineers, plain english for platform teams
5. **Cluster-agnostic** — EKS for MVP testing, but no EKS-specific code

---

## Testing Environment

- EKS cluster for MVP development and testing
- Local: kind or minikube for unit/integration development
