// Package report generates human- and machine-readable DoD reports.
package report

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/OpenSIN-Code/SIN-DoDone/internal/checker"
)

// FormatMarkdown renders a ScanResult as a markdown report.
func FormatMarkdown(result checker.ScanResult, task string) string {
	var b strings.Builder
	b.WriteString("# SIN-DoDone Report\n\n")
	b.WriteString(fmt.Sprintf("**Task:** %s\n", task))
	b.WriteString(fmt.Sprintf("**Datum:** %s\n", time.Now().Format("2006-01-02 15:04:05")))
	b.WriteString(fmt.Sprintf("**Dauer:** %v\n\n", result.Duration))

	status := "WIRKLICH FERTIG"
	if !result.AllPassed {
		status = "NICHT FERTIG"
	}
	b.WriteString(fmt.Sprintf("**Ergebnis:** %s\n\n", status))

	b.WriteString("## Zusammenfassung\n\n")
	b.WriteString(fmt.Sprintf("| Metrik | Wert |\n|---|---|\n"))
	b.WriteString(fmt.Sprintf("| Checks gesamt | %d |\n", result.TotalChecks))
	b.WriteString(fmt.Sprintf("| Bestanden | %d |\n", result.PassedCount))
	b.WriteString(fmt.Sprintf("| Fehlgeschlagen | %d |\n", result.FailedCount))
	b.WriteString(fmt.Sprintf("| Übersprungen | %d |\n\n", result.SkippedCount))

	b.WriteString("## Säulen-Details\n\n")
	for _, p := range result.Pillars {
		statusIcon := "PASS"
		if !p.Passed {
			statusIcon = "FAIL"
		}
		if p.Skipped {
			statusIcon = "SKIP"
		}
		b.WriteString(fmt.Sprintf("### [%s] %s", statusIcon, p.Name))
		if p.ToolUsed != "" {
			b.WriteString(fmt.Sprintf(" (tool: %s)", p.ToolUsed))
		}
		b.WriteString("\n\n")

		if len(p.Findings) > 0 {
			b.WriteString("| Datei | Zeile | Schwere | Meldung | Fix-Hinweis |\n")
			b.WriteString("|---|---|---|---|---|\n")
			for _, f := range p.Findings {
				file := f.File
				if file == "" {
					file = "—"
				}
				line := fmt.Sprintf("%d", f.Line)
				if f.Line == 0 {
					line = "—"
				}
				b.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s |\n", file, line, f.Severity, f.Message, f.FixHint))
			}
			b.WriteString("\n")
		}

		if len(p.SubResults) > 0 {
			for k, v := range p.SubResults {
				if k == "output" || k == "build_output" || k == "vet_output" {
					b.WriteString(fmt.Sprintf("```\n%s\n```\n\n", truncate(v, 300)))
				} else {
					b.WriteString(fmt.Sprintf("- **%s:** %s\n", k, v))
				}
			}
		}
	}

	if result.AllPassed {
		b.WriteString("## Ergebnis\n\n")
		b.WriteString("Alle Säulen bestanden. Die Aufgabe ist zu 100% ECHT FERTIG!\n")
	} else {
		b.WriteString("## Was noch fehlt\n\n")
		for _, p := range result.Pillars {
			if !p.Passed && !p.Skipped {
				b.WriteString(fmt.Sprintf("- **%s**: %d Findings — ", p.Name, len(p.Findings)))
				hints := []string{}
				for _, f := range p.Findings {
					if f.FixHint != "" {
						hints = append(hints, f.FixHint)
					}
				}
				if len(hints) > 0 {
					b.WriteString(hints[0])
				}
				b.WriteString("\n")
			}
		}
	}

	return b.String()
}

// FormatJSON renders a ScanResult as JSON.
func FormatJSON(result checker.ScanResult, task string) string {
	report := map[string]any{
		"task":        task,
		"timestamp":   time.Now().Format(time.RFC3339),
		"all_passed":  result.AllPassed,
		"summary": map[string]int{
			"total":   result.TotalChecks,
			"passed":  result.PassedCount,
			"failed":  result.FailedCount,
			"skipped": result.SkippedCount,
		},
		"duration_ms": result.Duration.Milliseconds(),
		"pillars":     result.Pillars,
	}
	data, _ := json.MarshalIndent(report, "", "  ")
	return string(data)
}

