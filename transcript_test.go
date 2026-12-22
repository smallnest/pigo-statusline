package main

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTranscript(t *testing.T, lines []string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "session.jsonl")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReadSessionMetricsFromTranscript(t *testing.T) {
	path := writeTranscript(t, []string{
		`{"type":"user","timestamp":"2026-12-22T10:00:00Z","message":{"role":"user","content":"first prompt"}}`,
		`{"type":"assistant","timestamp":"2026-12-22T10:00:02.500Z","requestId":"req-1","message":{"id":"msg-1","role":"assistant","model":"claude-sonnet-4-5","usage":{"input_tokens":100000,"output_tokens":10000,"cache_read_input_tokens":100000,"cache_creation_input_tokens":20000}}}`,
		`{"type":"assistant","timestamp":"2026-12-22T10:00:02.500Z","requestId":"req-1","message":{"id":"msg-1","role":"assistant","model":"claude-sonnet-4-5","usage":{"input_tokens":100000,"output_tokens":10000,"cache_read_input_tokens":100000,"cache_creation_input_tokens":20000}}}`,
		`{"type":"user","timestamp":"2026-12-22T10:00:03Z","message":{"role":"user","content":[{"type":"tool_result","content":"ok"}]}}`,
		`{"type":"user","timestamp":"2026-12-22T10:00:04Z","isMeta":true,"message":{"role":"user","content":"injected"}}`,
		`{"type":"assistant","timestamp":"2026-12-22T10:00:05Z","isSidechain":true,"message":{"id":"side","role":"assistant","usage":{"input_tokens":999999,"output_tokens":999999}}}`,
		`{"type":"user","timestamp":"2026-12-22T10:00:10Z","message":{"role":"user","content":"second prompt"}}`,
		`{"type":"assistant","timestamp":"2026-12-22T10:00:11.200Z","requestId":"req-2","message":{"id":"msg-2","role":"assistant","model":"group/smart-nacn","usage":{"input_tokens":1000,"output_tokens":100}}}`,
	})

	m := readSessionMetrics(path)
	if !m.hasMessageCount || m.messageCount != 2 {
		t.Fatalf("messageCount = %d (has=%v), want 2", m.messageCount, m.hasMessageCount)
	}
	if !m.hasLastResponse || math.Abs(m.lastResponseSec-1.2) > 0.001 {
		t.Fatalf("lastResponseSec = %v (has=%v), want 1.2", m.lastResponseSec, m.hasLastResponse)
	}
	if !m.hasCost || math.Abs(m.costUSD-0.555) > 0.0001 {
		t.Fatalf("costUSD = %v (has=%v), want 0.555", m.costUSD, m.hasCost)
	}
}

func TestRenderMetricsSegments(t *testing.T) {
	path := writeTranscript(t, []string{
		`{"type":"user","timestamp":"2026-12-22T10:00:00Z","message":{"role":"user","content":"hi"}}`,
		`{"type":"assistant","timestamp":"2026-12-22T10:00:01.200Z","message":{"id":"m","role":"assistant","usage":{"input_tokens":10,"output_tokens":5}}}`,
		`{"type":"user","timestamp":"2026-12-22T10:00:05Z","message":{"role":"user","content":"again"}}`,
	})
	in := &Input{
		Workspace: &WorkspaceInfo{CurrentDir: "/nonexistent/project"},
		Model:     &ModelInfo{DisplayName: "Claude Sonnet"},
		Cost: &CostInfo{
			TotalDurationMs:   ptrInt64(125000),
			TotalLinesAdded:   12,
			TotalLinesRemoved: 3,
		},
		Transcript:    path,
		TerminalWidth: 200,
	}
	plain := stripANSI(render(in, defaultConfig()))
	for _, want := range []string{"Δ resp 1.2s", "⧗ dur 2m", "◆ msgs 2", "lines +12 -3"} {
		if !strings.Contains(plain, want) {
			t.Errorf("plain output %q missing %q", plain, want)
		}
	}
	if strings.Contains(plain, "$") {
		t.Errorf("cost should stay hidden by default: %q", plain)
	}
}

