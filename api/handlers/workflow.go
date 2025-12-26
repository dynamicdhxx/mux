package handlers

// Parsing helpers for workflow YAML definitions.
import (
	"context"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

type ParsedWorkflow struct {
	Name  string
	Steps []string
	Raw   map[string]any
}

// ParseWorkflow converts a user-provided YAML definition into a normalized shape.
func ParseWorkflow(definitionYAML string) (ParsedWorkflow, error) {
	var raw map[string]any
	if err := yaml.Unmarshal([]byte(definitionYAML), &raw); err != nil {
		return ParsedWorkflow{}, fmt.Errorf("parse yaml: %w", err)
	}

	name, _ := raw["name"].(string)
	stepsVal, ok := raw["steps"].([]any)
	if !ok {
		return ParsedWorkflow{}, fmt.Errorf("invalid or missing steps array")
	}

	steps := make([]string, 0, len(stepsVal))
	for _, step := range stepsVal {
		if s, ok := step.(string); ok {
			steps = append(steps, strings.TrimSpace(s))
		}
	}

	return ParsedWorkflow{
		Name:  name,
		Steps: steps,
		Raw:   raw,
	}, nil
}

// RegisterWorkflow is a placeholder that would persist and notify orchestrator.
func RegisterWorkflow(ctx context.Context, wf ParsedWorkflow) (string, error) {
	_ = ctx
	if wf.Name == "" {
		return "", fmt.Errorf("workflow name required")
	}
	return fmt.Sprintf("wf-%s", wf.Name), nil
}


