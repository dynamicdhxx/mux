package temporal

// Worker spins up Temporal worker with activities injecting Kafka producer and repo.
import (
	"context"
	"fmt"
	"log"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"

	"workflow-engine/events/kafka"
	"workflow-engine/storage"
)

type WorkerDeps struct {
	Client    client.Client
	TaskQueue string
	Producer  *kafka.Producer
	Repo      storage.WorkflowRepository
}

// RunWorker starts a Temporal worker with workflow/activities registered.
func RunWorker(ctx context.Context, deps WorkerDeps) error {
	if deps.Client == nil || deps.Producer == nil || deps.Repo == nil {
		return fmt.Errorf("missing client, producer, or repo")
	}
	w := worker.New(deps.Client, deps.TaskQueue, worker.Options{})
	w.RegisterWorkflow(Execute)

	// Wrap activity to inject producer into context.
	w.RegisterActivityWithOptions(func(ctx context.Context, evt kafka.TaskStartedEvent) error {
		ctx = AttachProducer(ctx, deps.Producer)
		return PublishTaskActivity(ctx, evt)
	}, worker.RegisterActivityOptions{Name: "PublishTaskActivity"})

	w.RegisterActivityWithOptions(func(ctx context.Context, upd ExecutionStatusUpdate) error {
		ctx = AttachRepo(ctx, deps.Repo)
		return MarkExecutionStatusActivity(ctx, upd)
	}, worker.RegisterActivityOptions{Name: "MarkExecutionStatusActivity"})

	errCh := make(chan error, 1)
	go func() {
		if err := w.Run(worker.InterruptCh()); err != nil {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		log.Printf("temporal worker shutting down")
		w.Stop()
		return nil
	case err := <-errCh:
		return fmt.Errorf("worker run: %w", err)
	}
}

