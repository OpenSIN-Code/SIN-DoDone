// Package checker implements the 7-pillar DoD scan with ecosystem integration.
// Each pillar degrades gracefully: if an ecosystem tool is missing, the pillar
// falls back to the built-in check and logs a SKIP for the tool.
package checker

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/OpenSIN-Code/SIN-DoDone/internal/ecosystem"
)

// PillarResult holds the outcome of one pillar check.
type PillarResult struct {
	Name       string            `json:"name"`
	Passed     bool              `json:"passed"`
	Skipped    bool              `json:"skipped,omitempty"`
	Findings   []string          `json:"findings,omitempty"`
	ToolUsed   string            `json:"tool_used,omitempty"`
	SubResults map[string]string `json:"sub_results,omitempty"`
}

// CheckResult is a legacy-compatible result for the file scanner.
type CheckResult struct {
	File    string
	Passed  bool
	Message string
}

// ScanResult holds the full DoD check outcome.
type ScanResult struct {
	Pillars   []PillarResult
	AllPassed bool
}

// ForbiddenPatterns are the default anti-cheat patterns.
var ForbiddenPatterns = []string{
	"TODO", "FIXME", "panic(",
	"// Hier Logik", "pass  #",
	"throw new Error(\"not implemented\")",
	"NotImplemented", "unimplemented!",
}

// ErrorIgnorePatterns are patterns that indicate ignored error paths.
var ErrorIgnorePatterns = []string{
	"_ = err",
	"except.*:\\s*pass",
	"catch.*\\{\\s*\\}",
}

// ScanRepository runs the 7-pillar DoD check with ecosystem integration.
func ScanRepository(root string, forbidden, requiredFiles []string) ScanResult {
	var pillars []PillarResult
	allPassed := true

	// P1: No Placeholders
	p1 := checkNoPlaceholders(root, forbidden)
	pillars = append(pillars, p1)
	if !p1.Passed {
		allPassed = false
	}

	// P2: Error Handling
	p2 := checkErrorHandling(root)
	pillars = append(pillars, p2)
	if !p2.Passed {
		allPassed = false
	}

	// P3: Tests Pass
	p3 := checkTestsPass(root)
	pillars = append(pillars, p3)
	if !p3.Passed && !p3.Skipped {
		allPassed = false
	}

	// P4: Build + Lint
	p4 := checkBuildLint(root)
	pillars = append(pillars, p4)
	if !p4.Passed && !p4.Skipped {
		allPassed = false
	}

	// P5: Required Artifacts
	p5 := checkRequiredArtifacts(root, requiredFiles)
	pillars = append(pillars, p5)
	if !p5.Passed {
		allPassed = false
	}

	// P6: Ecosystem — PoC invariants (if available)
	p6 := checkPoCInvariants(root)
	pillars = append(pillars, p6)
	if !p6.Passed && !p6.Skipped {
		allPassed = false
	}

	// P7: Ecosystem — ADW architectural debt (if available)
	p7 := checkArchitecturalDebt(root)
	pillars = append(pillars, p7)
	if !p7.Passed && !p7.Skipped {
		allPassed = false
	}

	// P8: Ecosystem — Security scan (if available)
	p8 := checkSecurity(root)
	pillars = append(pillars, p8)
	if !p8.Passed && !p8.Skipped {
		allPassed = false
	}

	return ScanResult{Pillars: pillars, AllPassed: allPassed}
}

func checkNoPlaceholders(root string, forbidden []string) PillarResult {
	r := PillarResult{Name: "no_placeholders", Passed: true, SubResults: map[string]string{}}
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || strings.HasPrefix(info.Name(), ".") ||
			strings.Contains(path, "vendor") || strings.Contains(path, "node_modules") {
			return nil
		}
		file, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer file.Close()
		scanner := bufio.NewScanner(file)
		lineNum := 1
		for scanner.Scan() {
			line := scanner.Text()
			for _, pattern := range forbidden {
				if strings.Contains(line, pattern) {
					r.Findings = append(r.Findings,
						fmt.Sprintf("%s:%d — '%s'", path, lineNum, pattern))
					r.Passed = false
				}
			}
			lineNum++
		}
		return nil
	})
	if err != nil {
		r.Findings = append(r.Findings, err.Error())
		r.Passed = false
	}
	return r
}

func checkErrorHandling(root string) PillarResult {
	r := PillarResult{Name: "error_handling", Passed: true, SubResults: map[string]string{}}
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || strings.HasPrefix(info.Name(), ".") ||
			strings.Contains(path, "vendor") || strings.Contains(path, "node_modules") {
			return nil
		}
		file, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer file.Close()
		scanner := bufio.NewScanner(file)
		lineNum := 1
		for scanner.Scan() {
			line := scanner.Text()
			for _, pattern := range ErrorIgnorePatterns {
				if strings.Contains(line, pattern) {
					r.Findings = append(r.Findings,
						fmt.Sprintf("%s:%d — ignored error: '%s'", path, lineNum, pattern))
					r.Passed = false
				}
			}
			lineNum++
		}
		return nil
	})
	if err != nil {
		r.Passed = false
		r.Findings = append(r.Findings, err.Error())
	}
	return r
}