func TestRenderMetricsTogglesAndCostFallback(t *testing.T) {
	path := writeTranscript(t, []string{
		`{"type":"user","timestamp":"2026-12-22T10:00:00Z","message":{"role":"user","content":"hi"}}`,
		`{"type":"assistant","timestamp":"2026-12-22T10:00:02Z","requestId":"req-1","message":{"id":"msg-1","role":"assistant","model":"claude-sonnet-4-5","usage":{"input_tokens":100000}}}`,
	})
	in := &Input{
		Cost: &CostInfo{
			TotalDurationMs:   ptrInt64(61000),
			TotalLinesAdded:   4,
			TotalLinesRemoved: 1,
		},
		Transcript:    path,
		TerminalWidth: 200,
	}

	cfg := defaultConfig()
	cfg.ShowCost = true
	plain := stripANSI(render(in, cfg))
	for _, want := range []string{"$0.30", "Δ resp 2.0s", "⧗ dur 1m", "◆ msgs 1", "lines +4 -1"} {
		if !strings.Contains(plain, want) {
			t.Errorf("plain output %q missing %q", plain, want)
		}
	}

	in.Cost.TotalCostUSD = 1.5
	plain = stripANSI(render(in, cfg))
	if !strings.Contains(plain, "$1.50") || strings.Contains(plain, "$0.30") {
		t.Errorf("payload cost should win over transcript estimate: %q", plain)
	}

	cfg.ShowCost = false
	cfg.ShowLastResponse = false
	cfg.ShowDuration = false
	cfg.ShowMessages = false
	cfg.ShowLines = false
	plain = stripANSI(render(in, cfg))
	for _, unwanted := range []string{"$", "Δ", "⧗", "◆", "+4", "-1"} {
		if strings.Contains(plain, unwanted) {
			t.Errorf("disabled metrics should be dropped, found %q in %q", unwanted, plain)
		}
	}
}

func TestMultilineSplitsUsageOntoSecondLine(t *testing.T) {
	path := writeTranscript(t, []string{
		`{"type":"user","timestamp":"2026-12-22T10:00:00Z","message":{"role":"user","content":"hi"}}`,
		`{"type":"assistant","timestamp":"2026-12-22T10:00:01.500Z","message":{"id":"m","role":"assistant"}}`,
	})
	in := &Input{
		Workspace:     &WorkspaceInfo{CurrentDir: "/nonexistent/project"},
		Model:         &ModelInfo{DisplayName: "Claude Opus"},
		Thinking:      &ThinkingInfo{Enabled: ptrBool(true)},
		Effort:        &EffortInfo{Level: "medium"},
		ContextWindow: &ContextWindow{UsedPercentage: ptr(52), ContextWindowSize: 200000},
		Cost: &CostInfo{
			TotalCostUSD:      0.5,
			TotalDurationMs:   ptrInt64(5000),
			TotalLinesAdded:   2,
			TotalLinesRemoved: 1,
		},
		Transcript:    path,
		TerminalWidth: 200,
	}
	cfg := defaultConfig()
	cfg.ShowTokens = true
	cfg.ShowCost = true

	lines := strings.Split(stripANSI(render(in, cfg)), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d:\n%s", len(lines), strings.Join(lines, "\n"))
	}
	line1, line2 := lines[0], lines[1]
	for _, want := range []string{"Claude Opus", "✦ On · medium", "52%"} {
		if !strings.Contains(line1, want) {
			t.Errorf("line 1 %q missing %q", line1, want)
		}
	}
	for _, unwanted := range []string{"$0.50", "Δ resp", "⧗ dur", "◆ msgs", "lines"} {
		if strings.Contains(line1, unwanted) {
			t.Errorf("line 1 %q should not contain usage %q", line1, unwanted)
		}
	}
	for _, want := range []string{"$0.50", "Δ resp 1.5s", "⧗ dur 5s", "◆ msgs 1", "lines +2 -1"} {
		if !strings.Contains(line2, want) {
			t.Errorf("line 2 %q missing %q", line2, want)
		}
	}

	cfg.Multiline = false
	single := stripANSI(render(in, cfg))
	if strings.Contains(single, "\n") {
		t.Fatalf("multiline=false should keep one line: %q", single)
	}
	if !strings.Contains(single, "Claude Opus") || !strings.Contains(single, "Δ resp 1.5s") {
		t.Errorf("single line missing segments: %q", single)
	}
}

func TestTextCharsetMetricSymbols(t *testing.T) {
	path := writeTranscript(t, []string{
		`{"type":"user","timestamp":"2026-12-22T10:00:00Z","message":{"role":"user","content":"hi"}}`,
		`{"type":"assistant","timestamp":"2026-12-22T10:00:01Z","message":{"id":"m","role":"assistant"}}`,
	})
	cfg := defaultConfig()
	cfg.Charset = "text"
	in := &Input{
		Cost:       &CostInfo{TotalDurationMs: ptrInt64(5000), TotalLinesAdded: 2, TotalLinesRemoved: 1},
		Transcript: path,
	}
	plain := stripANSI(render(in, cfg))
	for _, want := range []string{"L resp 1.0s", "T dur 5s", "# msgs 1", "lines +2 -1"} {
		if !strings.Contains(plain, want) {
			t.Errorf("text output %q missing %q", plain, want)
		}
	}
}
