# Progress Log — Automation Platform MVP

## How This File Works

Every time the Antigravity agent executes a task, it appends an entry here with:
- What was built
- Why decisions were made
- What changed from the plan and why
- What to do next

This file is the source of truth for development history.

---

## Session 001 — Phase 0: Project Definition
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

## Session 003 — Phase 1: Complete Connections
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

---

## Session 004 — Phase 2: Step 6: Job CRUD in API Server
**Date:** 2026-05-04
**Status:** Complete

### What Was Built
- Defined `Job` and `Run` models mapping exactly to Postgres in `internal/models/models.go`
- Implemented `JobRepository` with `Create`, `GetByID`, `List`, `Update`, `Delete` in `internal/db/job_repository.go` using `pgxpool`
- Built real API handlers utilizing `JobRepository` in `internal/api/job_handlers.go`
- Replaced stub handlers for jobs in `internal/api/routes.go`
- Wired `db.Connect` into `cmd/api/main.go`

### Decisions Made
- Used raw SQL with `pgxpool` over an ORM to keep data access explicit, performant, and precisely matching the pre-defined Postgres schema.
- Structured handlers to take dependencies (the repository) via a struct method receiver, adhering to clean dependency injection rather than using global variables.

### What Changed From Plan
- Applied the initial `migrations/000001_initial_schema.up.sql` directly to the Postgres container, as the `golang-migrate` CLI was not installed to use the `make migrate` target.

### How to Test This
```bash
# Run API server
make run-api

# Create a job
curl -s -X POST http://localhost:8080/api/v1/jobs -H "Content-Type: application/json" -d '{"name":"test-job","image":"alpine:latest","env_vars":{"foo":"bar"}}'

# List jobs
curl -s http://localhost:8080/api/v1/jobs
```

### Next Steps
Step 7: Build K8s client wrapper (create job, watch status, get pod name)

---

## Session 005 — Phase 2: Step 7: K8s Client Wrapper
**Date:** 2026-05-04
**Status:** Complete

### What Was Built
- Added `k8s.io/client-go` dependency for Kubernetes cluster interaction.
- Created `internal/k8s/client.go` mapping standard client-go functionality into a simpler interface (`CreateJob`, `WatchJobStatus`, `GetPodName`, `GetPodExitCode`).

### Decisions Made
- `WatchJobStatus` utilizes standard `wait.PollUntilContextCancel` (polling) instead of complex list-watch/informers for simplicity in MVP. This makes the controller loops extremely predictable and prevents needing to store informer caches.
- Using `rest.InClusterConfig()` with a fallback to `~/.kube/config` allows the automation platform to run both locally using `kind` and seamlessly deployed on EKS.

### What Changed From Plan
- None.

### How to Test This
```bash
# Verify the build passes cleanly
go build ./internal/k8s
```

### Next Steps
Step 8: Build Controller — queue consumer + K8s Job creation + status watching

---

## Session 006 — Phase 2: Step 8: Build Controller
**Date:** 2026-05-04
**Status:** Complete

### What Was Built
- **`internal/queue/redis.go`** — Extended with two new queue operations:
  - `Push(ctx, runID)` — Uses `RPUSH` to enqueue a run ID at the tail of the list.
  - `Pop(ctx, timeout)` — Uses `BLPOP` to block and dequeue from the head.
  - Added the `JobQueueKey` constant (`automation:jobs:pending`) to keep the key consistent across the entire platform.
- **`internal/db/run_repository.go`** — Created the full Run persistence layer:
  - `Create`, `GetByID`, `ListByJobID`, `UpdateStatus`, `MarkRunning`, `HasActiveRun`
  - `MarkRunning` stamps `started_at` when the job is picked up by the controller.
  - `HasActiveRun` prevents duplicate concurrent runs for the same Job.
- **`internal/controller/controller.go`** — Core Controller with blocking consumer loop:
  - `Start(ctx)` runs an infinite loop calling `queue.Pop` with a 5s timeout, then re-checks `ctx.Done()` for graceful shutdown.
  - `processRun(ctx, runID)` orchestrates the full lifecycle: fetch run → fetch job → mark running → build K8s Job spec → create K8s Job → watch until terminal state → get pod name + exit code → persist final status.
  - `parseEnvVars` safely converts JSONB `env_vars` to a `[]corev1.EnvVar` slice for the K8s container spec.
  - `markFailed` is a best-effort helper called on any mid-flight error to always leave the run in a terminal state in Postgres.
