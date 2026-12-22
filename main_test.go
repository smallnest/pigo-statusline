package main

import (
	"strings"
	"testing"
)

func stripANSI(s string) string {
	for {
		i := strings.Index(s, "\x1b[")
		if i < 0 {
			return s
		}
		j := strings.IndexByte(s[i:], 'm')
		if j < 0 {
			return s
		}
		s = s[:i] + s[i+j+1:]
	}
}

func TestRenderSingleLine(t *testing.T) {
	in := &Input{
		Workspace:     &WorkspaceInfo{CurrentDir: "/nonexistent/treeline-downhill"},
		Model:         &ModelInfo{DisplayName: "medium"},
		ContextWindow: &ContextWindow{UsedPercentage: ptr(23), ContextWindowSize: 200000},
		TerminalWidth: 160,
	}
	out := render(in, defaultConfig())
	if strings.Contains(out, "\n") {
		t.Fatalf("expected single line, got %q", stripANSI(out))
	}
	plain := stripANSI(out)
	for _, want := range []string{"treeline-downhill", "medium", "23%"} {
		if !strings.Contains(plain, want) {
			t.Errorf("plain output %q missing %q", plain, want)
		}
	}
}

func TestRenderTextCharset(t *testing.T) {
	cfg := defaultConfig()
	cfg.Charset = "text"
	in := &Input{Workspace: &WorkspaceInfo{CurrentDir: "/nonexistent/x"}, Model: &ModelInfo{DisplayName: "m"}}
	plain := stripANSI(render(in, cfg))
	if !strings.Contains(plain, "|") {
		t.Errorf("text charset should use ASCII separators, got %q", plain)
	}
}

func TestCompactBelowThreshold(t *testing.T) {
	in := &Input{
		Workspace:     &WorkspaceInfo{CurrentDir: "/nonexistent/x"},
		Model:         &ModelInfo{DisplayName: "m"},
		ContextWindow: &ContextWindow{UsedPercentage: ptr(50), ContextWindowSize: 200000, TotalInputTokens: 100000},
		TerminalWidth: 60,
	}
	plain := stripANSI(render(in, defaultConfig()))
	if strings.Contains(plain, "(100.0k/200.0k)") {
		t.Errorf("compact mode should drop token details, got %q", plain)
	}
}

func TestContextEscalatesAtNinetyPercent(t *testing.T) {
	in := &Input{ContextWindow: &ContextWindow{UsedPercentage: ptr(95)}}
	plain := stripANSI(render(in, defaultConfig()))
	if !strings.Contains(plain, "/compact") {
		t.Errorf("expected /compact hint at 95%%, got %q", plain)
	}
}

func TestDefaultConfigPath(t *testing.T) {
	t.Setenv("HOME", "/tmp/pigo-home")
	if got, want := defaultConfigPath(), "/tmp/pigo-home/.config/pigo/pigo-statusline.json"; got != want {
		t.Errorf("defaultConfigPath() = %q, want %q", got, want)
	}
}

func ptr(v float64) *float64 { return &v }
