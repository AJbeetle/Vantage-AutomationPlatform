package db

import (
	"context"
	"fmt"
	"automation-platform/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type JobRepository struct {
	pool *pgxpool.Pool
}

func NewJobRepository(pool *pgxpool.Pool) *JobRepository {
	return &JobRepository{pool: pool}
}

func (r *JobRepository) Create(ctx context.Context, job *models.Job) error {
	query := `
		INSERT INTO jobs (name, image, credentials, env_vars, schedule)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`
	err := r.pool.QueryRow(ctx, query, job.Name, job.Image, job.Credentials, job.EnvVars, job.Schedule).
		Scan(&job.ID, &job.CreatedAt, &job.UpdatedAt)
	if err != nil {
		return fmt.Errorf("creating job: %w", err)
	}
	return nil
}

func (r *JobRepository) GetByID(ctx context.Context, id string) (*models.Job, error) {
	query := `
		SELECT id, name, image, credentials, env_vars, schedule, created_at, updated_at
		FROM jobs WHERE id = $1
	`
	job := &models.Job{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&job.ID, &job.Name, &job.Image, &job.Credentials, &job.EnvVars, &job.Schedule, &job.CreatedAt, &job.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil // Return nil, nil if not found
	}
	if err != nil {
		return nil, fmt.Errorf("getting job: %w", err)
	}
	return job, nil
}

func (r *JobRepository) List(ctx context.Context) ([]*models.Job, error) {
	query := `
		SELECT id, name, image, credentials, env_vars, schedule, created_at, updated_at
		FROM jobs ORDER BY created_at DESC
	`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("listing jobs: %w", err)
	}
	defer rows.Close()

	var jobs []*models.Job
	for rows.Next() {
		job := &models.Job{}
		err := rows.Scan(
			&job.ID, &job.Name, &job.Image, &job.Credentials, &job.EnvVars, &job.Schedule, &job.CreatedAt, &job.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning job: %w", err)
		}
		jobs = append(jobs, job)
	}
	return jobs, nil
}

func (r *JobRepository) Update(ctx context.Context, job *models.Job) error {
	query := `
		UPDATE jobs
		SET name = $1, image = $2, credentials = $3, env_vars = $4, schedule = $5, updated_at = now()
		WHERE id = $6
		RETURNING updated_at
	`
	err := r.pool.QueryRow(ctx, query, job.Name, job.Image, job.Credentials, job.EnvVars, job.Schedule, job.ID).
		Scan(&job.UpdatedAt)
	if err == pgx.ErrNoRows {
		return fmt.Errorf("job not found")
	}
	if err != nil {
		return fmt.Errorf("updating job: %w", err)
	}
	return nil
}

func (r *JobRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM jobs WHERE id = $1`
	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("deleting job: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("job not found")
	}
	return nil
}