- **`cmd/controller/main.go`** — Entrypoint with graceful shutdown via `signal.NotifyContext`, env-based config for DB URL, Redis URL, and K8s namespace.

### Decisions Made
- **BLPOP over polling:** `BLPOP` blocks at the Redis server level and returns the moment a job arrives, consuming no CPU in idle periods. The 5-second timeout (rather than 0/infinite) is intentional — it allows the goroutine to re-check `ctx.Done()` on every iteration, giving clean, predictable shutdown without needing a separate signal channel.
- **`BackoffLimit: 0` on K8s Jobs:** A failed pod should not be retried by Kubernetes. The Controller owns retry/failure logic at the platform level. Kubernetes retrying silently would break our run status model and confuse failure reports.
- **`TTLSecondsAfterFinished: 60`:** Ensures K8s cleans up Job resources automatically even if the Controller crashes before the cleanup step, preventing orphaned K8s objects accumulating in the cluster.
- **`RestartPolicy: Never`:** Combined with `BackoffLimit: 0`, this guarantees each run maps to exactly one pod — making `GetPodName` reliable.
- **Dependency injection via `New()`:** All dependencies (RunRepo, JobRepo, Queue, K8sClient, namespace) are injected at construction, not fetched globally. This keeps `controller.go` fully testable in isolation.
- **`getenv` fallback helper in `cmd/controller/main.go`:** Provides sensible local defaults while remaining 12-factor compliant when deployed via Helm.

### What Changed From Plan
- Added `MarkRunning` to `RunRepository` as an explicit method (vs. calling `UpdateStatus` with `running`) to keep the intent at call sites clear.

### How to Test This
```bash
# Verify builds clean
go build ./internal/controller/...
go build ./cmd/controller/...

# To test end-to-end (requires K8s context + docker-compose running):
docker-compose up -d
make run-api          # terminal 1
make run-controller   # terminal 2

# Create a job
curl -s -X POST http://localhost:8080/api/v1/jobs \
  -H "Content-Type: application/json" \
  -d '{"name":"smoke-test","image":"alpine:latest","env_vars":{"MSG":"hello"}}'
```


### Next Steps
Step 9: Build Scheduler — wire `POST /api/v1/jobs/:id/run` to push a Run ID into the Redis queue

---

## Session 007 — Phase 2: Steps 9 & 10: Scheduler + Manual Trigger
**Date:** 2026-05-04
**Status:** Complete

### What Was Built
- **`internal/scheduler/scheduler.go`** — `Scheduler` service that owns the entire trigger lifecycle:
  - `TriggerRun(ctx, jobID, triggeredBy)` — validates job exists → guards against concurrent active runs → creates a `pending` Run in Postgres → pushes Run ID to Redis queue.
  - Sentinel errors `ErrJobNotFound` and `ErrRunAlreadyActive` let the HTTP handler return correct status codes (404, 409) without embedding HTTP logic in the service layer.
- **`internal/api/run_handlers.go`** — `RunHandler.TriggerRun` handles `POST /api/v1/jobs/{id}/run`:
  - Calls `scheduler.TriggerRun` and maps sentinel errors to 404/409/500.
  - Returns `202 Accepted` (not 200) with `{ run_id, status, message }`.
- **`internal/api/routes.go`** — Updated `NewRouter` signature to accept `*queue.Client` alongside `*pgxpool.Pool`:
  - Wires `RunHandler` into `POST /api/v1/jobs/{id}/run` (previously a stub).
  - Also promoted `/api/v1/health` from stub to a real `{"status":"ok"}` response.
- **`cmd/api/main.go`** — Connects to Redis on startup and passes the queue client into `NewRouter`.

