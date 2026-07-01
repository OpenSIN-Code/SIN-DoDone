// Package checker implements the full 9-pillar DoD scan with ecosystem integration.
// Each pillar degrades gracefully: if an ecosystem tool is missing, the pillar
// logs SKIP and does not affect the pass/fail result.
package checker

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/OpenSIN-Code/SIN-DoDone/internal/contract"
	"github.com/OpenSIN-Code/SIN-DoDone/internal/ecosystem"
)

// PillarResult holds the outcome of one pillar check.
type PillarResult struct {
	Name       string            `json:"name"`
	Passed     bool              `json:"passed"`
	Skipped    bool              `json:"skipped,omitempty"`
	Findings   []Finding         `json:"findings,omitempty"`
	ToolUsed   string            `json:"tool_used,omitempty"`
	SubResults map[string]string `json:"sub_results,omitempty"`
	Duration   time.Duration     `json:"duration_ms,omitempty"`
}

// Finding is a single issue found by a pillar check.
type Finding struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Pattern  string `json:"pattern,omitempty"`
	Message  string `json:"message"`
	FixHint  string `json:"fix_hint,omitempty"`
	Severity string `json:"severity,omitempty"`
}

// ScanResult holds the full DoD check outcome.
type ScanResult struct {
	Pillars     []PillarResult `json:"pillars"`
	AllPassed   bool           `json:"all_passed"`
	TotalChecks int            `json:"total_checks"`
	PassedCount int            `json:"passed_count"`
	FailedCount int            `json:"failed_count"`
	SkippedCount int          `json:"skipped_count"`
	Duration    time.Duration  `json:"duration_ms"`
}

// ScanRepository runs the full 9-pillar DoD check.
func ScanRepository(root string, dodConfig contract.DoDConfig, dodContract *contract.Contract) ScanResult {
	start := time.Now()
	var pillars []PillarResult
	allPassed := true
	passed, failed, skipped := 0, 0, 0

	forbidden := dodConfig.ForbiddenPatterns
	if len(forbidden) == 0 {
		forbidden = DefaultForbiddenPatterns
	}
	requiredFiles := dodConfig.RequiredFiles
	if len(requiredFiles) == 0 {
		requiredFiles = []string{"README.md"}
	}

	excludeDirs := []string{".git", "vendor", "node_modules", "__pycache__", ".sin-code"}

	pillarDefs := []struct {
		name string
		fn   func() PillarResult
	}{
		{"no_placeholders", func() PillarResult { return checkNoPlaceholders(root, forbidden, excludeDirs) }},
		{"error_handling", func() PillarResult { return checkErrorHandling(root, excludeDirs) }},
		{"tests_pass", func() PillarResult { return checkTestsPass(root) }},
		{"build_lint", func() PillarResult { return checkBuildLint(root) }},
		{"required_artifacts", func() PillarResult { return checkRequiredArtifacts(root, requiredFiles) }},
		{"requirements_coverage", func() PillarResult {
			reqs := []string{}
			if dodContract != nil && dodContract.Pillars.RequirementsCoverage.Enabled {
				reqs = dodContract.Pillars.RequirementsCoverage.Requirements
			}
			return checkRequirementsCoverage(root, reqs, excludeDirs)
		}},
		{"no_dead_code", func() PillarResult { return checkDeadCode(root) }},
		{"poc_invariants", func() PillarResult { return checkPoCInvariants(root) }},
		{"architectural_debt", func() PillarResult { return checkArchitecturalDebt(root) }},
		{"security_scan", func() PillarResult { return checkSecurity(root) }},
		{"sckg_dead_code", func() PillarResult { return checkSCKGDeadCode(root) }},
	}

	for _, pd := range pillarDefs {
		pStart := time.Now()
		p := pd.fn()
		p.Duration = time.Since(pStart)

		switch {
		case p.Skipped:
			skipped++
		case p.Passed:
			passed++
		default:
			failed++
			allPassed = false
		}
		pillars = append(pillars, p)
	}

	return ScanResult{
		Pillars:      pillars,
		AllPassed:    allPassed,
		TotalChecks:  len(pillars),
		PassedCount:  passed,
		FailedCount:  failed,
		SkippedCount: skipped,
		Duration:     time.Since(start),
	}
}

