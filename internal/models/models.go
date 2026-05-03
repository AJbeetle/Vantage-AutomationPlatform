package models

import (
	"encoding/json"
	"time"
)

type Job struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Image       string          `json:"image"`
	Credentials json.RawMessage `json:"credentials,omitempty"`
	EnvVars     json.RawMessage `json:"env_vars,omitempty"`
	Schedule    *string         `json:"schedule,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type Run struct {
	ID          string     `json:"id"`
	JobID       string     `json:"job_id"`
	Status      string     `json:"status"`
	TriggeredBy string     `json:"triggered_by"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	FinishedAt  *time.Time `json:"finished_at,omitempty"`
	ExitCode    *int       `json:"exit_code,omitempty"`
	PodName     *string    `json:"pod_name,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}
