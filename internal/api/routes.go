package api

import (
	"encoding/json"
	"net/http"
)

func NewRouter() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/v1/jobs", notImplementedHandler)
	mux.HandleFunc("GET /api/v1/jobs", notImplementedHandler)
	mux.HandleFunc("GET /api/v1/jobs/{id}", notImplementedHandler)
	mux.HandleFunc("PUT /api/v1/jobs/{id}", notImplementedHandler)
	mux.HandleFunc("DELETE /api/v1/jobs/{id}", notImplementedHandler)
	mux.HandleFunc("POST /api/v1/jobs/{id}/run", notImplementedHandler)

	mux.HandleFunc("GET /api/v1/runs", notImplementedHandler)
	mux.HandleFunc("GET /api/v1/runs/{id}", notImplementedHandler)
	mux.HandleFunc("GET /api/v1/runs/{id}/logs", notImplementedHandler)
	mux.HandleFunc("GET /api/v1/runs/{id}/logs/stream", notImplementedHandler)

	mux.HandleFunc("POST /api/v1/config/registry", notImplementedHandler)
	mux.HandleFunc("POST /api/v1/config/credentials", notImplementedHandler)
	mux.HandleFunc("GET /api/v1/health", notImplementedHandler)

	return mux
}

func notImplementedHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "not implemented"})
}
