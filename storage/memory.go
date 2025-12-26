package storage

// MemoryRepository is a concurrency-safe in-memory store for workflows/executions.
import (
	"context"
	"fmt"
	"sync"
	"time"

	"workflow-engine/storage/models"
)

// MemoryRepository is a lightweight, concurrency-safe in-memory store.
type MemoryRepository struct {
	mu          sync.RWMutex
	workflows   map[string]models.Workflow
	executions  map[string]models.Execution
	byNameIndex map[string]string
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		workflows:   make(map[string]models.Workflow),
		executions:  make(map[string]models.Execution),
		byNameIndex: make(map[string]string),
	}
}

func (m *MemoryRepository) SaveWorkflow(_ context.Context, wf models.Workflow) (string, error) {
	if wf.Name == "" {
		return "", fmt.Errorf("workflow name required")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	id := wf.ID
	if id == "" {
		id = fmt.Sprintf("wf-%d", time.Now().UnixNano())
	}
	wf.ID = id
	m.workflows[id] = wf
	m.byNameIndex[wf.Name] = id
	return id, nil
}

func (m *MemoryRepository) GetWorkflowByName(_ context.Context, name string) (models.Workflow, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	id, ok := m.byNameIndex[name]
	if !ok {
		return models.Workflow{}, fmt.Errorf("workflow not found: %s", name)
	}
	return m.workflows[id], nil
}

func (m *MemoryRepository) CreateExecution(_ context.Context, exec models.Execution) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := exec.ID
	if id == "" {
		id = fmt.Sprintf("exec-%d", time.Now().UnixNano())
	}
	exec.ID = id
	m.executions[id] = exec
	return id, nil
}

func (m *MemoryRepository) UpdateExecutionStatus(_ context.Context, id, status string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	exec, ok := m.executions[id]
	if !ok {
		return fmt.Errorf("execution not found: %s", id)
	}
	exec.Status = status
	m.executions[id] = exec
	return nil
}

func (m *MemoryRepository) GetExecution(_ context.Context, id string) (models.Execution, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	exec, ok := m.executions[id]
	if !ok {
		return models.Execution{}, fmt.Errorf("execution not found: %s", id)
	}
	return exec, nil
}