var DefaultForbiddenPatterns = []string{
	"TODO", "FIXME", "panic(",
	"// Hier Logik", "pass  #",
	"throw new Error(\"not implemented\")",
	"NotImplemented", "unimplemented!",
}

var defaultErrorIgnores = []string{
	"_ = err",
}

var excludeFilePatterns = []string{
	"cmd/dodone/main.go",
	"internal/checker/linter.go",
	"internal/contract/contract.go",
	"internal/ecosystem/ecosystem.go",
	"internal/prompts/templates.go",
	"internal/report/report.go",
	"dod-contract.yaml",
	"dodone-check.sh",
}

func shouldExclude(path string, excludeDirs []string) bool {
	for _, dir := range excludeDirs {
		if strings.Contains(path, dir+"/") || strings.HasPrefix(path, dir+"/") {
			return true
		}
	}
	for _, pat := range excludeFilePatterns {
		if strings.HasSuffix(path, pat) {
			return true
		}
	}
	return false
}

func checkNoPlaceholders(root string, forbidden, excludeDirs []string) PillarResult {
	r := PillarResult{Name: "no_placeholders", Passed: true, SubResults: map[string]string{}}
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || shouldExclude(path, excludeDirs) {
			return nil
		}
		return scanFile(path, forbidden, func(lineNum int, line, pattern string) {
			r.Findings = append(r.Findings, Finding{
				File: path, Line: lineNum, Pattern: pattern,
				Message: fmt.Sprintf("verbotenes Pattern '%s' gefunden", pattern),
				FixHint: "entferne den Platzhalter oder implementiere die Logik",
				Severity: "BLOCKER",
			})
			r.Passed = false
		})
	})
	return r
}

func checkErrorHandling(root string, excludeDirs []string) PillarResult {
	r := PillarResult{Name: "error_handling", Passed: true, SubResults: map[string]string{}}
	patterns := defaultErrorIgnores
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || shouldExclude(path, excludeDirs) {
			return nil
		}
		return scanFile(path, patterns, func(lineNum int, line, pattern string) {
			r.Findings = append(r.Findings, Finding{
				File: path, Line: lineNum, Pattern: pattern,
				Message: "Fehlerpfad ignoriert",
				FixHint: "behandle den Fehler: logge, returniere, oder propagiere ihn",
				Severity: "MAJOR",
			})
			r.Passed = false
		})
	})

	pyPattern := regexp.MustCompile(`except.*:\s*pass`)
	jsPattern := regexp.MustCompile(`catch\s*\([^)]*\)\s*\{\s*\}`)
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || shouldExclude(path, excludeDirs) {
			return nil
		}
		if !strings.HasSuffix(path, ".py") && !strings.HasSuffix(path, ".js") && !strings.HasSuffix(path, ".ts") {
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
			if pyPattern.MatchString(line) {
				r.Findings = append(r.Findings, Finding{
					File: path, Line: lineNum,
					Message: "Python: except: pass ignoriert Fehler",
					FixHint: "behandle die Exception oder re-raise sie",
					Severity: "MAJOR",
				})
				r.Passed = false
			}
			if jsPattern.MatchString(line) {
				r.Findings = append(r.Findings, Finding{
					File: path, Line: lineNum,
					Message: "JS/TS: leerer catch-Block ignoriert Fehler",
					FixHint: "behandle den Fehler oder re-throw ihn",
					Severity: "MAJOR",
				})
				r.Passed = false
			}
			lineNum++
		}
		return nil
	})
	return r
}