func checkTestsPass(root string) PillarResult {
	r := PillarResult{Name: "tests_pass", SubResults: map[string]string{}}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
		r.ToolUsed = "go test"
		exitCode, output, _ := ecosystem.RunTool("go", "test", "./...", "-v", "-count=1")
		if exitCode != 0 {
			r.Passed = false
			r.Findings = append(r.Findings, "go test failed")
			r.SubResults["output"] = truncate(output, 500)
		} else {
			r.Passed = true
		}
	} else if _, err := os.Stat(filepath.Join(root, "pyproject.toml")); err == nil {
		r.ToolUsed = "pytest"
		exitCode, output, _ := ecosystem.RunTool("pytest", "-v", "--tb=short")
		if exitCode != 0 {
			r.Passed = false
			r.Findings = append(r.Findings, "pytest failed")
			r.SubResults["output"] = truncate(output, 500)
		} else {
			r.Passed = true
		}
	} else if _, err := os.Stat(filepath.Join(root, "package.json")); err == nil {
		r.ToolUsed = "npm test"
		exitCode, output, _ := ecosystem.RunTool("npm", "test", "--", "--verbose")
		if exitCode != 0 {
			r.Passed = false
			r.Findings = append(r.Findings, "npm test failed")
			r.SubResults["output"] = truncate(output, 500)
		} else {
			r.Passed = true
		}
	} else if _, err := os.Stat(filepath.Join(root, "Cargo.toml")); err == nil {
		r.ToolUsed = "cargo test"
		exitCode, output, _ := ecosystem.RunTool("cargo", "test", "--", "--nocapture")
		if exitCode != 0 {
			r.Passed = false
			r.Findings = append(r.Findings, "cargo test failed")
			r.SubResults["output"] = truncate(output, 500)
		} else {
			r.Passed = true
		}
	} else {
		r.Skipped = true
		r.Passed = true
		r.SubResults["reason"] = "no test suite detected"
	}
	return r
}

func checkBuildLint(root string) PillarResult {
	r := PillarResult{Name: "build_lint", SubResults: map[string]string{}}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
		r.ToolUsed = "go build + go vet"
		exitCode, output, _ := ecosystem.RunTool("go", "build", "./...")
		if exitCode != 0 {
			r.Passed = false
			r.Findings = append(r.Findings, "go build failed")
			r.SubResults["build_output"] = truncate(output, 300)
			return r
		}
		exitCode, output, _ = ecosystem.RunTool("go", "vet", "./...")
		if exitCode != 0 {
			r.Passed = false
			r.Findings = append(r.Findings, "go vet warnings")
			r.SubResults["vet_output"] = truncate(output, 300)
			return r
		}
		r.Passed = true
	} else {
		r.Skipped = true
		r.Passed = true
		r.SubResults["reason"] = "no build system detected"
	}
	return r
}

func checkRequiredArtifacts(root string, required []string) PillarResult {
	r := PillarResult{Name: "required_artifacts", Passed: true, SubResults: map[string]string{}}
	for _, req := range required {
		path := filepath.Join(root, req)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			r.Findings = append(r.Findings, fmt.Sprintf("missing: %s", req))
			r.Passed = false
		}
	}
	return r
}

func checkPoCInvariants(root string) PillarResult {
	r := PillarResult{Name: "poc_invariants", SubResults: map[string]string{}}
	if _, err := exec.LookPath("poc"); err != nil {
		r.Skipped = true
		r.Passed = true
		r.SubResults["reason"] = "poc not installed"
		return r
	}
	r.ToolUsed = "poc verify"
	exitCode, output, _ := ecosystem.RunTool("poc", "verify", root)
	if exitCode != 0 {
		r.Passed = false
		r.Findings = append(r.Findings, "PoC invariant violations found")
		r.SubResults["output"] = truncate(output, 500)
	} else {
		r.Passed = true
	}
	return r
}

func checkArchitecturalDebt(root string) PillarResult {
	r := PillarResult{Name: "architectural_debt", SubResults: map[string]string{}}
	if _, err := exec.LookPath("adw"); err != nil {
		r.Skipped = true
		r.Passed = true
		r.SubResults["reason"] = "adw not installed"
		return r
	}
	r.ToolUsed = "adw scan"
	exitCode, output, _ := ecosystem.RunTool("adw", "scan", root)
	if exitCode != 0 {
		r.Passed = false
		r.Findings = append(r.Findings, "Architectural debt detected")
		r.SubResults["output"] = truncate(output, 500)
	} else {
		r.Passed = true
	}
	return r
}

func checkSecurity(root string) PillarResult {
	r := PillarResult{Name: "security_scan", SubResults: map[string]string{}}
	if _, err := exec.LookPath("sin-security"); err != nil {
		r.Skipped = true
		r.Passed = true
		r.SubResults["reason"] = "sin-security not installed"
		return r
	}
	r.ToolUsed = "sin-security scan"
	exitCode, output, _ := ecosystem.RunTool("sin-security", "scan", root, "--fail-on", "critical")
	if exitCode != 0 {
		r.Passed = false
		r.Findings = append(r.Findings, "Security scan found critical issues")
		r.SubResults["output"] = truncate(output, 500)
	} else {
		r.Passed = true
	}
	return r
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "...(truncated)"
}
