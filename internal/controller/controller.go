package controller

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/wait"

	"automation-platform/internal/analyzer"
	"automation-platform/internal/db"
	k8sclient "automation-platform/internal/k8s"
	"automation-platform/internal/queue"
)

// Controller consumes run IDs from the Redis queue and drives them
// through the full K8s Job lifecycle, persisting state into Postgres.
type Controller struct {
	runRepo     *db.RunRepository
	jobRepo     *db.JobRepository
	logRepo     *db.LogRepository
	failureRepo *db.FailureRepository
	queue       *queue.Client
	k8s         *k8sclient.Client
	namespace   string
}

func New(
	runRepo *db.RunRepository,
	jobRepo *db.JobRepository,
	logRepo *db.LogRepository,
	failureRepo *db.FailureRepository,
	q *queue.Client,
	k8s *k8sclient.Client,
	namespace string,
) *Controller {
	return &Controller{
		runRepo:     runRepo,
		jobRepo:     jobRepo,
		logRepo:     logRepo,
		failureRepo: failureRepo,
		queue:       q,
		k8s:         k8s,
		namespace:   namespace,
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

		// Block for up to 5s waiting for a run ID
		runID, err := c.queue.Pop(ctx, 5*time.Second)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("Controller: queue pop error: %v", err)
			continue
		}
		if runID == "" {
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
	run, err := c.runRepo.GetByID(ctx, runID)
	if err != nil {
		return fmt.Errorf("fetching run: %w", err)
	}
	if run == nil {
		return fmt.Errorf("run %s not found", runID)
	}

	job, err := c.jobRepo.GetByID(ctx, run.JobID)
	if err != nil {
		return fmt.Errorf("fetching job: %w", err)
	}
	if job == nil {
		return fmt.Errorf("job %s not found for run %s", run.JobID, runID)
	}

	if err := c.runRepo.MarkRunning(ctx, runID); err != nil {
		return fmt.Errorf("marking run as running: %w", err)
	}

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

	if _, err := c.k8s.CreateJob(ctx, c.namespace, k8sJob); err != nil {
		c.markFailed(ctx, runID, -1, "")
		return fmt.Errorf("creating k8s job: %w", err)
	}
	log.Printf("Controller: K8s Job %s created for run %s", k8sJobName, runID)

	// Block until we get a pod name so we can stream logs
	var podName string
	err = wait.PollUntilContextCancel(ctx, 1*time.Second, true, func(ctx context.Context) (bool, error) {
		name, _ := c.k8s.GetPodName(ctx, c.namespace, k8sJobName)
		if name != "" {
			podName = name
			return true, nil
		}
		// Also check if job failed immediately before pod creation
		failed, err := c.k8s.WatchJobStatus(ctx, c.namespace, k8sJobName)
		if err == nil && failed {
			return true, nil // stop polling
		}
		return false, nil
	})

	fullLogs := ""
	if podName != "" {
		fullLogs = c.tailAndPublishLogs(ctx, runID, podName)
	}

	// Watch until terminal state
	failed, err := c.k8s.WatchJobStatus(ctx, c.namespace, k8sJobName)
	if err != nil {
		c.markFailed(ctx, runID, -1, "")
		return fmt.Errorf("watching job status: %w", err)
	}

	exitCode := 0
	if podName != "" {
		exitCode, _ = c.k8s.GetPodExitCode(ctx, c.namespace, podName)
	}

	// Persist final status
	now := time.Now()
	status := "succeeded"
	if failed {
		status = "failed"
	}
	if err := c.runRepo.UpdateStatus(ctx, runID, status, &exitCode, &podName, &now); err != nil {
		return fmt.Errorf("persisting final status: %w", err)
	}

	// Persist logs
	if err := c.logRepo.SaveLog(ctx, runID, fullLogs); err != nil {
		log.Printf("Controller: error saving logs for run %s: %v", runID, err)
	}

	// Analyze failure if needed
	if failed || exitCode != 0 {
		report := analyzer.AnalyzeFailure(runID, fullLogs, exitCode)
		if err := c.failureRepo.SaveFailureReport(ctx, report); err != nil {
			log.Printf("Controller: error saving failure report for run %s: %v", runID, err)
		}
	}

	log.Printf("Controller: run %s completed with status=%s exit_code=%d", runID, status, exitCode)
	return nil
}

// tailAndPublishLogs reads logs from the pod line by line, publishes to Redis, and returns the full log string.
// It blocks until the log stream closes.
func (c *Controller) tailAndPublishLogs(ctx context.Context, runID, podName string) string {
	// Retry getting stream a few times as pod might be in Pending state
	var streamCtx context.Context
	var cancel context.CancelFunc
	streamCtx, cancel = context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var streamReader *bufio.Reader
	err := wait.PollUntilContextCancel(streamCtx, 2*time.Second, true, func(innerCtx context.Context) (bool, error) {
		rc, err := c.k8s.GetPodLogs(innerCtx, c.namespace, podName, true)
		if err == nil {
			streamReader = bufio.NewReader(rc)
			return true, nil
		}
		return false, nil
	})

	if err != nil || streamReader == nil {
		log.Printf("Controller: failed to attach log stream for pod %s: %v", podName, err)
		return ""
	}

	var sb strings.Builder
	for {
		line, err := streamReader.ReadString('\n')
		if line != "" {
			sb.WriteString(line)
			// Send to Redis Pub/Sub for live viewers
			_ = c.queue.PublishLog(ctx, runID, line)
		}
		if err != nil {
			break // EOF or stream closed
		}
	}

	return sb.String()
}

func (c *Controller) markFailed(ctx context.Context, runID string, exitCode int, podName string) {
	now := time.Now()
	_ = c.runRepo.UpdateStatus(ctx, runID, "failed", &exitCode, &podName, &now)
}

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