### Decisions Made
- **Scheduler as a service, not a cron daemon:** Per the role.md, cron is post-MVP. The `Scheduler` struct is a service layer object right now — it handles manual triggers only. When cron comes later, a separate goroutine will call `TriggerRun` on schedule. The interface stays identical.
- **Sentinel errors over HTTP status codes in service layer:** The `Scheduler` returns typed errors (`ErrJobNotFound`, `ErrRunAlreadyActive`), not HTTP status codes. This is the clean separation mandated by the role — handlers translate errors, services don't know about HTTP.
- **202 Accepted:** The trigger endpoint returns 202, not 200. The run is queued but not yet started. Returning 200 would imply the work is done; 202 is the correct HTTP semantic for "accepted for async processing."
- **`HasActiveRun` guard:** Prevents two runs of the same job being in-flight simultaneously, which would be undefined behavior at the K8s Job naming level and produce ambiguous failure reports.

### What Changed From Plan
- Steps 9 and 10 were combined into one session. The Scheduler in `role.md` is listed as a separate process, but the manual trigger path lives naturally in the API service layer — there is no need for a separate `cmd/scheduler` process for MVP manual-only triggering. A cron Scheduler will be its own process in Phase 5.

### How to Test This
```bash
# Smoke test — 202 queued
curl -s -X POST http://localhost:8080/api/v1/jobs/<JOB_ID>/run
# → {"message":"job queued","run_id":"...","status":"pending"}

# Conflict guard — 409
curl -s -X POST http://localhost:8080/api/v1/jobs/<JOB_ID>/run
# → job already has an active run

# Not found — 404
curl -s -X POST http://localhost:8080/api/v1/jobs/00000000-0000-0000-0000-000000000000/run
# → job not found

# Health
curl -s http://localhost:8080/api/v1/health
# → {"status":"ok"}
```

### Next Steps
Phase 2 is now complete. Next: Phase 3 — Observability:
- Step 11: Build Log Streamer (tail pod logs → store in DB on completion)
- Step 12: Add WebSocket endpoint for live log streaming
- Step 13: Implement failure analysis (stderr + exit code → failure report)
- Step 14: Two-level failure report (technical + plain english)

---

## Session 008 — Phase 3: Observability (Logs & Failure Analysis)
**Date:** 2026-05-04
**Status:** Complete

### What Was Built
- **K8s Client:** Added `GetPodLogs` using `corev1.PodLogOptions{Follow: true}` to tail logs dynamically.
- **Queue Layer:** Added Redis PubSub helpers: `PublishLog` and `SubscribeLogs` to broadcast logs cross-process.
- **Observability DB Layer:** Created `internal/models/observability.go` alongside `LogRepository` and `FailureRepository` for persistent `run_logs` and `failure_reports`.
- **Controller Log Streaming:** The Controller now spawns `tailAndPublishLogs` to stream K8s pod logs line-by-line into Redis PubSub while simultaneously appending them to an in-memory buffer. Once the job completes, it saves the full buffer to Postgres.
- **Failure Analyzer:** `internal/analyzer/analyzer.go` implements the MVP heuristic engine. If a pod exits with `code != 0`, it searches the logs for standard crash patterns (e.g., Python tracebacks) and generates a two-level report (Technical Summary + Plain English Summary).
- **Log API Handlers:** `internal/api/log_handlers.go` exposes `GET /api/v1/runs/{id}` (fetches run and joins failure report), `GET /api/v1/runs/{id}/logs` (fetches historical logs), and `GET /api/v1/runs/{id}/logs/stream` (upgrades to WebSocket, subscribes to Redis, and pushes live logs).
- **Router:** Wired up the `logHandler` in `internal/api/routes.go`.

### Decisions Made
- **Redis Pub/Sub:** As discussed, we used Redis Pub/Sub instead of having the API Server talk to K8s directly. This prevents connection overload on the K8s API, requires zero new infrastructure (since we already have Redis), and maintains strict security boundaries (API Server has zero K8s privileges).
- **gorilla/websocket:** Used the industry standard `gorilla/websocket` over the native net/http for robust WebSocket upgrade handling.
- **Heuristic Analyzer:** For the MVP, a regex/string-matching heuristic engine is used instead of an LLM call to generate the Plain English summaries. It detects tracebacks and formats them into a clean string. This keeps the platform fast, cheap, and entirely self-hosted without external API dependencies.

### What Changed From Plan
- Grouped Steps 11 through 14 into a single, cohesive delivery session since log streaming, DB persistence, and failure analysis are tightly coupled lifecycle events on the Controller side.

### How to Test This (Real-time Core Engine & Logging)

Ensure your API server (Terminal 1) and Controller (Terminal 2) are running, and your `~/.kube/config` points to your EKS cluster.

