package statusline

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

func TestRenderPowerlineLayout(t *testing.T) {
	in := &Input{
		Dir:           "/nonexistent/projects/treeline-downhill",
		GitBranch:     "master",
		GitDirty:      true,
		Model:         "medium",
		HasContext:    true,
		ContextPct:    23,
		ContextTokens: 45100,
		WindowSize:    200000,
		TerminalWidth: 160,
	}
	plain := stripANSI(Render(in, DefaultConfig()))
	for _, want := range []string{"treeline-downhill", "⎇ master ●", "✦ medium", "◔", "23%", "(45.1k/200.0k)"} {
		if !strings.Contains(plain, want) {
			t.Errorf("render %q missing %q", plain, want)
		}
	}
	if !strings.Contains(plain, "\ue0b0") {
		t.Errorf("expected powerline separator, got %q", plain)
	}
}

func TestRenderHidesUnknownSegments(t *testing.T) {
	plain := stripANSI(Render(&Input{Dir: "/x"}, DefaultConfig()))
	if strings.Contains(plain, "⎇") || strings.Contains(plain, "✦") || strings.Contains(plain, "◔") {
		t.Errorf("unset git/model/context should be omitted: %q", plain)
	}
}
