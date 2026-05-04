package db

import (
	"context"
	"fmt"

	"automation-platform/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type FailureRepository struct {
	pool *pgxpool.Pool
}

func NewFailureRepository(pool *pgxpool.Pool) *FailureRepository {
	return &FailureRepository{pool: pool}
}

func (r *FailureRepository) SaveFailureReport(ctx context.Context, report *models.FailureReport) error {
	query := `
		INSERT INTO failure_reports (run_id, technical_summary, plain_summary, failed_at_line, error_type)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`
	err := r.pool.QueryRow(ctx, query,
		report.RunID, report.TechnicalSummary, report.PlainSummary, report.FailedAtLine, report.ErrorType,
	).Scan(&report.ID, &report.CreatedAt)

	if err != nil {
		return fmt.Errorf("saving failure report: %w", err)
	}
	return nil
}

func (r *FailureRepository) GetFailureReport(ctx context.Context, runID string) (*models.FailureReport, error) {
	query := `
		SELECT id, run_id, technical_summary, plain_summary, failed_at_line, error_type, created_at
		FROM failure_reports WHERE run_id = $1
	`
	report := &models.FailureReport{}
	err := r.pool.QueryRow(ctx, query, runID).Scan(
		&report.ID, &report.RunID, &report.TechnicalSummary, &report.PlainSummary,
		&report.FailedAtLine, &report.ErrorType, &report.CreatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("getting failure report: %w", err)
	}
	return report, nil
}
