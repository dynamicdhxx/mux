package models

type Workflow struct {
	ID             string
	Name           string
	DefinitionYAML string
}

type Execution struct {
	ID           string
	WorkflowName string
	RunID        string
	Status       string
}

type Task struct {
	ID          string
	ExecutionID string
	Name        string
	Status      string
}