func checkTestsPass(root string) PillarResult {
	r := PillarResult{Name: "tests_pass", SubResults: map[string]string{}}
	if fileExists(filepath.Join(root, "go.mod")) {
		r.ToolUsed = "go test"
		exitCode, output, _ := ecosystem.RunToolInDir(root, "go", "test", "./...", "-v", "-count=1")
		if exitCode != 0 {
			r.Passed = false
			r.Findings = append(r.Findings, Finding{Message: "go test fehlgeschlagen", Severity: "BLOCKER", FixHint: "führe 'go test ./... -v' aus und fixe die fehlschlagenden Tests"})
			r.SubResults["output"] = truncate(output, 500)
		} else {
			r.Passed = true
		}
	} else if fileExists(filepath.Join(root, "pyproject.toml")) || fileExists(filepath.Join(root, "setup.py")) {
		r.ToolUsed = "pytest"
		exitCode, output, _ := ecosystem.RunToolInDir(root, "pytest", "-v", "--tb=short")
		if exitCode != 0 {
			r.Passed = false
			r.Findings = append(r.Findings, Finding{Message: "pytest fehlgeschlagen", Severity: "BLOCKER", FixHint: "führe 'pytest -v' aus und fixe die fehlschlagenden Tests"})
			r.SubResults["output"] = truncate(output, 500)
		} else {
			r.Passed = true
		}
	} else if fileExists(filepath.Join(root, "package.json")) {
		r.ToolUsed = "npm test"
		exitCode, output, _ := ecosystem.RunToolInDir(root, "npm", "test", "--", "--verbose")
		if exitCode != 0 {
			r.Passed = false
			r.Findings = append(r.Findings, Finding{Message: "npm test fehlgeschlagen", Severity: "BLOCKER"})
			r.SubResults["output"] = truncate(output, 500)
		} else {
			r.Passed = true
		}
	} else if fileExists(filepath.Join(root, "Cargo.toml")) {
		r.ToolUsed = "cargo test"
		exitCode, output, _ := ecosystem.RunToolInDir(root, "cargo", "test", "--", "--nocapture")
		if exitCode != 0 {
			r.Passed = false
			r.Findings = append(r.Findings, Finding{Message: "cargo test fehlgeschlagen", Severity: "BLOCKER"})
			r.SubResults["output"] = truncate(output, 500)
		} else {
			r.Passed = true
		}
	} else {
		r.Skipped = true
		r.Passed = true
		r.SubResults["reason"] = "keine Test-Suite erkannt"
	}
	return r
}

func checkBuildLint(root string) PillarResult {
	r := PillarResult{Name: "build_lint", SubResults: map[string]string{}}
	if fileExists(filepath.Join(root, "go.mod")) {
		r.ToolUsed = "go build + go vet"
		exitCode, output, _ := ecosystem.RunToolInDir(root, "go", "build", "./...")
		if exitCode != 0 {
			r.Passed = false
			r.Findings = append(r.Findings, Finding{Message: "go build fehlgeschlagen", Severity: "BLOCKER", FixHint: "führe 'go build ./...' aus und fixe die Build-Fehler"})
			r.SubResults["build_output"] = truncate(output, 300)
			return r
		}
		exitCode, output, _ = ecosystem.RunToolInDir(root, "go", "vet", "./...")
		if exitCode != 0 {
			r.Passed = false
			r.Findings = append(r.Findings, Finding{Message: "go vet Warnungen", Severity: "MAJOR", FixHint: "führe 'go vet ./...' aus und fixe die Warnungen"})
			r.SubResults["vet_output"] = truncate(output, 300)
			return r
		}
		r.Passed = true
	} else if fileExists(filepath.Join(root, "pyproject.toml")) {
		if _, err := exec.LookPath("ruff"); err == nil {
			r.ToolUsed = "ruff"
			exitCode, output, _ := ecosystem.RunToolInDir(root, "ruff", "check", ".")
			if exitCode != 0 {
				r.Passed = false
				r.Findings = append(r.Findings, Finding{Message: "ruff hat Fehler", Severity: "MAJOR"})
				r.SubResults["output"] = truncate(output, 300)
			} else {
				r.Passed = true
			}
		} else {
			r.Skipped = true
			r.Passed = true
			r.SubResults["reason"] = "ruff nicht installiert"
		}
	} else {
		r.Skipped = true
		r.Passed = true
		r.SubResults["reason"] = "kein Build-System erkannt"
	}
	return r
}

