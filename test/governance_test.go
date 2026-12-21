package test

import (
	"os"
	"strings"
	"testing"
)

func TestGovernanceSetup(t *testing.T) {
	// 1. Verify go.mod exists and contains module path
	goModBytes, err := os.ReadFile("../go.mod")
	if err != nil {
		t.Fatalf("Failed to read go.mod: %v", err)
	}
	if !strings.Contains(string(goModBytes), "module github.com/daniel-alonso-sanchez/decksweep") {
		t.Errorf("go.mod does not contain expected module path")
	}

	// 2. Verify guardrails.yaml exists and defines task_prefix: DSW
	guardrailsBytes, err := os.ReadFile("../guardrails.yaml")
	if err != nil {
		t.Fatalf("Failed to read guardrails.yaml: %v", err)
	}
	if !strings.Contains(string(guardrailsBytes), "task_prefix: DSW") {
		t.Errorf("guardrails.yaml missing task_prefix: DSW")
	}

	// 3. Verify CONSTITUTION.md exists
	if _, err := os.Stat("../CONSTITUTION.md"); os.IsNotExist(err) {
		t.Errorf("CONSTITUTION.md does not exist")
	}

	// 4. Verify system-guardrails.md exists
	if _, err := os.Stat("../system-guardrails.md"); os.IsNotExist(err) {
		t.Errorf("system-guardrails.md does not exist")
	}
}
