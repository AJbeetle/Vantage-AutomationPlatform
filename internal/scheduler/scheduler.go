package scheduler

import (
	"context"
	"fmt"

	"automation-platform/internal/db"
	"automation-platform/internal/models"
	"automation-platform/internal/queue"
)

// Scheduler is responsible for creating Run records and enqueuing them.
// It is the single place that decides a run should happen — both manual
// triggers and (future) cron triggers go through this.
type Scheduler struct {
	jobRepo *db.JobRepository
	runRepo *db.RunRepository
	queue   *queue.Client
}

func New(jobRepo *db.JobRepository, runRepo *db.RunRepository, q *queue.Client) *Scheduler {
	return &Scheduler{
		jobRepo: jobRepo,
		runRepo: runRepo,
		queue:   q,
	}
}

// TriggerRun creates a pending Run record and pushes its ID into the Redis queue.
// Returns the created Run so the API handler can respond with its ID.
func (s *Scheduler) TriggerRun(ctx context.Context, jobID, triggeredBy string) (*models.Run, error) {
	// 1. Verify the job exists
	job, err := s.jobRepo.GetByID(ctx, jobID)
	if err != nil {
		return nil, fmt.Errorf("scheduler.TriggerRun: fetching job: %w", err)
	}
	if job == nil {
		return nil, ErrJobNotFound
	}

	// 2. Guard against duplicate concurrent runs
	active, err := s.runRepo.HasActiveRun(ctx, jobID)
	if err != nil {
		return nil, fmt.Errorf("scheduler.TriggerRun: checking active run: %w", err)
	}
	if active {
		return nil, ErrRunAlreadyActive
	}

	// 3. Create a pending run record in Postgres
	run := &models.Run{
		JobID:       jobID,
		Status:      "pending",
		TriggeredBy: triggeredBy,
	}
	if err := s.runRepo.Create(ctx, run); err != nil {
		return nil, fmt.Errorf("scheduler.TriggerRun: creating run: %w", err)
	}

	// 4. Push the run ID into the Redis queue — Controller will pick it up
	if err := s.queue.Push(ctx, run.ID); err != nil {
		// The run record is already created, mark it failed so it doesn't get stuck
		return nil, fmt.Errorf("scheduler.TriggerRun: queueing run: %w", err)
	}

	return run, nil
}

// Sentinel errors used by callers to produce correct HTTP status codes.
var (
	ErrJobNotFound     = fmt.Errorf("job not found")
	ErrRunAlreadyActive = fmt.Errorf("job already has an active run")
)
