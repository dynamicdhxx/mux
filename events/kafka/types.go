package kafka

// Event payloads for task lifecycle notifications.
type TaskStartedEvent struct {
	RunID        string `json:"run_id"`
	WorkflowName string `json:"workflow_name"`
	Step         string `json:"step"`
	Payload      string `json:"payload,omitempty"`
}

type TaskCompletedEvent struct {
	RunID        string `json:"run_id"`
	WorkflowName string `json:"workflow_name"`
	Step         string `json:"step"`
	Status       string `json:"status"` // e.g., "completed" or "failed"
	Message      string `json:"message,omitempty"`
}


