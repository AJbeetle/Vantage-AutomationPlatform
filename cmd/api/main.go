package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"automation-platform/internal/api"
	"automation-platform/internal/db"
	"automation-platform/internal/queue"
)

func main() {
	ctx := context.Background()

	dbURL := getenv("DATABASE_URL", "postgres://postgres:password@localhost:5432/automation?sslmode=disable")
	redisURL := getenv("REDIS_URL", "redis://localhost:6379")

	pool, err := db.Connect(ctx, dbURL)
	if err != nil {
		log.Fatalf("API: failed to connect to database: %v", err)
	}
	defer pool.Close()

	redisClient, err := queue.Connect(ctx, redisURL)
	if err != nil {
		log.Fatalf("API: failed to connect to Redis: %v", err)
	}

	mux := api.NewRouter(pool, redisClient)

	log.Println("API Server starting on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