**Prerequisite:** To test real-time WebSockets from the terminal, install `wscat` and `jq`:
```bash
npm install -g wscat
sudo apt-get install jq -y  # (if you don't have jq for JSON parsing)
```

#### Scenario 1: A Successful Job
1. **Create the Job:** (Alpine simply prints its environment and exits `0`)
```bash
export SUCCESS_JOB_ID=$(curl -s -X POST http://localhost:8080/api/v1/jobs \
  -H "Content-Type: application/json" \
  -d '{"name":"success-test","image":"alpine:latest","env_vars":{"MESSAGE":"I am a successful job"}}' | grep -o '"id":"[^"]*' | cut -d'"' -f4)
echo "Job ID: $SUCCESS_JOB_ID"
```

2. **Trigger the Run:**
```bash
export RUN_ID=$(curl -s -X POST http://localhost:8080/api/v1/jobs/$SUCCESS_JOB_ID/run | grep -o '"run_id":"[^"]*' | cut -d'"' -f4)
echo "Run ID: $RUN_ID"
```

3. **Stream the Logs Live:** *(Run this immediately!)*
```bash
wscat -c ws://localhost:8080/api/v1/runs/$RUN_ID/logs/stream
```
*You will see the live logs stream and end with `--- Run Completed ---`.*

4. **Verify Database Final State:**
```bash
curl -s http://localhost:8080/api/v1/runs/$RUN_ID | jq
```
*You will see `status: "succeeded"` and `failure_report: null`.*

#### Scenario 2: A Failed Job (To trigger the Analyzer)
We will use the `postgres:alpine` image. If you run it without providing a `POSTGRES_PASSWORD` env var, its entrypoint script throws a fatal error and cleanly exits with code `1`, generating logs for our analyzer to catch!

1. **Create the Crashing Job:**
```bash
export FAIL_JOB_ID=$(curl -s -X POST http://localhost:8080/api/v1/jobs \
  -H "Content-Type: application/json" \
  -d '{"name":"fail-test","image":"postgres:alpine","env_vars":{}}' | grep -o '"id":"[^"]*' | cut -d'"' -f4)
echo "Failed Job ID: $FAIL_JOB_ID"
```

2. **Trigger the Run:**
```bash
export RUN_ID=$(curl -s -X POST http://localhost:8080/api/v1/jobs/$FAIL_JOB_ID/run | grep -o '"run_id":"[^"]*' | cut -d'"' -f4)
echo "Failed Run ID: $RUN_ID"
```

3. **Stream the Logs Live:**
```bash
wscat -c ws://localhost:8080/api/v1/runs/$RUN_ID/logs/stream
```
*You will see the Postgres fatal error stream in real time.*

4. **Verify the Failure Report:**
```bash
curl -s http://localhost:8080/api/v1/runs/$RUN_ID | jq
```
*You will see `status: "failed"`, and the `failure_report` object will be populated with a `plain_summary` and `technical_summary` explaining the crash based on the logs!*

### Next Steps
Phase 3 is now complete. Next: Phase 4 — UI:
1. Build React app skeleton with routing
2. Jobs list page
3. Job detail + run trigger
4. Run view with live log streaming (WebSocket)
5. Failure report view (two-level)

---

## Session 009 — Phase 4: UI (React Dashboard)
**Date:** 2026-05-04
**Status:** Complete

### What Was Built
- **React Skeleton & Proxy:** Initialized a new Vite React-TS project in the `/ui` folder. Configured `vite.config.ts` to seamlessly proxy `/api` traffic to `http://localhost:8080`, eliminating CORS issues during development.
- **Premium Design System:** Fully replaced `index.css` with a custom vanilla CSS design system featuring dark mode, glassmorphism panels, vibrant gradients, and animated elements like the live WebSocket indicator.
- **Routing:** Set up `react-router-dom` in `App.tsx` to handle navigation between the Jobs List, Job Details, and Run Details.
- **Jobs Dashboard (`JobsList.tsx`):** A clean landing page that fetches and displays all available Kubernetes jobs dynamically from the Go API.
- **Job Detail (`JobDetail.tsx`):** Displays job configurations, a history of past runs, and features a "Trigger Run" button that creates a new run via the backend and automatically navigates the user to the live run view.
- **Run Engine UI (`RunDetail.tsx`):** The hero view. Connects to the Go backend WebSockets and renders the `LiveLogs.tsx` component (a custom terminal UI) which streams Kubernetes pod logs in real time.
- **Failure Analysis UI (`FailureReport.tsx`):** An expandable, red-tinted alert box that elegantly displays the Plain English failure summary and hides the technical stack trace inside a toggleable accordion.

