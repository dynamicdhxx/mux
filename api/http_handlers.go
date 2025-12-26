package api

// HTTPHandlers exposes minimal REST endpoints for workflow lifecycle and status.
import (
	"encoding/json"
	"net/http"
	"strings"

	"workflow-engine/api/handlers"
	"workflow-engine/orchestrator"
	"workflow-engine/storage"
	"workflow-engine/storage/models"
)

// HTTPHandlers wires minimal REST endpoints for health, workflow creation, execution, and status.
type HTTPHandlers struct {
	Repo      storage.WorkflowRepository
	Scheduler *orchestrator.Scheduler
}

func (h HTTPHandlers) Register(mux *http.ServeMux) {
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	mux.HandleFunc("/workflows", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var payload struct {
			Name           string `json:"name"`
			DefinitionYAML string `json:"definition_yaml"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		parsed, err := handlers.ParseWorkflow(payload.DefinitionYAML)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if payload.Name != "" {
			parsed.Name = payload.Name
		}
		if parsed.Name == "" {
			http.Error(w, "name required", http.StatusBadRequest)
			return
		}
		id, err := h.Repo.SaveWorkflow(r.Context(), models.Workflow{
			Name:           parsed.Name,
			DefinitionYAML: payload.DefinitionYAML,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"id": id})
	})

	mux.HandleFunc("/workflows/execute", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var payload struct {
			WorkflowName string `json:"workflow_name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if payload.WorkflowName == "" {
			http.Error(w, "workflow_name required", http.StatusBadRequest)
			return
		}
		wf, err := h.Repo.GetWorkflowByName(r.Context(), payload.WorkflowName)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		parsed, err := handlers.ParseWorkflow(wf.DefinitionYAML)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		runID, err := h.Scheduler.StartWorkflow(r.Context(), parsed.Name, parsed.Steps)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if _, err := h.Repo.CreateExecution(r.Context(), models.Execution{
			ID:           runID,
			WorkflowName: parsed.Name,
			RunID:        runID,
			Status:       "running",
		}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"run_id": runID})
	})

	mux.HandleFunc("/executions/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/executions/"), "/")
		if len(parts) == 0 || parts[0] == "" {
			http.Error(w, "execution id required", http.StatusBadRequest)
			return
		}
		id := parts[0]
		exec, err := h.Repo.GetExecution(r.Context(), id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(exec)
	})
}


