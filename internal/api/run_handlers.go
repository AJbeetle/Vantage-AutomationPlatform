package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"automation-platform/internal/scheduler"
)

type RunHandler struct {
	sched *scheduler.Scheduler
}

func NewRunHandler(sched *scheduler.Scheduler) *RunHandler {
	return &RunHandler{sched: sched}
}

// TriggerRun handles POST /api/v1/jobs/{id}/run
func (h *RunHandler) TriggerRun(w http.ResponseWriter, r *http.Request) {
	jobID := r.PathValue("id")

	run, err := h.sched.TriggerRun(r.Context(), jobID, "manual")
	if err != nil {
		switch {
		case errors.Is(err, scheduler.ErrJobNotFound):
			http.Error(w, "job not found", http.StatusNotFound)
		case errors.Is(err, scheduler.ErrRunAlreadyActive):
			http.Error(w, "job already has an active run", http.StatusConflict)
		default:
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted) // 202 — queued but not yet running
	json.NewEncoder(w).Encode(map[string]string{
		"run_id":  run.ID,
		"status":  run.Status,
		"message": "job queued",
	})
}
