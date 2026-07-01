// Package ecosystem provides auto-detection and integration with the
// SIN-Code tool ecosystem. Each tool is optional — the checker degrades
// gracefully when a tool is not installed.
package ecosystem

import (
	"fmt"
	"os/exec"
	"strings"
)

// Tool represents an ecosystem tool that can be invoked as a subprocess.
type Tool struct {
	Name        string // canonical name
	CLI         string // CLI binary name
	Description string
	Category    string // "verify", "analysis", "security", "memory", "orchestration"
}

// AvailableTools returns all known ecosystem tools and whether they
// are installed on the current system.
func AvailableTools() []ToolStatus {
	tools := []Tool{
		{"sin-code", "sin-code", "SIN-Code agent + verify gate", "verify"},
		{"poc", "poc", "Proof-of-Correctness (invariant check)", "verify"},
		{"oracle", "oracle", "Test coverage oracle", "verify"},
		{"ibd", "ibd", "Intent-Based Diffing", "verify"},
		{"adw", "adw", "Architectural Debt Watchdog", "analysis"},
		{"sckg", "sckg", "Semantic Codebase Knowledge Graph", "analysis"},
		{"efsm", "efsm", "Ephemeral Full-Stack Mocking", "verify"},
		{"sin-security", "sin-security", "Security Bundle (8 tools)", "security"},
		{"sin-brain", "sin-brain", "Memory cortex (remember/recall)", "memory"},
		{"sin-orchestrator", "sin-orchestrator", "Orchestrator + Goal Mode + Grill", "orchestration"},
	}
	var result []ToolStatus
	for _, t := range tools {
		_, err := exec.LookPath(t.CLI)
		result = append(result, ToolStatus{
			Tool:      t,
			Available: err == nil,
		})
	}
	return result
}

// ToolStatus is a tool plus its availability.
type ToolStatus struct {
	Tool      Tool
	Available bool
}

// RunTool executes an ecosystem tool and returns its exit code + output.
func RunTool(name string, args ...string) (exitCode int, output string, err error) {
	return RunToolInDir("", name, args...)
}

// RunToolInDir executes an ecosystem tool in the given directory.
func RunToolInDir(dir, name string, args ...string) (exitCode int, output string, err error) {
	cmd := exec.Command(name, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	out, execErr := cmd.CombinedOutput()
	if execErr != nil {
		if exitErr, ok := execErr.(*exec.ExitError); ok {
			return exitErr.ExitCode(), string(out), nil
		}
		return -1, "", execErr
	}
	return 0, string(out), nil
}

// Summary returns a human-readable summary of available tools.
func Summary(statuses []ToolStatus) string {
	var available, missing []string
	for _, s := range statuses {
		if s.Available {
			available = append(available, s.Tool.Name)
		} else {
			missing = append(missing, s.Tool.Name)
		}
	}
	return fmt.Sprintf("Available: [%s] | Missing: [%s]",
		strings.Join(available, ", "),
		strings.Join(missing, ", "))
}
