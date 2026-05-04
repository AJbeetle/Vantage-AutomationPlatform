package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gorilla/websocket"

	"automation-platform/internal/db"
	"automation-platform/internal/models"
	"automation-platform/internal/queue"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // allow all for MVP
	},
}

type LogHandler struct {
	runRepo     *db.RunRepository
	logRepo     *db.LogRepository
	failureRepo *db.FailureRepository
	queue       *queue.Client
}

func NewLogHandler(rr *db.RunRepository, lr *db.LogRepository, fr *db.FailureRepository, q *queue.Client) *LogHandler {
	return &LogHandler{
		runRepo:     rr,
		logRepo:     lr,
		failureRepo: fr,
		queue:       q,
	}
}

// ListRuns handles GET /api/v1/runs
func (h *LogHandler) ListRuns(w http.ResponseWriter, r *http.Request) {
	runs, err := h.runRepo.List(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if runs == nil {
		runs = []*models.Run{}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(runs)
}

// GetRun handles GET /api/v1/runs/{id}
func (h *LogHandler) GetRun(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	run, err := h.runRepo.GetByID(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if run == nil {
		http.Error(w, "run not found", http.StatusNotFound)
		return
	}

	report, _ := h.failureRepo.GetFailureReport(r.Context(), id)

	resp := map[string]interface{}{
		"run":            run,
		"failure_report": report,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// GetLogs handles GET /api/v1/runs/{id}/logs
func (h *LogHandler) GetLogs(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	runLog, err := h.logRepo.GetLog(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if runLog == nil {
		http.Error(w, "logs not found (run might still be active)", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(runLog.Content))
}

// StreamLogs handles WebSocket GET /api/v1/runs/{id}/logs/stream
func (h *LogHandler) StreamLogs(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	
	// 1. Fetch run status
	run, err := h.runRepo.GetByID(r.Context(), id)
	if err != nil || run == nil {
		http.Error(w, "run not found", http.StatusNotFound)
		return
	}

	// 2. Upgrade to WebSocket
	c, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return // upgrader already handles HTTP error response
	}
	defer c.Close()

	// 3. If run is already completed, stream from Postgres and close
	if run.Status == "succeeded" || run.Status == "failed" {
		runLog, _ := h.logRepo.GetLog(r.Context(), id)
		if runLog != nil {
			lines := strings.Split(runLog.Content, "\n")
			for _, line := range lines {
				if line != "" {
					_ = c.WriteMessage(websocket.TextMessage, []byte(line))
				}
			}
		}
		c.WriteMessage(websocket.TextMessage, []byte("\n--- Run Completed ---"))
		return
	}

	// 4. If run is active, subscribe to Redis PubSub
	pubsub := h.queue.SubscribeLogs(r.Context(), id)
	defer pubsub.Close()

	ch := pubsub.Channel()

	for {
		select {
		case msg, ok := <-ch:
			if !ok {
				return // Channel closed
			}
			err := c.WriteMessage(websocket.TextMessage, []byte(msg.Payload))
			if err != nil {
				return // Client disconnected
			}
		case <-r.Context().Done():
			return // Request cancelled
		}
	}
}
