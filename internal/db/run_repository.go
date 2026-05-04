package db

import (
	"context"
	"fmt"
	"time"

	"automation-platform/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RunRepository struct {
	pool *pgxpool.Pool
}

func NewRunRepository(pool *pgxpool.Pool) *RunRepository {
	return &RunRepository{pool: pool}
}

func (r *RunRepository) Create(ctx context.Context, run *models.Run) error {
	query := `
		INSERT INTO runs (job_id, status, triggered_by)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`
	err := r.pool.QueryRow(ctx, query, run.JobID, run.Status, run.TriggeredBy).
		Scan(&run.ID, &run.CreatedAt)
	if err != nil {
		return fmt.Errorf("run_repository.Create: %w", err)
	}
	return nil
}

func (r *RunRepository) GetByID(ctx context.Context, id string) (*models.Run, error) {
	query := `
		SELECT id, job_id, status, triggered_by, started_at, finished_at, exit_code, pod_name, created_at
		FROM runs WHERE id = $1
	`
	run := &models.Run{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&run.ID, &run.JobID, &run.Status, &run.TriggeredBy,
		&run.StartedAt, &run.FinishedAt, &run.ExitCode, &run.PodName, &run.CreatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("run_repository.GetByID: %w", err)
	}
	return run, nil
}

func (r *RunRepository) ListByJobID(ctx context.Context, jobID string) ([]*models.Run, error) {
	query := `
		SELECT id, job_id, status, triggered_by, started_at, finished_at, exit_code, pod_name, created_at
		FROM runs WHERE job_id = $1 ORDER BY created_at DESC
	`
	rows, err := r.pool.Query(ctx, query, jobID)
	if err != nil {
		return nil, fmt.Errorf("run_repository.ListByJobID: %w", err)
	}
	defer rows.Close()

	var runs []*models.Run
	for rows.Next() {
		run := &models.Run{}
		if err := rows.Scan(
			&run.ID, &run.JobID, &run.Status, &run.TriggeredBy,
			&run.StartedAt, &run.FinishedAt, &run.ExitCode, &run.PodName, &run.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("run_repository.ListByJobID scan: %w", err)
		}
		runs = append(runs, run)
	}
	return runs, nil
}

func (r *RunRepository) List(ctx context.Context) ([]*models.Run, error) {
	query := `
		SELECT id, job_id, status, triggered_by, started_at, finished_at, exit_code, pod_name, created_at
		FROM runs ORDER BY created_at DESC
	`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("run_repository.List: %w", err)
	}
	defer rows.Close()

	var runs []*models.Run
	for rows.Next() {
		run := &models.Run{}
		if err := rows.Scan(
			&run.ID, &run.JobID, &run.Status, &run.TriggeredBy,
			&run.StartedAt, &run.FinishedAt, &run.ExitCode, &run.PodName, &run.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("run_repository.List scan: %w", err)
		}
		runs = append(runs, run)
	}
	return runs, nil
}

func (r *RunRepository) UpdateStatus(ctx context.Context, id, status string, exitCode *int, podName *string, finishedAt *time.Time) error {
	query := `
		UPDATE runs
		SET status = $1, exit_code = $2, pod_name = $3, finished_at = $4
		WHERE id = $5
	`
	_, err := r.pool.Exec(ctx, query, status, exitCode, podName, finishedAt, id)
	if err != nil {
		return fmt.Errorf("run_repository.UpdateStatus: %w", err)
	}
	return nil
}

func (r *RunRepository) MarkRunning(ctx context.Context, id string) error {
	now := time.Now()
	query := `UPDATE runs SET status = 'running', started_at = $1 WHERE id = $2`
	_, err := r.pool.Exec(ctx, query, now, id)
	if err != nil {
		return fmt.Errorf("run_repository.MarkRunning: %w", err)
	}
	return nil
}

func (r *RunRepository) HasActiveRun(ctx context.Context, jobID string) (bool, error) {
	query := `SELECT COUNT(1) FROM runs WHERE job_id = $1 AND status IN ('pending', 'running')`
	var count int
	if err := r.pool.QueryRow(ctx, query, jobID).Scan(&count); err != nil {
		return false, fmt.Errorf("run_repository.HasActiveRun: %w", err)
	}
	return count > 0, nil
}
