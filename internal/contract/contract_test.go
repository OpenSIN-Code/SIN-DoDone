package contract

import (
	"os"
	"testing"
)

func TestGenerateFromTask(t *testing.T) {
	c := GenerateFromTask("Implementiere User-Login mit JWT und schreibe Tests", "TestProject")

	if c.Task != "Implementiere User-Login mit JWT und schreibe Tests" {
		t.Errorf("Task mismatch: got %q", c.Task)
	}
	if c.Project != "TestProject" {
		t.Errorf("Project mismatch: got %q", c.Project)
	}
	if !c.Pillars.NoPlaceholders.Enabled {
		t.Error("no_placeholders should be enabled")
	}
	if !c.Pillars.RequirementsCoverage.Enabled {
		t.Error("requirements_coverage should be enabled")
	}
	if len(c.Pillars.RequirementsCoverage.Requirements) == 0 {
		t.Error("requirements should not be empty")
	}
}

func TestGenerateExtrRequirements(t *testing.T) {
	reqs := extractRequirements("Implementiere Login und schreibe Tests für Auth")
	if len(reqs) < 3 {
		t.Errorf("expected at least 3 requirements, got %d", len(reqs))
	}
	found := false
	for _, r := range reqs {
		if contains(r, "Login") || contains(r, "login") {
			found = true
		}
	}
	if !found {
		t.Error("expected to find 'Login' in requirements")
	}
}

func TestSaveAndLoadContract(t *testing.T) {
	tmp, _ := os.MkdirTemp("", "dodone-test")
	defer os.RemoveAll(tmp)

	c := GenerateFromTask("Test task", "TestProj")
	path := tmp + "/dod-contract.yaml"

	if err := SaveContract(c, path); err != nil {
		t.Fatalf("SaveContract: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("file not created: %v", err)
	}

	loaded, err := LoadContract(path)
	if err != nil {
		t.Fatalf("LoadContract: %v", err)
	}
	if loaded.Task != "Test task" {
		t.Errorf("loaded task mismatch: %q", loaded.Task)
	}
	if loaded.Project != "TestProj" {
		t.Errorf("loaded project mismatch: %q", loaded.Project)
	}
}

func TestSaveAndLoadConfig(t *testing.T) {
	tmp, _ := os.MkdirTemp("", "dodone-test")
	defer os.RemoveAll(tmp)

	cfg := DefaultConfig("TestProj")
	path := tmp + "/config.yaml"

	if err := SaveConfig(cfg, path); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	loaded, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if loaded.ProjectName != "TestProj" {
		t.Errorf("project mismatch: %q", loaded.ProjectName)
	}
	if !loaded.DefinitionOfDone.RequireTests {
		t.Error("require_tests should be true")
	}
}

func TestDetectLanguage(t *testing.T) {
	tmp, _ := os.MkdirTemp("", "dodone-lang")
	defer os.RemoveAll(tmp)

	old, _ := os.Getwd()
	defer os.Chdir(old)
	os.Chdir(tmp)

	if detectLanguage() != "unknown" {
		t.Errorf("expected unknown, got %s", detectLanguage())
	}

	os.WriteFile("go.mod", []byte("module test"), 0o644)
	if detectLanguage() != "go" {
		t.Errorf("expected go, got %s", detectLanguage())
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsLower(s, substr))
}

func containsLower(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
