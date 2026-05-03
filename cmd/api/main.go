package main

import (
	"log"
	"net/http"

	"automation-platform/internal/api"
)

func main() {
	mux := api.NewRouter()

	log.Println("API Server starting on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
