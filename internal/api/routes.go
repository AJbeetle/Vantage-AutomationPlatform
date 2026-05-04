package api

import (
	"encoding/json"
	"net/http"

	"automation-platform/internal/db"
	"automation-platform/internal/queue"
	"automation-platform/internal/scheduler"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewRouter(pool *pgxpool.Pool, q *queue.Client) *http.ServeMux {
	mux := http.NewServeMux()

	jobRepo := db.NewJobRepository(pool)
	runRepo := db.NewRunRepository(pool)
	logRepo := db.NewLogRepository(pool)
	failureRepo := db.NewFailureRepository(pool)

	jobHandler := NewJobHandler(jobRepo)
	runHandler := NewRunHandler(scheduler.New(jobRepo, runRepo, q))
	logHandler := NewLogHandler(runRepo, logRepo, failureRepo, q)

	// Job CRUD
	mux.HandleFunc("POST /api/v1/jobs", jobHandler.Create)
	mux.HandleFunc("GET /api/v1/jobs", jobHandler.List)
	mux.HandleFunc("GET /api/v1/jobs/{id}", jobHandler.Get)
	mux.HandleFunc("PUT /api/v1/jobs/{id}", jobHandler.Update)
	mux.HandleFunc("DELETE /api/v1/jobs/{id}", jobHandler.Delete)

	// Manual trigger — now live
	mux.HandleFunc("POST /api/v1/jobs/{id}/run", runHandler.TriggerRun)

	// Run detail + Logs (Phase 3)
	mux.HandleFunc("GET /api/v1/runs", logHandler.ListRuns)
	mux.HandleFunc("GET /api/v1/runs/{id}", logHandler.GetRun)
	mux.HandleFunc("GET /api/v1/runs/{id}/logs", logHandler.GetLogs)
	mux.HandleFunc("GET /api/v1/runs/{id}/logs/stream", logHandler.StreamLogs)

	// Config — stubs (Phase 5)
	mux.HandleFunc("POST /api/v1/config/registry", notImplementedHandler)
	mux.HandleFunc("POST /api/v1/config/credentials", notImplementedHandler)

	// Health
	mux.HandleFunc("GET /api/v1/health", healthHandler)

	return mux
}

func notImplementedHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "not implemented"})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
