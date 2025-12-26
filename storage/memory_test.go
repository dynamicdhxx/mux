package storage

import (
	"context"
	"testing"

	"workflow-engine/storage/models"
)

func TestMemoryRepositoryWorkflowAndExecution(t *testing.T) {
	repo := NewMemoryRepository()
	ctx := context.Background()

	wfID, err := repo.SaveWorkflow(ctx, models.Workflow{Name: "wf1", DefinitionYAML: "name: wf1\nsteps: [a]"})
	if err != nil {
		t.Fatalf("save workflow: %v", err)
	}
	if wfID == "" {
		t.Fatalf("expected workflow id")
	}

	wf, err := repo.GetWorkflowByName(ctx, "wf1")
	if err != nil {
		t.Fatalf("get workflow: %v", err)
	}
	if wf.Name != "wf1" {
		t.Fatalf("unexpected name %s", wf.Name)
	}

	execID, err := repo.CreateExecution(ctx, models.Execution{WorkflowName: "wf1", RunID: "run1", Status: "running"})
	if err != nil {
		t.Fatalf("create execution: %v", err)
	}
	if execID == "" {
		t.Fatalf("expected exec id")
	}

	if err := repo.UpdateExecutionStatus(ctx, execID, "completed"); err != nil {
		t.Fatalf("update status: %v", err)
	}

	exec, err := repo.GetExecution(ctx, execID)
	if err != nil {
		t.Fatalf("get execution: %v", err)
	}
	if exec.Status != "completed" {
		t.Fatalf("expected completed, got %s", exec.Status)
	}
}


