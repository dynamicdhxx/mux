package api

// WorkflowService implements gRPC handlers that parse definitions, persist workflows,
// and start executions through the orchestrator.
import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"workflow-engine/api/handlers"
	"workflow-engine/api/proto"
	"workflow-engine/orchestrator"
	"workflow-engine/storage"
	"workflow-engine/storage/models"
)

type WorkflowService struct {
	proto.UnimplementedWorkflowServiceServer
	repo       storage.WorkflowRepository
	scheduler  *orchestrator.Scheduler
}

func NewWorkflowService(repo storage.WorkflowRepository, sched *orchestrator.Scheduler) *WorkflowService {
	return &WorkflowService{repo: repo, scheduler: sched}
}

func (s *WorkflowService) CreateWorkflow(ctx context.Context, req *proto.WorkflowDefinition) (*proto.WorkflowResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request required")
	}
	parsed, err := handlers.ParseWorkflow(req.DefinitionYaml)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "parse workflow: %v", err)
	}
	if req.Name != "" {
		parsed.Name = req.Name
	}
	if parsed.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "name required")
	}

	id, err := s.repo.SaveWorkflow(ctx, models.Workflow{
		ID:             "",
		Name:           parsed.Name,
		DefinitionYAML: req.DefinitionYaml,
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "save workflow: %v", err)
	}

	return &proto.WorkflowResponse{Id: id}, nil
}

func (s *WorkflowService) ExecuteWorkflow(ctx context.Context, req *proto.ExecuteRequest) (*proto.ExecuteResponse, error) {
	if req == nil || req.WorkflowName == "" {
		return nil, status.Error(codes.InvalidArgument, "workflow_name required")
	}
	wf, err := s.repo.GetWorkflowByName(ctx, req.WorkflowName)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "lookup workflow: %v", err)
	}

	parsed, err := handlers.ParseWorkflow(wf.DefinitionYAML)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "re-parse workflow: %v", err)
	}

	runID, err := s.scheduler.StartWorkflow(ctx, parsed.Name, parsed.Steps)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "start workflow: %v", err)
	}

	_, err = s.repo.CreateExecution(ctx, models.Execution{
		ID:           runID,
		WorkflowName: parsed.Name,
		RunID:        runID,
		Status:       "running",
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "persist execution: %v", err)
	}

	return &proto.ExecuteResponse{RunId: runID}, nil
}

// Sanity check compile-time interfaces.
var _ proto.WorkflowServiceServer = (*WorkflowService)(nil)

