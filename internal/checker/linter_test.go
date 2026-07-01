package checker

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/OpenSIN-Code/SIN-DoDone/internal/contract"
)

func TestScanRepository_Passing(t *testing.T) {
	tmp := t.TempDir()

	os.WriteFile(filepath.Join(tmp, "README.md"), []byte("# Test"), 0o644)
	os.WriteFile(filepath.Join(tmp, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644)

	cfg := contract.DoDConfig{
		ForbiddenPatterns: []string{"TODO", "FIXME"},
		RequiredFiles:     []string{"README.md"},
	}

	result := ScanRepository(tmp, cfg, nil)

	if !result.AllPassed {
		t.Errorf("expected AllPassed=true, got false. Failed pillars:")
		for _, p := range result.Pillars {
			if !p.Passed && !p.Skipped {
				t.Errorf("  FAIL: %s — %d findings", p.Name, len(p.Findings))
			}
		}
	}
}

func TestScanRepository_FailingPlaceholders(t *testing.T) {
	tmp := t.TempDir()

	os.WriteFile(filepath.Join(tmp, "README.md"), []byte("# Test"), 0o644)
	os.WriteFile(filepath.Join(tmp, "main.go"), []byte("package main\n\nfunc main() {\n\t// TODO: implement\n}\n"), 0o644)

	cfg := contract.DoDConfig{
		ForbiddenPatterns: []string{"TODO"},
		RequiredFiles:     []string{"README.md"},
	}

	result := ScanRepository(tmp, cfg, nil)

	if result.AllPassed {
		t.Error("expected AllPassed=false (TODO found)")
	}

	found := false
	for _, p := range result.Pillars {
		if p.Name == "no_placeholders" && !p.Passed {
			found = true
		}
	}
	if !found {
		t.Error("no_placeholders should have failed")
	}
}

func TestScanRepository_MissingArtifact(t *testing.T) {
	tmp := t.TempDir()
	os.WriteFile(filepath.Join(tmp, "main.go"), []byte("package main\n"), 0o644)

	cfg := contract.DoDConfig{
		RequiredFiles: []string{"README.md"},
	}

	result := ScanRepository(tmp, cfg, nil)

	found := false
	for _, p := range result.Pillars {
		if p.Name == "required_artifacts" && !p.Passed {
			found = true
		}
	}
	if !found {
		t.Error("required_artifacts should have failed (README.md missing)")
	}
}

func TestExtractKeywords(t *testing.T) {
	kws := extractKeywords("Implementiere User-Login mit JWT Token")
	if len(kws) == 0 {
		t.Error("expected keywords")
	}
	hasLogin := false
	for _, kw := range kws {
		if kw == "user-login" || kw == "login" || kw == "user" {
			hasLogin = true
		}
	}
	if !hasLogin {
		t.Errorf("expected login-related keyword in %v", kws)
	}
}

func TestTruncate(t *testing.T) {
	if truncate("short", 100) != "short" {
		t.Error("short string should not be truncated")
	}
	trunc := truncate("a very long string that needs truncation", 10)
	if len(trunc) > 30 {
		t.Errorf("truncated string too long: %d", len(trunc))
	}
}
