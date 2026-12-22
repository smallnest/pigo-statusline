package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"pigo-statusline/theme"
)

type segment struct {
	text  string
	color theme.SegmentColor
}

// decodeInput parses stdin JSON into Input.
func decodeInput(data []byte) (*Input, error) {
	var in Input
	if err := json.Unmarshal(data, &in); err != nil {
		return nil, fmt.Errorf("parse statusline payload: %w", err)
	}
	return &in, nil
}

func symbolsFor(charset string) symbolSet {
	if strings.EqualFold(strings.TrimSpace(charset), "text") {
		return textSymbols
	}
	return unicodeSymbols
}

// render mirrors agybar's layout: left group = directory, git, model, context;
// usage/state on the right is unnecessary here because Claude Code's payload
// carries no quota, plan or agent-state fields.
func render(in *Input, cfg Config) string {
	if in == nil {
		in = &Input{}
	}
	if strings.EqualFold(strings.TrimSpace(cfg.Style), "tui") {
		return renderTUI(in, cfg)
	}
	th := cfg.resolveTheme()
	sym := symbolsFor(cfg.Charset)
	compact := in.TerminalWidth > 0 && in.TerminalWidth < cfg.CompactAt

	var mainSegs, usageSegs []segment
	if dir := in.dir(); dir != "" {
		mainSegs = append(mainSegs, segment{text: formatDirPath(dir, cfg.DirStyle), color: th.Directory})
	}
	if gi, ok := gitStatus(in.dir()); ok {
		mainSegs = append(mainSegs, segment{text: formatGit(gi, sym), color: th.Git})
	}
	if cfg.ShowModel {
		if m := formatModel(in, sym); m != "" {
			mainSegs = append(mainSegs, segment{text: m, color: th.Model})
		}
	}
	if cfg.ShowThinking {
		if t := formatThinking(in, sym); t != "" {
			mainSegs = append(mainSegs, segment{text: t, color: th.State})
		}
	}
	if seg, ok := formatContext(in, cfg, th, sym, compact); ok {
		mainSegs = append(mainSegs, seg)
	}
	if usageEnabled(cfg) {
		stats := metricsForInput(in, cfg)
		if seg, ok := formatUsage(in, cfg, th, sym, stats); ok {
			usageSegs = append(usageSegs, seg)
		}
	}
	if len(mainSegs) == 0 && len(usageSegs) == 0 {
		return " "
	}
	if cfg.Multiline && len(mainSegs) > 0 && len(usageSegs) > 0 {
		return renderSegments(mainSegs, cfg.Style, sym) + "\n" + renderSegments(usageSegs, cfg.Style, sym)
	}
	segs := append(append([]segment{}, mainSegs...), usageSegs...)
	return renderSegments(segs, cfg.Style, sym)
}

func formatGit(gi gitInfo, sym symbolSet) string {
	out := sym.branch + " " + gi.Branch
	if gi.Dirty {
		out += " " + sym.dirty
	}
	return out
}

func formatModel(in *Input, sym symbolSet) string {
	name := in.modelName()
	if name == "" {
		return ""
	}
	return sym.model + " " + name
}