// FormatText renders a ScanResult as plain text (for terminal).
func FormatText(result checker.ScanResult, task string) string {
	var b strings.Builder
	b.WriteString("====================================================\n")
	b.WriteString("  SIN-DoDone — Definition-of-Done Check\n")
	b.WriteString("====================================================\n\n")

	b.WriteString(fmt.Sprintf("Task: %s\n\n", task))

	for _, p := range result.Pillars {
		status := "PASS"
		if !p.Passed {
			status = "FAIL"
		}
		if p.Skipped {
			status = "SKIP"
		}
		b.WriteString(fmt.Sprintf("  [%s] %s", status, p.Name))
		if p.ToolUsed != "" {
			b.WriteString(fmt.Sprintf(" (tool: %s)", p.ToolUsed))
		}
		b.WriteString("\n")
		for _, f := range p.Findings {
			loc := f.File
			if f.Line > 0 {
				loc = fmt.Sprintf("%s:%d", f.File, f.Line)
			}
			b.WriteString(fmt.Sprintf("    -> %s — %s\n", loc, f.Message))
			if f.FixHint != "" {
				b.WriteString(fmt.Sprintf("       Fix: %s\n", f.FixHint))
			}
		}
	}

	b.WriteString(fmt.Sprintf("\n  Checks: %d total, %d passed, %d failed, %d skipped\n",
		result.TotalChecks, result.PassedCount, result.FailedCount, result.SkippedCount))
	b.WriteString(fmt.Sprintf("  Dauer: %v\n\n", result.Duration))

	if result.AllPassed {
		b.WriteString("[SUCCESS] INTEGRITAET GEPRUEFT: Alle Saulen bestanden.\n")
		b.WriteString("  Die Aufgabe ist zu 100% ECHT FERTIG!\n")
	} else {
		b.WriteString("[FAIL] Definition of Done verletzt!\n")
		b.WriteString("\nWas noch fehlt:\n")
		for _, p := range result.Pillars {
			if !p.Passed && !p.Skipped {
				b.WriteString(fmt.Sprintf("  - %s: %d Findings\n", p.Name, len(p.Findings)))
				for _, f := range p.Findings {
					if f.FixHint != "" {
						b.WriteString(fmt.Sprintf("    Fix: %s\n", f.FixHint))
					}
				}
			}
		}
	}

	return b.String()
}

// FormatStatus renders a short "where am I?" status without full findings.
func FormatStatus(result checker.ScanResult) string {
	var b strings.Builder
	b.WriteString("SIN-DoDone Status\n")
	b.WriteString("=================\n\n")
	if result.TotalChecks > 0 {
		b.WriteString(fmt.Sprintf("Progress: %d/%d Säulen bestanden (%.0f%%)\n\n",
			result.PassedCount, result.TotalChecks,
			float64(result.PassedCount)/float64(result.TotalChecks)*100))
	} else {
		b.WriteString("Progress: keine Säulen definiert\n\n")
	}

	if result.FailedCount > 0 {
		b.WriteString("OFFEN:\n")
		for _, p := range result.Pillars {
			if !p.Passed && !p.Skipped {
				b.WriteString(fmt.Sprintf("  [FAIL] %s — %d Findings\n", p.Name, len(p.Findings)))
				for _, f := range p.Findings {
					b.WriteString(fmt.Sprintf("         %s\n", f.Message))
					if f.FixHint != "" {
						b.WriteString(fmt.Sprintf("         -> Fix: %s\n", f.FixHint))
					}
				}
			}
		}
	}

	if result.SkippedCount > 0 {
		b.WriteString(fmt.Sprintf("\nSKIP (%d Säulen übersprungen — Tools nicht installiert):\n", result.SkippedCount))
		for _, p := range result.Pillars {
			if p.Skipped {
				b.WriteString(fmt.Sprintf("  [SKIP] %s — %s\n", p.Name, p.SubResults["reason"]))
			}
		}
	}

	if result.AllPassed {
		b.WriteString("\nSTATUS: WIRKLICH FERTIG\n")
	} else {
		b.WriteString("\nSTATUS: NICHT FERTIG — siehe OFFEN oben\n")
	}

	return b.String()
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "...(truncated)"
}
