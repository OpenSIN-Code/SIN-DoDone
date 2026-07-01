package prompts

import (
	"strings"
	"testing"
)

func TestGetSystemDoDPrompt(t *testing.T) {
	prompt := GetSystemDoDPrompt("TestProj")
	if !strings.Contains(prompt, "TestProj") {
		t.Error("expected project name in prompt")
	}
	if !strings.Contains(prompt, "SIN-DoDone") {
		t.Error("expected SIN-DoDone in prompt")
	}
	if !strings.Contains(prompt, "dodone check") {
		t.Error("expected 'dodone check' in prompt")
	}
	if !strings.Contains(prompt, "dodone status") {
		t.Error("expected 'dodone status' in prompt")
	}
	if !strings.Contains(prompt, "11 Säulen") {
		t.Error("expected '11 Säulen' in prompt")
	}
}