func formatThinking(in *Input, sym symbolSet) string {
	if in == nil {
		return ""
	}
	var parts []string
	if in.Thinking != nil && in.Thinking.Enabled != nil {
		if *in.Thinking.Enabled {
			parts = append(parts, "On")
		} else {
			parts = append(parts, "Off")
		}
	}
	if in.Effort != nil {
		if level := strings.TrimSpace(in.Effort.Level); level != "" {
			parts = append(parts, level)
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return sym.thinking + " " + strings.Join(parts, " "+sym.dot+" ")
}

func formatContext(in *Input, cfg Config, th theme.Theme, sym symbolSet, compact bool) (segment, bool) {
	pct, ok := in.ContextWindow.usedPct()
	if !ok {
		return segment{}, false
	}
	col := th.ContextSegmentColor(pct)
	bar := progressBarOnBg(pct, 8, cfg.BarStyle, cfg.Charset, col, sym)
	txt := fmt.Sprintf("%s %s %s%.0f%%%s", sym.context, bar, ansiBoldOn, pct, ansiBoldOff)
	if !compact && in.ContextWindow != nil && in.ContextWindow.ContextWindowSize > 0 {
		if used := in.ContextWindow.currentTokens(); used > 0 {
			txt += fmt.Sprintf(" (%s/%s)", formatCount(used), formatCount(in.ContextWindow.ContextWindowSize))
		}
	}
	if pct >= 90 {
		txt += fmt.Sprintf(" %s%s /compact%s", ansiBoldOn, sym.arrow, ansiBoldOff)
	}
	return segment{text: txt, color: col}, true
}

func usageEnabled(cfg Config) bool {
	return cfg.ShowTokens || cfg.ShowCost || cfg.ShowLastResponse ||
		cfg.ShowDuration || cfg.ShowMessages || cfg.ShowLines
}

func metricsForInput(in *Input, cfg Config) sessionMetrics {
	if in == nil {
		return sessionMetrics{}
	}
	if !cfg.ShowMessages && !cfg.ShowLastResponse && !cfg.ShowCost {
		return sessionMetrics{}
	}
	return readSessionMetrics(in.Transcript)
}

func usageParts(in *Input, cfg Config, sym symbolSet, stats sessionMetrics) []string {
	var parts []string
	if cfg.ShowTokens && in.ContextWindow != nil {
		if inTok, outTok := in.ContextWindow.TotalInputTokens, in.ContextWindow.TotalOutputTokens; inTok > 0 || outTok > 0 {
			parts = append(parts, fmt.Sprintf("%s%s %s%s", sym.tokIn, formatCount(inTok), sym.tokOut, formatCount(outTok)))
		}
	}
	if cfg.ShowCost {
		cost := 0.0
		if in.Cost != nil && in.Cost.TotalCostUSD > 0 {
			cost = in.Cost.TotalCostUSD
		} else if stats.hasCost {
			cost = stats.costUSD
		}
		if cost > 0 {
			parts = append(parts, formatCostUSD(cost))
		}
	}
	if cfg.ShowLastResponse && stats.hasLastResponse {
		parts = append(parts, fmt.Sprintf("%s resp %s", sym.lastResponse, formatResponseSeconds(stats.lastResponseSec)))
	}
	if cfg.ShowDuration && in.Cost != nil && in.Cost.TotalDurationMs != nil && *in.Cost.TotalDurationMs > 0 {
		parts = append(parts, fmt.Sprintf("%s dur %s", sym.duration, formatDurationSeconds(float64(*in.Cost.TotalDurationMs)/1000)))
	}
	if cfg.ShowMessages && stats.hasMessageCount {
		parts = append(parts, fmt.Sprintf("%s msgs %d", sym.messages, stats.messageCount))
	}
	if cfg.ShowLines && in.Cost != nil {
		var lines []string
		if in.Cost.TotalLinesAdded > 0 {
			lines = append(lines, fmt.Sprintf("%s%d", sym.linesAdded, in.Cost.TotalLinesAdded))
		}
		if in.Cost.TotalLinesRemoved > 0 {
			lines = append(lines, fmt.Sprintf("%s%d", sym.linesRemoved, in.Cost.TotalLinesRemoved))
		}
		if len(lines) > 0 {
			parts = append(parts, "lines "+strings.Join(lines, " "))
		}
	}
	return parts
}

func formatCostUSD(cost float64) string {
	if cost < 0.01 {
		return "<$0.01"
	}
	return fmt.Sprintf("$%.2f", cost)
}

func formatUsage(in *Input, cfg Config, th theme.Theme, sym symbolSet, stats sessionMetrics) (segment, bool) {
	parts := usageParts(in, cfg, sym, stats)
	if len(parts) == 0 {
		return segment{}, false
	}
	return segment{text: strings.Join(parts, " "+sym.dot+" "), color: th.Tokens}, true
}

func renderSegments(segs []segment, style string, sym symbolSet) string {
	formatter := ansiColors{truecolor: detectTrueColor()}
	var b strings.Builder
	switch strings.ToLower(strings.TrimSpace(style)) {
	case "powerline", "starship":
		b.WriteString(renderPowerline(segs, formatter, sym))
	case "badge":
		for i, s := range segs {
			if i > 0 {
				b.WriteByte(' ')
			}
			writeBody(&b, s, formatter, " ")
			b.WriteString(ansiReset)
		}
	case "capsule", "pill":
		for i, s := range segs {
			if i > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(formatter.fg(s.color.Bg))
			b.WriteString(sym.capsuleLeft)
			b.WriteString(ansiReset)
			writeBody(&b, s, formatter, " ")
			b.WriteString(ansiReset)
			b.WriteString(formatter.fg(s.color.Bg))
			b.WriteString(sym.capsuleRight)
			b.WriteString(ansiReset)
		}
	default: // minimal
		for _, s := range segs {
			writeBody(&b, s, formatter, " ")
		}
		b.WriteString(ansiReset)
	}
	return b.String()
}

func writeBody(b *strings.Builder, s segment, c ansiColors, pad string) {
	b.WriteString(c.bg(s.color.Bg))
	b.WriteString(c.fg(s.color.Fg))
	if s.color.Bold {
		b.WriteString(ansiBoldOn)
	}
	b.WriteString(pad)
	b.WriteString(s.text)
	b.WriteString(pad)
	if s.color.Bold {
		b.WriteString(ansiBoldOff)
	}
}

func renderPowerline(segs []segment, c ansiColors, sym symbolSet) string {
	var b strings.Builder
	for i, s := range segs {
		writeBody(&b, s, c, " ")
		b.WriteString(ansiReset)
		if i+1 < len(segs) {
			b.WriteString(c.bg(segs[i+1].color.Bg))
			b.WriteString(c.fg(s.color.Bg))
			b.WriteString(sym.powerlineRight)
		} else {
			b.WriteString(c.fg(s.color.Bg))
			b.WriteString(sym.powerlineRight)
			b.WriteString(ansiReset)
		}
	}
	return b.String()
}

func formatDirPath(dir, style string) string {
	if dir == "" {
		return ""
	}
	cleaned := filepath.Clean(dir)
	switch strings.ToLower(strings.TrimSpace(style)) {
	case "basename":
		return filepath.Base(cleaned)
	case "full":
		return collapseHome(cleaned)
	case "fish":
		return fishPath(collapseHome(cleaned))
	default:
		return shortenPath(cleaned)
	}
}

func collapseHome(p string) string {
	home, err := os.UserHomeDir()
	if err == nil && home != "" && strings.HasPrefix(p, home) {
		rest := strings.TrimPrefix(p, home)
		if rest == "" || strings.HasPrefix(rest, string(filepath.Separator)) {
			return "~" + rest
		}
	}
	return p
}

func fishPath(p string) string {
	sep := string(filepath.Separator)
	parts := strings.Split(p, sep)
	if len(parts) <= 1 {
		return p
	}
	for i := 0; i < len(parts)-1; i++ {
		part := parts[i]
		if part == "" || part == "~" {
			continue
		}
		if strings.HasPrefix(part, ".") && len([]rune(part)) > 1 {
			parts[i] = string([]rune(part)[:2])
		} else {
			parts[i] = string([]rune(part)[:1])
		}
	}
	return strings.Join(parts, sep)
}

func shortenPath(p string) string {
	p = collapseHome(p)
	parts := strings.Split(filepath.Clean(p), string(filepath.Separator))
	if len(parts) <= 3 {
		return p
	}
	return filepath.Join(parts[0], "…", parts[len(parts)-2], parts[len(parts)-1])
}

func formatCount(n int64) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1_000_000)
	case n >= 1_000:
		return fmt.Sprintf("%.1fk", float64(n)/1_000)
	default:
		return fmt.Sprintf("%d", n)
	}
}
