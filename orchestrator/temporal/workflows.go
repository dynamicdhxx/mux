package temporal

// Temporal workflow + activities that publish tasks to Kafka and await completions.
import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"

	"workflow-engine/events/kafka"
	"workflow-engine/storage"
	"workflow-engine/metrics"
)

// WorkflowRequest is the input to the Temporal workflow.
type WorkflowRequest struct {
	Name  string
	Steps []string
	RunID string
}

// TaskCompletedSignal is emitted by the Kafka -> Temporal bridge.
type TaskCompletedSignal struct {
	Step    string
	Status  string
	Message string
}

const taskCompletedSignalName = "task_completed"

// Execute runs each step sequentially: publish to Kafka and wait for completion signal.
func Execute(ctx workflow.Context, req WorkflowRequest) error {
	if len(req.Steps) == 0 {
		return nil
	}

	ao := workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute,
		RetryPolicy: &temporalRetry{
			InitialInterval:    time.Second,
			BackoffCoefficient: 2,
			MaximumInterval:    5 * time.Second,
			MaximumAttempts:    3,
		}.toSDK(),
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	for _, step := range req.Steps {
		payload := kafka.TaskStartedEvent{
			RunID:        req.RunID,
			WorkflowName: req.Name,
			Step:         step,
		}
		if err := workflow.ExecuteActivity(ctx, PublishTaskActivity, payload).Get(ctx, nil); err != nil {
			return err
		}

		sigChan := workflow.GetSignalChannel(ctx, taskCompletedSignalName)
		var sig TaskCompletedSignal
		for {
			sigChan.Receive(ctx, &sig)
			if sig.Step != step {
				continue
			}
			if sig.Status != "completed" {
				_ = workflow.ExecuteActivity(ctx, MarkExecutionStatusActivity, ExecutionStatusUpdate{
					RunID:  req.RunID,
					Status: "failed",
				}).Get(ctx, nil)
				return fmt.Errorf("step %s failed: %s", step, sig.Message)
			}
			break
		}
	}
	// Mark execution as completed
	if err := workflow.ExecuteActivity(ctx, MarkExecutionStatusActivity, ExecutionStatusUpdate{
		RunID:  req.RunID,
		Status: "completed",
	}).Get(ctx, nil); err != nil {
		return err
	}
	return nil
}

// PublishTaskActivity emits a task.started event to Kafka.
func PublishTaskActivity(ctx context.Context, evt kafka.TaskStartedEvent) error {
	logger := activity.GetLogger(ctx)
	producer, ok := ctx.Value(activityProducerKey{}).(*kafka.Producer)
	if !ok || producer == nil {
		return fmt.Errorf("producer missing")
	}
	b, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	if err := producer.Publish(ctx, kafka.TopicTaskStarted, b); err != nil {
		return err
	}
	metrics.TaskStarted.Inc()
	logger.Info("published task started", "step", evt.Step, "run", evt.RunID)
	return nil
}

// MarkExecutionStatusActivity updates execution status in the repository.
type ExecutionStatusUpdate struct {
	RunID  string
	Status string
}

func MarkExecutionStatusActivity(ctx context.Context, upd ExecutionStatusUpdate) error {
	repo, ok := ctx.Value(activityRepoKey{}).(storage.WorkflowRepository)
	if !ok || repo == nil {
		return fmt.Errorf("repo missing")
	}
	return repo.UpdateExecutionStatus(ctx, upd.RunID, upd.Status)
}

// helpers
type activityProducerKey struct{}
type activityRepoKey struct{}

// AttachProducer places the Kafka producer into activity context.
func AttachProducer(ctx context.Context, p *kafka.Producer) context.Context {
	return context.WithValue(ctx, activityProducerKey{}, p)
}

// AttachRepo places the repository into activity context.
func AttachRepo(ctx context.Context, repo storage.WorkflowRepository) context.Context {
	return context.WithValue(ctx, activityRepoKey{}, repo)
}

type temporalRetry struct {
	InitialInterval    time.Duration
	BackoffCoefficient float64
	MaximumInterval    time.Duration
	MaximumAttempts    int32
}

func (r temporalRetry) toSDK() *temporal.RetryPolicy {
	return &temporal.RetryPolicy{
		InitialInterval:    r.InitialInterval,
		BackoffCoefficient: r.BackoffCoefficient,
		MaximumInterval:    r.MaximumInterval,
		MaximumAttempts:    r.MaximumAttempts,
	}
}

