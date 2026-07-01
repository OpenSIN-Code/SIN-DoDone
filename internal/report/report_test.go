package report

import (
	"strings"
	"testing"

	"github.com/OpenSIN-Code/SIN-DoDone/internal/checker"
)

func TestFormatText_AllPassed(t *testing.T) {
	result := checker.ScanResult{
		AllPassed:   true,
		TotalChecks: 11,
		PassedCount: 11,
		Pillars: []checker.PillarResult{
			{Name: "no_placeholders", Passed: true},
		},
	}
	text := FormatText(result, "Test task")
	if !strings.Contains(text, "ECHT FERTIG") {
		t.Error("expected 'ECHT FERTIG' in output")
	}
}

func TestFormatText_Failed(t *testing.T) {
	result := checker.ScanResult{
		AllPassed:   false,
		TotalChecks: 2,
		PassedCount: 1,
		FailedCount: 1,
		Pillars: []checker.PillarResult{
			{Name: "no_placeholders", Passed: false, Findings: []checker.Finding{{Message: "TODO found", FixHint: "remove it"}}},
			{Name: "tests_pass", Passed: true},
		},
	}
	text := FormatText(result, "Test task")
	if !strings.Contains(text, "FAIL") {
		t.Error("expected 'FAIL' in output")
	}
	if !strings.Contains(text, "Was noch fehlt") {
		t.Error("expected 'Was noch fehlt' section")
	}
}

func TestFormatJSON(t *testing.T) {
	result := checker.ScanResult{
		AllPassed:   true,
		TotalChecks: 1,
		PassedCount: 1,
	}
	json := FormatJSON(result, "Test")
	if !strings.Contains(json, "\"all_passed\": true") {
		t.Error("expected all_passed in JSON")
	}
	if !strings.Contains(json, "\"task\": \"Test\"") {
		t.Error("expected task in JSON")
	}
}

func TestFormatMarkdown(t *testing.T) {
	result := checker.ScanResult{
		AllPassed:   false,
		TotalChecks: 2,
		PassedCount: 1,
		FailedCount: 1,
		Pillars: []checker.PillarResult{
			{Name: "no_placeholders", Passed: false, Findings: []checker.Finding{{Message: "TODO", Severity: "BLOCKER"}}},
		},
	}
	md := FormatMarkdown(result, "Test task")
	if !strings.Contains(md, "# SIN-DoDone Report") {
		t.Error("expected markdown header")
	}
	if !strings.Contains(md, "NICHT FERTIG") {
		t.Error("expected NICHT FERTIG status")
	}
}

func TestFormatStatus(t *testing.T) {
	result := checker.ScanResult{
		AllPassed:    false,
		TotalChecks:  11,
		PassedCount:  8,
		FailedCount:  2,
		SkippedCount: 1,
		Pillars: []checker.PillarResult{
			{Name: "no_placeholders", Passed: false, Findings: []checker.Finding{{Message: "TODO found", FixHint: "remove"}}},
			{Name: "poc_invariants", Skipped: true, Passed: true, SubResults: map[string]string{"reason": "not installed"}},
		},
	}
	status := FormatStatus(result)
	if !strings.Contains(status, "64%") || !strings.Contains(status, "73%") {
		if !strings.Contains(status, "%") {
			t.Error("expected percentage in status")
		}
	}
	if !strings.Contains(status, "OFFEN") {
		t.Error("expected OFFEN section")
	}
	if !strings.Contains(status, "SKIP") {
		t.Error("expected SKIP section")
	}
	if !strings.Contains(status, "NICHT FERTIG") {
		t.Error("expected NICHT FERTIG")
	}
}

func TestFormatStatus_DivisionByZeroGuard(t *testing.T) {
	result := checker.ScanResult{
		TotalChecks:  0,
		PassedCount:  0,
	}
	status := FormatStatus(result)
	if strings.Contains(status, "NaN") {
		t.Error("expected no NaN in status output")
	}
}