### Decisions Made
- **Vite Proxy:** Leveraged Vite's built-in server proxying. This allows the UI and API to run on different ports during development without requiring the Go API to loosen its security policies (CORS).
- **Vanilla CSS over Tailwind:** As requested by the project constraints, I avoided Tailwind and hand-crafted a vibrant, highly readable CSS file ensuring absolute control over micro-animations and layout.

### How to Test This
1. Start your API Server and Controller from the root directory:
   ```bash
   go run cmd/api/main.go &
   go run cmd/controller/main.go &
   ```
2. Start the Vite Frontend from the `ui` directory:
   ```bash
   cd ui && npm run dev
   ```
3. Open the displayed local URL (usually `http://localhost:5173`) in your browser.
4. Click into one of the jobs you created in Phase 3.
5. Click **Trigger Run**. Watch the frontend instantly jump to the Run view and stream the pod logs live from your EKS cluster!

### Next Steps
Phase 4 is complete. Next: Phase 5 — Helm + Config:
1. Make credentials backend pluggable via config
2. Make image registry pluggable via config
3. Write Helm chart

---

## Session 010 — Phase 4: UI (React Dashboard Refinements)
**Date:** 2026-05-04
**Status:** Complete

### What Was Built
- **API Call Robustness:** Refactored all API fetch calls across `JobsList.tsx`, `JobDetail.tsx`, and `RunDetail.tsx`.
- **Crash Prevention:** Implemented proper data validation (e.g., `Array.isArray(data)`) to ensure that if the API returns unexpected structures or HTTP errors, React handles it gracefully.
- **State Fixes:** Resolved an issue where returning to the dashboard via the navbar would cause a blank screen because React was crashing on `null` data mapping when trying to render the job lists. Now it accurately falls back to an empty state or handles the error cleanly without requiring a hard refresh.

### Next Steps
Phase 4 is fully polished and stable. Next: Phase 5 — Helm + Config:
1. Make credentials backend pluggable via config
2. Make image registry pluggable via config
3. Write Helm chart

---

## Session 011 — Phase 4.2: UI Expansion (Job CRUD Operations)
**Date:** 2026-05-04
**Status:** Complete

### What Was Built
- **`JobForm.tsx` Component:** Created a highly reusable React component that powers both the creation and editing of Jobs.
- **Dynamic Env Var Builder:** Instead of requiring users to input raw JSON for environment variables, built a sleek, dynamic Key-Value builder where users can easily add/remove variables.
- **Create Job Page (`/jobs/new`):** Added a "Create New Job" button to the Dashboard that links to a new page to submit POST requests to `/api/v1/jobs`. Once successful, it instantly redirects to the new Job Detail page.
- **Edit Job Page (`/jobs/:id/edit`):** Added an "Edit Job" button to the Job Detail page. It auto-fills the `JobForm` with existing data and sends a PUT request to update the job.
- **Delete Functionality:** Added a danger-styled "Delete Job" button to the Job Detail page. It prompts for confirmation, hits the DELETE endpoint, and redirects back to the Dashboard.
- **Full Backend Parity:** The UI now perfectly mirrors the Go backend routing (`POST`, `GET`, `PUT`, `DELETE /api/v1/jobs`).

### How to Test This
You no longer need `curl`! You can do the complete Session 008 test straight from the browser:
1. Click **Create New Job** on the UI dashboard.
2. Enter Name: `ui-fail-test`, Image: `postgres:alpine`. Leave Env Vars empty.
3. Click **Create Job**.
4. You will be redirected to the Job Detail view. Click **Trigger Run**.
5. The UI will jump to the live Run View. Watch the logs stream and verify that the Failure Report UI renders automatically when the `postgres` pod crashes.

### Next Steps
Phase 4 is completely locked in. Next: Phase 5 — Helm + Config:
1. Make credentials backend pluggable via config
2. Make image registry pluggable via config
3. Write Helm chart