func checkRequiredArtifacts(root string, required []string) PillarResult {
	r := PillarResult{Name: "required_artifacts", Passed: true, SubResults: map[string]string{}}
	for _, req := range required {
		path := filepath.Join(root, req)
		if !fileExists(path) {
			r.Findings = append(r.Findings, Finding{
				File: req, Message: fmt.Sprintf("erforderliche Datei fehlt: %s", req),
				FixHint: fmt.Sprintf("erstelle %s — siehe README template", req),
				Severity: "BLOCKER",
			})
			r.Passed = false
		}
	}
	return r
}

func checkRequirementsCoverage(root string, requirements, excludeDirs []string) PillarResult {
	r := PillarResult{Name: "requirements_coverage", Passed: true, SubResults: map[string]string{}}
	if len(requirements) == 0 {
		r.Skipped = true
		r.Passed = true
		r.SubResults["reason"] = "keine Anforderungen im Vertrag definiert"
		return r
	}

	allCode := strings.Builder{}
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || shouldExclude(path, excludeDirs) {
			return nil
		}
		ext := filepath.Ext(path)
		if ext == ".go" || ext == ".py" || ext == ".js" || ext == ".ts" || ext == ".rs" || ext == ".java" {
			data, err := os.ReadFile(path)
			if err == nil {
				allCode.Write(data)
				allCode.WriteString("\n")
			}
		}
		return nil
	})
	codeStr := allCode.String()

	for _, req := range requirements {
		keywords := extractKeywords(req)
		found := false
		for _, kw := range keywords {
			if strings.Contains(strings.ToLower(codeStr), strings.ToLower(kw)) {
				found = true
				break
			}
		}
		if !found {
			r.Findings = append(r.Findings, Finding{
				Message: fmt.Sprintf("Anforderung nicht im Code gefunden: '%s' (Keywords: %s)", req, strings.Join(keywords, ", ")),
				FixHint: "implementiere die Anforderung oder markiere sie als erfüllt mit einem Code-Beleg",
				Severity: "MAJOR",
			})
			r.Passed = false
		}
	}
	r.SubResults["total_requirements"] = fmt.Sprintf("%d", len(requirements))
	r.SubResults["code_size_bytes"] = fmt.Sprintf("%d", len(codeStr))
	return r
}

func checkDeadCode(root string) PillarResult {
	r := PillarResult{Name: "no_dead_code", SubResults: map[string]string{}}
	if fileExists(filepath.Join(root, "go.mod")) {
		r.ToolUsed = "go vet"
		exitCode, output, _ := ecosystem.RunToolInDir(root, "go", "vet", "./...")
		if strings.Contains(output, "declared and not used") || strings.Contains(output, "unused") {
			r.Passed = false
			r.Findings = append(r.Findings, Finding{
				Message:  "ungenutzte Symbole gefunden (go vet)",
				FixHint:  "entferne ungenutzte Variablen/Imports oder verwende sie",
				Severity: "MINOR",
			})
			r.SubResults["output"] = truncate(output, 300)
		} else if exitCode == 0 {
			r.Passed = true
		} else {
			r.Passed = false
			r.Findings = append(r.Findings, Finding{
				Message:  "go vet exited non-zero (unknown issue)",
				FixHint:  "führe 'go vet ./...' aus und untersuche den Output",
				Severity: "MAJOR",
			})
			r.SubResults["output"] = truncate(output, 300)
		}
	} else {
		r.Skipped = true
		r.Passed = true
		r.SubResults["reason"] = "kein Go-Projekt"
	}
	return r
}

