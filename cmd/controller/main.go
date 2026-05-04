package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"automation-platform/internal/controller"
	"automation-platform/internal/db"
	k8sclient "automation-platform/internal/k8s"
	"automation-platform/internal/queue"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	dbURL := getenv("DATABASE_URL", "postgres://postgres:password@localhost:5432/automation?sslmode=disable")
	redisURL := getenv("REDIS_URL", "redis://localhost:6379")
	namespace := getenv("K8S_NAMESPACE", "default")

	pool, err := db.Connect(ctx, dbURL)
	if err != nil {
		log.Fatalf("Controller: failed to connect to database: %v", err)
	}
	defer pool.Close()

	redisClient, err := queue.Connect(ctx, redisURL)
	if err != nil {
		log.Fatalf("Controller: failed to connect to Redis: %v", err)
	}

	k8sClient, err := k8sclient.NewClient()
	if err != nil {
		log.Fatalf("Controller: failed to create K8s client: %v", err)
	}

	runRepo := db.NewRunRepository(pool)
	jobRepo := db.NewJobRepository(pool)
	logRepo := db.NewLogRepository(pool)
	failureRepo := db.NewFailureRepository(pool)

	c := controller.New(runRepo, jobRepo, logRepo, failureRepo, redisClient, k8sClient, namespace)
	c.Start(ctx)

	log.Println("Controller: shut down gracefully")
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
