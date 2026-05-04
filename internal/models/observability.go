package models

import (
	"time"
)

type RunLog struct {
	ID        string    `json:"id"`
	RunID     string    `json:"run_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type FailureReport struct {
	ID               string    `json:"id"`
	RunID            string    `json:"run_id"`
	TechnicalSummary string    `json:"technical_summary"`
	PlainSummary     string    `json:"plain_summary"`
	FailedAtLine     *int      `json:"failed_at_line,omitempty"`
	ErrorType        *string   `json:"error_type,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}