func checkPoCInvariants(root string) PillarResult {
	r := PillarResult{Name: "poc_invariants", SubResults: map[string]string{}}
	if _, err := exec.LookPath("poc"); err != nil {
		r.Skipped = true
		r.Passed = true
		r.SubResults["reason"] = "poc nicht installiert"
		return r
	}
	r.ToolUsed = "poc verify"
	exitCode, output, _ := ecosystem.RunToolInDir(root, "poc", "verify", root)
	if exitCode != 0 {
		r.Passed = false
		r.Findings = append(r.Findings, Finding{Message: "PoC: Invariant-Verletzungen", Severity: "MAJOR", FixHint: "führe 'poc verify .' aus und fixe die Verletzungen"})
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
		r.SubResults["reason"] = "adw nicht installiert"
		return r
	}
	r.ToolUsed = "adw scan"
	exitCode, output, _ := ecosystem.RunToolInDir(root, "adw", "scan", root)
	if exitCode != 0 {
		r.Passed = false
		r.Findings = append(r.Findings, Finding{Message: "ADW: Architektur-Schulden", Severity: "MAJOR", FixHint: "führe 'adw scan .' aus und reduziere Complexity/Dead Code"})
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
		r.SubResults["reason"] = "sin-security nicht installiert"
		return r
	}
	r.ToolUsed = "sin-security scan"
	exitCode, output, _ := ecosystem.RunToolInDir(root, "sin-security", "scan", root, "--fail-on", "critical")
	if exitCode != 0 {
		r.Passed = false
		r.Findings = append(r.Findings, Finding{Message: "Security: kritische Issues", Severity: "BLOCKER", FixHint: "führe 'sin-security scan .' aus und fixe kritische Findings"})
		r.SubResults["output"] = truncate(output, 500)
	} else {
		r.Passed = true
	}
	return r
}

func checkSCKGDeadCode(root string) PillarResult {
	r := PillarResult{Name: "sckg_dead_code", SubResults: map[string]string{}}
	if _, err := exec.LookPath("sckg"); err != nil {
		r.Skipped = true
		r.Passed = true
		r.SubResults["reason"] = "sckg nicht installiert"
		return r
	}
	r.ToolUsed = "sckg dead-code"
	exitCode, output, _ := ecosystem.RunToolInDir(root, "sckg", "dead-code", root, "--threshold", "0.8")
	if exitCode != 0 {
		r.Passed = false
		r.Findings = append(r.Findings, Finding{Message: "SCKG: toter Code gefunden", Severity: "MAJOR", FixHint: "führe 'sckg dead-code .' aus und entferne ungenutzten Code"})
		r.SubResults["output"] = truncate(output, 500)
	} else {
		r.Passed = true
	}
	return r
}

func scanFile(path string, patterns []string, onMatch func(lineNum int, line, pattern string)) error {
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	lineNum := 1
	for scanner.Scan() {
		line := scanner.Text()
		for _, pattern := range patterns {
			if strings.Contains(line, pattern) {
				onMatch(lineNum, line, pattern)
			}
		}
		lineNum++
	}
	return nil
}

func extractKeywords(req string) []string {
	stopWords := map[string]bool{
		"der": true, "die": true, "das": true, "ein": true, "eine": true,
		"und": true, "oder": true, "ist": true, "wird": true, "werden": true,
		"mit": true, "für": true, "von": true, "zu": true, "auf": true,
		"the": true, "a": true, "an": true, "is": true, "are": true,
		"and": true, "or": true, "to": true, "for": true, "with": true,
		"all": true, "alle": true, "sein": true,
	}
	words := strings.Fields(strings.ToLower(req))
	var keywords []string
	for _, w := range words {
		cleaned := strings.Trim(w, ".,;:!?()\"'[]{}")
		if len(cleaned) > 3 && !stopWords[cleaned] {
			keywords = append(keywords, cleaned)
		}
	}
	return keywords
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "...(truncated)"
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
