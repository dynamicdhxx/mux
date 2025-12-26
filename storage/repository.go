package storage

import (
	"context"

	"workflow-engine/storage/models"
)

type WorkflowRepository interface {
	SaveWorkflow(ctx context.Context, wf models.Workflow) (string, error)
	GetWorkflowByName(ctx context.Context, name string) (models.Workflow, error)
	CreateExecution(ctx context.Context, exec models.Execution) (string, error)
	UpdateExecutionStatus(ctx context.Context, id, status string) error
	GetExecution(ctx context.Context, id string) (models.Execution, error)
}

