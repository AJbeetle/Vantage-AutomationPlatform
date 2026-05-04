package k8s

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

type Client struct {
	clientset *kubernetes.Clientset
}

func NewClient() (*Client, error) {
	config, err := rest.InClusterConfig()
	if err != nil {
		var kubeconfig string
		if home := homedir.HomeDir(); home != "" {
			kubeconfig = filepath.Join(home, ".kube", "config")
		}
		config, err = clientcmd.BuildConfigFromFlags("", kubeconfig)
		if err != nil {
			return nil, fmt.Errorf("failed to build kubeconfig: %w", err)
		}
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create k8s client: %w", err)
	}

	return &Client{clientset: clientset}, nil
}

func (c *Client) CreateJob(ctx context.Context, namespace string, job *batchv1.Job) (*batchv1.Job, error) {
	createdJob, err := c.clientset.BatchV1().Jobs(namespace).Create(ctx, job, metav1.CreateOptions{})
	if err != nil {
		return nil, fmt.Errorf("creating k8s job: %w", err)
	}
	return createdJob, nil
}

// WatchJobStatus blocks until the job succeeds or fails. Returns true if failed.
func (c *Client) WatchJobStatus(ctx context.Context, namespace, jobName string) (bool, error) {
	var isFailed bool
	err := wait.PollUntilContextCancel(ctx, 2*time.Second, true, func(ctx context.Context) (bool, error) {
		job, err := c.clientset.BatchV1().Jobs(namespace).Get(ctx, jobName, metav1.GetOptions{})
		if err != nil {
			return false, err
		}
		
		if job.Status.Succeeded > 0 {
			isFailed = false
			return true, nil
		}
		if job.Status.Failed > 0 {
			isFailed = true
			return true, nil
		}
		return false, nil
	})

	if err != nil {
		return false, fmt.Errorf("watching job status: %w", err)
	}
	
	return isFailed, nil
}

func (c *Client) GetPodName(ctx context.Context, namespace, jobName string) (string, error) {
	labelSelector := fmt.Sprintf("job-name=%s", jobName)
	pods, err := c.clientset.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{
		LabelSelector: labelSelector,
	})
	if err != nil {
		return "", fmt.Errorf("listing pods: %w", err)
	}
	if len(pods.Items) == 0 {
		return "", fmt.Errorf("no pods found for job %s", jobName)
	}
	return pods.Items[0].Name, nil
}

func (c *Client) GetPodExitCode(ctx context.Context, namespace, podName string) (int, error) {
	pod, err := c.clientset.CoreV1().Pods(namespace).Get(ctx, podName, metav1.GetOptions{})
	if err != nil {
		return 0, fmt.Errorf("getting pod: %w", err)
	}
	
	if len(pod.Status.ContainerStatuses) > 0 {
		state := pod.Status.ContainerStatuses[0].State.Terminated
		if state != nil {
			return int(state.ExitCode), nil
		}
	}
	return 0, fmt.Errorf("container not terminated yet")
}

// GetPodLogs returns a stream of the pod's logs.
// If follow is true, the stream stays open until the pod exits.
func (c *Client) GetPodLogs(ctx context.Context, namespace, podName string, follow bool) (io.ReadCloser, error) {
	req := c.clientset.CoreV1().Pods(namespace).GetLogs(podName, &corev1.PodLogOptions{
		Follow: follow,
	})
	stream, err := req.Stream(ctx)
	if err != nil {
		return nil, fmt.Errorf("opening log stream: %w", err)
	}
	return stream, nil
}
