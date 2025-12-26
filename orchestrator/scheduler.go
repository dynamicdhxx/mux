package orchestrator

// Scheduler starts Temporal workflows for workflow definitions/steps.
import (
	"context"
	"fmt"
	"log"

	"github.com/google/uuid"
	"go.temporal.io/sdk/client"

	"workflow-engine/orchestrator/temporal"
)

type Scheduler struct {
	client    client.Client
	taskQueue string
}

func NewScheduler(c client.Client, taskQueue string) *Scheduler {
	return &Scheduler{client: c, taskQueue: taskQueue}
}

// StartWorkflow launches a Temporal workflow instance for the given steps.
func (s *Scheduler) StartWorkflow(ctx context.Context, name string, steps []string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("workflow name missing")
	}
	if len(steps) == 0 {
		return "", fmt.Errorf("steps required")
	}

	runID := uuid.NewString()
	options := client.StartWorkflowOptions{
		ID:        runID,
		TaskQueue: s.taskQueue,
	}
	_, err := s.client.ExecuteWorkflow(ctx, options, temporal.Execute, temporal.WorkflowRequest{
		Name:  name,
		Steps: steps,
		RunID: runID,
	})
	if err != nil {
		return "", fmt.Errorf("start workflow: %w", err)
	}
	log.Printf("orchestrator: started workflow=%s run=%s steps=%v", name, runID, steps)
	return runID, nil
}

