package main

import (
	"strings"
	"testing"
)

func TestRenderThinkingAndEffort(t *testing.T) {
	cases := []struct {
		name     string
		thinking *ThinkingInfo
		effort   *EffortInfo
		want     string
	}{
		{"on and effort", &ThinkingInfo{Enabled: ptrBool(true)}, &EffortInfo{Level: "medium"}, "✦ On · medium"},
		{"off and effort", &ThinkingInfo{Enabled: ptrBool(false)}, &EffortInfo{Level: "high"}, "✦ Off · high"},
		{"enabled only", &ThinkingInfo{Enabled: ptrBool(true)}, nil, "✦ On"},
		{"effort only", nil, &EffortInfo{Level: "xhigh"}, "✦ xhigh"},
		{"empty", &ThinkingInfo{}, &EffortInfo{Level: "  "}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := &Input{
				Model:    &ModelInfo{DisplayName: "Claude Opus"},
				Thinking: tc.thinking,
				Effort:   tc.effort,
			}
			plain := stripANSI(render(in, defaultConfig()))
			if tc.want == "" {
				if strings.Count(plain, "✦") != 1 {
					t.Errorf("expected only the model glyph, got %q", plain)
				}
				return
			}
			if !strings.Contains(plain, tc.want) {
				t.Errorf("plain output %q missing %q", plain, tc.want)
			}
		})
	}
}

func TestThinkingSegmentToggleAndTextCharset(t *testing.T) {
	in := &Input{
		Model:    &ModelInfo{DisplayName: "m"},
		Thinking: &ThinkingInfo{Enabled: ptrBool(true)},
		Effort:   &EffortInfo{Level: "medium"},
	}

	cfg := defaultConfig()
	cfg.ShowThinking = false
	if plain := stripANSI(render(in, cfg)); strings.Contains(plain, "On") || strings.Contains(plain, "medium") {
		t.Errorf("disabled thinking segment should be hidden: %q", plain)
	}

	cfg = defaultConfig()
	cfg.Charset = "text"
	if plain := stripANSI(render(in, cfg)); !strings.Contains(plain, "T On | medium") {
		t.Errorf("text charset output %q missing %q", plain, "T On | medium")
	}
}

func TestTUIIncludesThinking(t *testing.T) {
	cfg := defaultConfig()
	cfg.Style = "tui"
	in := &Input{
		Model:         &ModelInfo{DisplayName: "Claude Opus"},
		Thinking:      &ThinkingInfo{Enabled: ptrBool(true)},
		Effort:        &EffortInfo{Level: "medium"},
		TerminalWidth: 120,
	}
	plain := stripANSI(render(in, cfg))
	if !strings.Contains(plain, "Claude Opus") || !strings.Contains(plain, "✦ On · medium") {
		t.Errorf("tui title missing thinking segment:\n%s", plain)
	}
}
