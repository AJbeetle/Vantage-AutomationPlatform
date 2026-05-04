# Automation Platform — Development Guide

This document explains the current state of the Automation Platform MVP, how the code flows, what is real versus what is stubbed, and how to execute actual tests against a Kubernetes cluster like EKS.

## 1. Project Completion Status

Based on the strict requirements in `.skills/role.md`, **Phase 1 (Foundation)** and **Phase 2 (Core Execution)** are **100% complete**.

### Completed Steps:
- **Phase 1:** Go module setup, Postgres schema defined, DB/Redis connection pooling, API skeleton.
- **Phase 2:**
  - **Step 6:** Real Job CRUD operations connected to Postgres.
  - **Step 7:** Real Kubernetes Client Wrapper using `k8s.io/client-go`.
  - **Step 8:** Controller loop that pops from Redis, launches K8s Jobs, watches them, and updates Postgres.
  - **Step 9:** Scheduler service that validates jobs, prevents concurrent runs, creates the Run in DB, and pushes to Redis.
  - **Step 10:** Wired the `POST /api/v1/jobs/:id/run` API endpoint to the Scheduler.

## 2. Code Flows: How It All Works

### Flow 1: Creating a Job (API Server)
1. User calls `POST /api/v1/jobs` with `name`, `image`, `env_vars`.
2. `internal/api/job_handlers.go` decodes the request.
3. `internal/db/job_repository.go` runs an `INSERT` into Postgres and returns the generated UUID.

### Flow 2: Triggering a Run (Scheduler & Queue)
1. User calls `POST /api/v1/jobs/<job-id>/run`.
2. `internal/api/run_handlers.go` calls `scheduler.TriggerRun`.
3. `internal/scheduler/scheduler.go`:
   - Checks Postgres to ensure the Job exists.
   - Checks Postgres to ensure there isn't already an active run (Conflict Guard).
   - Creates a new Run record in Postgres with status `pending`.
   - Pushes the Run ID into the Redis queue (`automation:jobs:pending`) via `internal/queue/redis.go`.
4. API returns `202 Accepted` to the user immediately.

### Flow 3: Executing the Run (Controller & Kubernetes)
1. `cmd/controller/main.go` is a separate background process. It runs `controller.Start(ctx)`.
2. The Controller blocks on `redis.BLPOP`, waiting for a Run ID.
3. Once a Run ID arrives, `controller.processRun` takes over:
   - Fetches the Run and Job from Postgres.
   - Updates the Run status to `running`.
   - Generates a **real** Kubernetes `batchv1.Job` specification.
   - Calls `k8sClient.CreateJob` which hits the Kubernetes API to launch the pod.
   - Blocks/polls using `k8sClient.WatchJobStatus` until the job completes.
   - Fetches the pod name and exit code.
   - Updates the Run in Postgres to `succeeded` or `failed`.

## 3. Dummy vs. Real K8s Jobs

**Are you creating K8s jobs yet?**
Yes. **The code is 100% real, there are no "dummy" K8s jobs.** 

In `internal/controller/controller.go`, we construct a real `batchv1.Job` struct and send it to the Kubernetes API using the official `client-go` library. 

**However**, during my smoke tests so far, I only ran the API server to test the queueing mechanism. I did not run the Controller alongside it, because the Controller requires a real Kubernetes cluster to connect to. If I had run the Controller, it would have attempted to spawn a real Pod.

**What is actually "Dummy" right now?**
The only "dummy" (stubbed) parts of the code are the routes reserved for **Phase 3** and **Phase 5**:
- `GET /api/v1/runs` (returns `{"status":"not implemented"}`)
- `GET /api/v1/runs/:id`
- `GET /api/v1/runs/:id/logs`
- `GET /api/v1/runs/:id/logs/stream`
- `POST /api/v1/config/*`

## 4. How to Test on Actual Kubernetes (EKS)

The Kubernetes Client (`internal/k8s/client.go`) is written to automatically use `rest.InClusterConfig()` if deployed inside the cluster, or fallback to your local `~/.kube/config` if run from your machine.

To test this on your EKS cluster *right now*, follow these steps:

1. **Authenticate with EKS:**
   Ensure your local terminal is authenticated with your EKS cluster:
   ```bash
   aws eks update-kubeconfig --region <region> --name <cluster-name>
   kubectl get nodes # Verify connection
   ```

2. **Start Infrastructure:**
   ```bash
   docker-compose up -d # Starts local Postgres and Redis
   ```

3. **Start the API Server (Terminal 1):**
   ```bash
   go run cmd/api/main.go
   ```

4. **Start the Controller (Terminal 2):**
   *Because your `~/.kube/config` points to EKS, the Controller will use it!*
   ```bash
   go run cmd/controller/main.go
   ```

5. **Trigger a Run (Terminal 3):**
   ```bash
   # 1. Create a job
   curl -s -X POST http://localhost:8080/api/v1/jobs -H "Content-Type: application/json" -d '{"name":"eks-test","image":"alpine:latest","env_vars":{"MESSAGE":"Hello from EKS!"}}'
   
   # Note the ID returned, e.g., "1234-5678"
   
   # 2. Trigger the job
   curl -s -X POST http://localhost:8080/api/v1/jobs/1234-5678/run
   ```

6. **Watch the Magic:**
   - Look at Terminal 2 (Controller): You will see logs saying it popped the queue, created K8s Job `ap-...`, and is waiting for it to finish.
   - Run `kubectl get jobs` and `kubectl get pods`. You will see the job actually running on your EKS cluster!
   - Once it finishes, the Controller will update Postgres with the final status and exit code.

---

## 5. End-to-End Test Commands (Copy & Paste)

If you have your API Server running (e.g., `make run-api` or `go run cmd/api/main.go` on port 8080) and your Controller running in another terminal (`make run-controller` or `go run cmd/controller/main.go`), you can copy and paste the following commands to test the entire flow end-to-end:

**1. Create a Job in the API:**
```bash
# Creates a job and extracts the job ID using grep/awk (or just copy it manually)
export JOB_ID=$(curl -s -X POST http://localhost:8080/api/v1/jobs \
  -H "Content-Type: application/json" \
  -d '{"name":"eks-smoke-test","image":"alpine:latest","env_vars":{"MESSAGE":"Hello from EKS!"}}' | grep -o '"id":"[^"]*' | cut -d'"' -f4)

echo "Created Job ID: $JOB_ID"
```

**2. Trigger a Run for the Job:**
```bash
# This triggers the run, queuing it in Redis.
export RUN_ID=$(curl -s -X POST http://localhost:8080/api/v1/jobs/$JOB_ID/run | grep -o '"run_id":"[^"]*' | cut -d'"' -f4)

echo "Triggered Run ID: $RUN_ID"
```

**3. Check Kubernetes (if Controller is running):**
```bash
# Look for the job and pod created by the controller
kubectl get jobs -l automation-platform/job-id=$JOB_ID
kubectl get pods -l automation-platform/run-id=$RUN_ID
```

**4. Check Database for Final Status:**
```bash
# View the run status directly in the Postgres database
docker-compose exec postgres psql -U postgres -d automation -c "SELECT id, job_id, status, exit_code, pod_name FROM runs WHERE id = '$RUN_ID';"
```
