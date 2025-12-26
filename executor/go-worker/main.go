package main

// Go worker consumes task.started events, performs work, and emits task.completed.
import (
	"context"
	"encoding/json"
	"log"
	"time"

	"workflow-engine/events/kafka"
)

func main() {
	ctx := context.Background()
	brokers := []string{"localhost:9092"}
	consumer := kafka.NewConsumer(brokers, "go-worker")
	producer, err := kafka.NewProducer(brokers)
	if err != nil {
		log.Fatalf("producer: %v", err)
	}
	defer producer.Close()

	if err := consumer.Subscribe(ctx, kafka.TopicTaskStarted, func(ctx context.Context, msg []byte) error {
		var evt kafka.TaskStartedEvent
		if err := json.Unmarshal(msg, &evt); err != nil {
			log.Printf("worker unmarshal: %v", err)
			return nil
		}
		log.Printf("go-worker received task run=%s step=%s", evt.RunID, evt.Step)
		time.Sleep(500 * time.Millisecond)
		complete := kafka.TaskCompletedEvent{
			RunID:        evt.RunID,
			WorkflowName: evt.WorkflowName,
			Step:         evt.Step,
			Status:       "completed",
			Message:      "ok",
		}
		b, _ := json.Marshal(complete)
		if err := producer.Publish(ctx, kafka.TopicTaskCompleted, b); err != nil {
			log.Printf("publish completion failed: %v", err)
		} else {
			log.Printf("published completion run=%s step=%s", evt.RunID, evt.Step)
		}
		return nil
	}); err != nil {
		log.Fatalf("consumer subscribe: %v", err)
	}
}

