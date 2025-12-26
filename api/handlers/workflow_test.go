package handlers

import (
	"testing"
)

func TestParseWorkflow(t *testing.T) {
	yaml := `
name: demo
steps:
  - a
  - b
`
	wf, err := ParseWorkflow(yaml)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if wf.Name != "demo" {
		t.Fatalf("expected name demo, got %s", wf.Name)
	}
	if len(wf.Steps) != 2 {
		t.Fatalf("expected 2 steps, got %d", len(wf.Steps))
	}
}


