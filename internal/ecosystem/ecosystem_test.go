package ecosystem

import "testing"

func TestAvailableTools(t *testing.T) {
	statuses := AvailableTools()
	if len(statuses) != 10 {
		t.Errorf("expected 10 tools, got %d", len(statuses))
	}
	names := map[string]bool{}
	for _, s := range statuses {
		if names[s.Tool.Name] {
			t.Errorf("duplicate tool name: %s", s.Tool.Name)
		}
		names[s.Tool.Name] = true
	}
}

func TestRunTool_NonexistentBinary(t *testing.T) {
	exitCode, _, err := RunTool("nonexistent-binary-xyz-12345", "arg")
	if err == nil {
		t.Error("expected error for nonexistent binary")
	}
	if exitCode != -1 {
		t.Errorf("expected exitCode -1, got %d", exitCode)
	}
}

func TestRunToolInDir_Echo(t *testing.T) {
	exitCode, output, err := RunToolInDir("", "echo", "hello")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exitCode != 0 {
		t.Errorf("expected exit 0, got %d", exitCode)
	}
	if output != "hello\n" {
		t.Errorf("expected 'hello\\n', got %q", output)
	}
}

func TestSummary(t *testing.T) {
	statuses := []ToolStatus{
		{Tool: Tool{Name: "foo"}, Available: true},
		{Tool: Tool{Name: "bar"}, Available: false},
	}
	s := Summary(statuses)
	if s == "" {
		t.Error("expected non-empty summary")
	}
}
