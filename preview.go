package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"pigo-statusline/theme"
)

// demoPayloads returns the standard and high-usage demo inputs for preview.
func demoPayloads() (normal, high *Input) {
	cwd, err := os.Getwd()
	if err != nil || cwd == "" {
		cwd = "/tmp/pigo-statusline-demo"
	}
	normal = &Input{
		Workspace: &WorkspaceInfo{CurrentDir: cwd},
		Model:     &ModelInfo{DisplayName: "Claude Opus"},
		Thinking:  &ThinkingInfo{Enabled: ptrBool(true)},
		Effort:    &EffortInfo{Level: "medium"},
		ContextWindow: &ContextWindow{
			TotalInputTokens:  92400,
			TotalOutputTokens: 11600,
			ContextWindowSize: 200000,
			UsedPercentage:    ptrFloat(52),
		},
		Cost: &CostInfo{
			TotalDurationMs:   ptrInt64(312000),
			TotalLinesAdded:   124,
			TotalLinesRemoved: 18,
		},
		TerminalWidth: 120,
	}
	high = &Input{
		Workspace: &WorkspaceInfo{CurrentDir: cwd},
		Model:     &ModelInfo{DisplayName: "Claude Sonnet"},
		Thinking:  &ThinkingInfo{Enabled: ptrBool(true)},
		Effort:    &EffortInfo{Level: "high"},
		ContextWindow: &ContextWindow{
			TotalInputTokens:  168000,
			TotalOutputTokens: 18500,
			ContextWindowSize: 200000,
			UsedPercentage:    ptrFloat(93),
		},
		Cost: &CostInfo{
			TotalDurationMs:   ptrInt64(3720000),
			TotalLinesAdded:   860,
			TotalLinesRemoved: 135,
		},
		TerminalWidth: 120,
	}
	return normal, high
}

func ptrFloat(v float64) *float64 { return &v }

func ptrInt64(v int64) *int64 { return &v }

func ptrBool(v bool) *bool { return &v }

// renderPreview builds the full preview output for the resolved config.
func renderPreview(cfg Config, styleGiven bool) string {
	var b strings.Builder
	demoNormal, demoHigh := demoPayloads()

	fmt.Fprintf(&b, "\x1b[1m=== pigo-statusline preview (theme=%s, style=%s, charset=%s, bar=%s) ===\x1b[0m\n\n",
		cfg.Theme, cfg.Style, cfg.Charset, cfg.BarStyle)

	fmt.Fprintf(&b, "\x1b[1mStyles (theme: %s)\x1b[0m\n", cfg.Theme)
	for _, st := range ValidStyles() {
		c := cfg
		c.Style = st
		fmt.Fprintf(&b, "\x1b[2m── style: %s ──\x1b[0m\n", st)
		fmt.Fprintln(&b, render(demoNormal, c))
		fmt.Fprintln(&b)
	}

	themePreviewStyle := "starship"
	if styleGiven {
		themePreviewStyle = cfg.Style
	}
	fmt.Fprintf(&b, "\x1b[1mThemes (style: %s)\x1b[0m\n", themePreviewStyle)
	for _, name := range theme.Names() {
		c := cfg
		c.Theme = name
		c.Style = themePreviewStyle
		tag := ""
		if theme.Get(name).IsLight {
			tag = " (light)"
		}
		fmt.Fprintf(&b, "\x1b[2m── theme: %s%s ──\x1b[0m\n", name, tag)
		fmt.Fprintln(&b, render(demoNormal, c))
		fmt.Fprintln(&b)
	}

	fmt.Fprintf(&b, "\x1b[2m── high usage warning (>90%%) · theme: %s · style: %s ──\x1b[0m\n", cfg.Theme, cfg.Style)
	fmt.Fprintln(&b, render(demoHigh, cfg))
	fmt.Fprintln(&b)

	compactWidth := cfg.CompactAt - 16
	if compactWidth < 1 {
		compactWidth = 1
	}
	narrow := *demoNormal
	narrow.TerminalWidth = compactWidth
	fmt.Fprintf(&b, "\x1b[2m── compact mode (narrow terminal <%d cols) · theme: %s · style: %s ──\x1b[0m\n", cfg.CompactAt, cfg.Theme, cfg.Style)
	fmt.Fprintln(&b, render(&narrow, cfg))
	fmt.Fprintln(&b)

	fmt.Fprintf(&b, "\x1b[1mProgress Bar Styles (theme: %s)\x1b[0m\n", cfg.Theme)
	pal := cfg.resolveTheme()
	sym := symbolsFor(cfg.Charset)
	for _, bs := range ValidBarStyles() {
		bar := func(pct float64) string {
			return progressBarOnBg(pct, 10, bs, cfg.Charset, pal.Context, sym)
		}
		fmt.Fprintf(&b, "  %-8s %s 4%%   %s 52%%   %s 93%%\n",
			bs, bar(4), bar(52), bar(93))
	}
	fmt.Fprintln(&b)
	return b.String()
}

func runPreview(opts cliOptions, stdout, stderr io.Writer) int {
	cfg, err := resolveConfig(opts)
	if err != nil {
		fmt.Fprintf(stderr, "pigo-statusline: %v\n", err)
		return 1
	}
	fmt.Fprint(stdout, renderPreview(cfg, opts.styleSet))
	return 0
}
