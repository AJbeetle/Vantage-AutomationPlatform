package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"automation-platform/internal/db"
	k8sclient "automation-platform/internal/k8s"
	"automation-platform/internal/queue"
)

// Controller consumes run IDs from the Redis queue and drives them
// through the full K8s Job lifecycle, persisting state into Postgres.
type Controller struct {
	runRepo   *db.RunRepository
	jobRepo   *db.JobRepository
	queue     *queue.Client
	k8s       *k8sclient.Client
	namespace string
}

func New(
	runRepo *db.RunRepository,
	jobRepo *db.JobRepository,
	q *queue.Client,
	k8s *k8sclient.Client,
	namespace string,
) *Controller {
	return &Controller{
		runRepo:   runRepo,
		jobRepo:   jobRepo,
		queue:     q,
		k8s:       k8s,
		namespace: namespace,
	}
}

// Start begins the blocking consumer loop. Runs until ctx is cancelled.
func (c *Controller) Start(ctx context.Context) {
	log.Println("Controller: starting queue consumer loop")

	for {
		select {
		case <-ctx.Done():
			log.Println("Controller: shutdown signal received, stopping")
			return
		default:
		}

		// Block for up to 5s waiting for a run ID — then re-check ctx
		runID, err := c.queue.Pop(ctx, 5*time.Second)
		if err != nil {
			// Context cancelled mid-pop is expected on shutdown
			if ctx.Err() != nil {
				return
			}
			log.Printf("Controller: queue pop error: %v", err)
			continue
		}
		if runID == "" {
			// Timeout expired, nothing in queue — loop back
			continue
		}

		log.Printf("Controller: processing run %s", runID)
		if err := c.processRun(ctx, runID); err != nil {
			log.Printf("Controller: error processing run %s: %v", runID, err)
		}
	}
}

// processRun orchestrates the full lifecycle for a single run.
func (c *Controller) processRun(ctx context.Context, runID string) error {
	// 1. Fetch run from DB
	run, err := c.runRepo.GetByID(ctx, runID)
	if err != nil {
		return fmt.Errorf("fetching run: %w", err)
	}
	if run == nil {
		return fmt.Errorf("run %s not found", runID)
	}

	// 2. Fetch job definition
	job, err := c.jobRepo.GetByID(ctx, run.JobID)
	if err != nil {
		return fmt.Errorf("fetching job: %w", err)
	}
	if job == nil {
		return fmt.Errorf("job %s not found for run %s", run.JobID, runID)
	}

	// 3. Mark run as running
	if err := c.runRepo.MarkRunning(ctx, runID); err != nil {
		return fmt.Errorf("marking run as running: %w", err)
	}

	// 4. Build K8s Job spec
	k8sJobName := fmt.Sprintf("ap-%s-%s", job.ID[:8], runID[:8])
	envVars, err := parseEnvVars(job.EnvVars)
	if err != nil {
		return fmt.Errorf("parsing env vars: %w", err)
	}

	ttl := int32(60)
	backoff := int32(0)
	k8sJob := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      k8sJobName,
			Namespace: c.namespace,
			Labels: map[string]string{
				"automation-platform/job-id": job.ID,
				"automation-platform/run-id": runID,
			},
		},
		Spec: batchv1.JobSpec{
			TTLSecondsAfterFinished: &ttl,
			BackoffLimit:            &backoff,
			Template: corev1.PodTemplateSpec{
				Spec: corev1.PodSpec{
					RestartPolicy: corev1.RestartPolicyNever,
					Containers: []corev1.Container{
						{
							Name:  "automation-job",
							Image: job.Image,
							Env:   envVars,
						},
					},
				},
			},
		},
	}

	// 5. Create K8s Job
	if _, err := c.k8s.CreateJob(ctx, c.namespace, k8sJob); err != nil {
		c.markFailed(ctx, runID, -1, "")
		return fmt.Errorf("creating k8s job: %w", err)
	}
	log.Printf("Controller: K8s Job %s created for run %s", k8sJobName, runID)

	// 6. Watch until terminal state
	failed, err := c.k8s.WatchJobStatus(ctx, c.namespace, k8sJobName)
	if err != nil {
		c.markFailed(ctx, runID, -1, "")
		return fmt.Errorf("watching job status: %w", err)
	}

	// 7. Get pod name + exit code
	podName, _ := c.k8s.GetPodName(ctx, c.namespace, k8sJobName)
	exitCode := 0
	if podName != "" {
		exitCode, _ = c.k8s.GetPodExitCode(ctx, c.namespace, podName)
	}

	// 8. Persist final status
	now := time.Now()
	status := "succeeded"
	if failed {
		status = "failed"
	}
	if err := c.runRepo.UpdateStatus(ctx, runID, status, &exitCode, &podName, &now); err != nil {
		return fmt.Errorf("persisting final status: %w", err)
	}

	log.Printf("Controller: run %s completed with status=%s exit_code=%d", runID, status, exitCode)
	return nil
}

// markFailed is a best-effort helper to record failure in the DB.
func (c *Controller) markFailed(ctx context.Context, runID string, exitCode int, podName string) {
	now := time.Now()
	_ = c.runRepo.UpdateStatus(ctx, runID, "failed", &exitCode, &podName, &now)
}

// parseEnvVars converts the JSONB env_vars field into K8s EnvVar slice.
func parseEnvVars(raw json.RawMessage) ([]corev1.EnvVar, error) {
	if raw == nil {
		return nil, nil
	}
	var m map[string]string
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("unmarshalling env vars: %w", err)
	}
	var envVars []corev1.EnvVar
	for k, v := range m {
		envVars = append(envVars, corev1.EnvVar{Name: k, Value: v})
	}
	return envVars, nil
}
