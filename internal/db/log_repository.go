package db

import (
	"context"
	"fmt"

	"automation-platform/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type LogRepository struct {
	pool *pgxpool.Pool
}

func NewLogRepository(pool *pgxpool.Pool) *LogRepository {
	return &LogRepository{pool: pool}
}

func (r *LogRepository) SaveLog(ctx context.Context, runID string, content string) error {
	query := `
		INSERT INTO run_logs (run_id, content)
		VALUES ($1, $2)
	`
	_, err := r.pool.Exec(ctx, query, runID, content)
	if err != nil {
		return fmt.Errorf("saving run log: %w", err)
	}
	return nil
}

func (r *LogRepository) GetLog(ctx context.Context, runID string) (*models.RunLog, error) {
	query := `
		SELECT id, run_id, content, created_at
		FROM run_logs WHERE run_id = $1
	`
	log := &models.RunLog{}
	err := r.pool.QueryRow(ctx, query, runID).Scan(
		&log.ID, &log.RunID, &log.Content, &log.CreatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("getting run log: %w", err)
	}
	return log, nil
}
