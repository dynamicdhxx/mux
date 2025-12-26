package orchestrator

// CompletionBridge listens to Kafka task completions and signals Temporal workflows.
import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"go.temporal.io/sdk/client"

	"workflow-engine/events/kafka"
	temporalwf "workflow-engine/orchestrator/temporal"
	"workflow-engine/metrics"
)

// CompletionBridge listens to task.completed events and signals the Temporal workflow.
type CompletionBridge struct {
	Consumer *kafka.Consumer
	Client   client.Client
}

func (b *CompletionBridge) Run(ctx context.Context) error {
	if b.Consumer == nil || b.Client == nil {
		return fmt.Errorf("missing consumer or client")
	}
	return b.Consumer.Subscribe(ctx, kafka.TopicTaskCompleted, func(c context.Context, msg []byte) error {
		var evt kafka.TaskCompletedEvent
		if err := json.Unmarshal(msg, &evt); err != nil {
			log.Printf("bridge unmarshal error: %v", err)
			return nil
		}
		sig := temporalwf.TaskCompletedSignal{
			Step:    evt.Step,
			Status:  evt.Status,
			Message: evt.Message,
		}
		if err := b.Client.SignalWorkflow(c, evt.RunID, "", "task_completed", sig); err != nil {
			log.Printf("signal workflow %s step=%s: %v", evt.RunID, evt.Step, err)
		} else {
			metrics.TaskCompleted.Inc()
			log.Printf("signaled workflow %s step=%s status=%s", evt.RunID, evt.Step, evt.Status)
		}
		return nil
	})
}

