package storage

// PostgresRepository persists workflows/executions in Postgres via database/sql.
import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"

	"workflow-engine/storage/models"
)

// PostgresRepository implements WorkflowRepository using database/sql.
type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

// EnsureSchema creates minimal tables if they do not already exist.
func (p *PostgresRepository) EnsureSchema(ctx context.Context) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS workflows (
			id TEXT PRIMARY KEY,
			name TEXT UNIQUE NOT NULL,
			definition_yaml TEXT NOT NULL,
			created_at TIMESTAMPTZ DEFAULT now()
		);`,
		`CREATE TABLE IF NOT EXISTS executions (
			id TEXT PRIMARY KEY,
			workflow_name TEXT NOT NULL,
			run_id TEXT NOT NULL,
			status TEXT NOT NULL,
			created_at TIMESTAMPTZ DEFAULT now(),
			updated_at TIMESTAMPTZ DEFAULT now()
		);`,
	}
	for _, stmt := range stmts {
		if _, err := p.db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("ensure schema: %w", err)
		}
	}
	return nil
}

func (p *PostgresRepository) SaveWorkflow(ctx context.Context, wf models.Workflow) (string, error) {
	if wf.Name == "" {
		return "", fmt.Errorf("workflow name required")
	}
	id := wf.ID
	if id == "" {
		id = uuid.NewString()
	}
	query := `INSERT INTO workflows (id, name, definition_yaml) VALUES ($1, $2, $3)
			  ON CONFLICT (name) DO UPDATE SET definition_yaml = EXCLUDED.definition_yaml
			  RETURNING id;`
	var returned string
	if err := p.db.QueryRowContext(ctx, query, id, wf.Name, wf.DefinitionYAML).Scan(&returned); err != nil {
		return "", fmt.Errorf("save workflow: %w", err)
	}
	return returned, nil
}

func (p *PostgresRepository) GetWorkflowByName(ctx context.Context, name string) (models.Workflow, error) {
	var wf models.Workflow
	query := `SELECT id, name, definition_yaml FROM workflows WHERE name=$1;`
	if err := p.db.QueryRowContext(ctx, query, name).Scan(&wf.ID, &wf.Name, &wf.DefinitionYAML); err != nil {
		if err == sql.ErrNoRows {
			return models.Workflow{}, fmt.Errorf("workflow not found: %s", name)
		}
		return models.Workflow{}, fmt.Errorf("get workflow: %w", err)
	}
	return wf, nil
}

func (p *PostgresRepository) CreateExecution(ctx context.Context, exec models.Execution) (string, error) {
	if exec.WorkflowName == "" {
		return "", fmt.Errorf("workflow name required")
	}
	if exec.Status == "" {
		exec.Status = "running"
	}
	id := exec.ID
	if id == "" {
		id = uuid.NewString()
	}
	query := `INSERT INTO executions (id, workflow_name, run_id, status, created_at, updated_at)
			  VALUES ($1, $2, $3, $4, now(), now()) RETURNING id;`
	var returned string
	if err := p.db.QueryRowContext(ctx, query, id, exec.WorkflowName, exec.RunID, exec.Status).Scan(&returned); err != nil {
		return "", fmt.Errorf("create execution: %w", err)
	}
	return returned, nil
}

func (p *PostgresRepository) UpdateExecutionStatus(ctx context.Context, id, status string) error {
	query := `UPDATE executions SET status=$1, updated_at=now() WHERE id=$2;`
	res, err := p.db.ExecContext(ctx, query, status, id)
	if err != nil {
		return fmt.Errorf("update execution: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("execution not found: %s", id)
	}
	return nil
}

func (p *PostgresRepository) GetExecution(ctx context.Context, id string) (models.Execution, error) {
	var exec models.Execution
	query := `SELECT id, workflow_name, run_id, status FROM executions WHERE id=$1;`
	if err := p.db.QueryRowContext(ctx, query, id).Scan(&exec.ID, &exec.WorkflowName, &exec.RunID, &exec.Status); err != nil {
		if err == sql.ErrNoRows {
			return models.Execution{}, fmt.Errorf("execution not found: %s", id)
		}
		return models.Execution{}, fmt.Errorf("get execution: %w", err)
	}
	return exec, nil
}

// Ping checks DB connectivity with a small timeout.
func (p *PostgresRepository) Ping(ctx context.Context) error {
	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return p.db.PingContext(pingCtx)
}

