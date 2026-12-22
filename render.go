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

	var segs []segment
	if dir := in.dir(); dir != "" {
		segs = append(segs, segment{text: formatDirPath(dir, cfg.DirStyle), color: th.Directory})
	}
	if gi, ok := gitStatus(in.dir()); ok {
		segs = append(segs, segment{text: formatGit(gi, sym), color: th.Git})
	}
	if cfg.ShowModel {
		if m := formatModel(in, sym); m != "" {
			segs = append(segs, segment{text: m, color: th.Model})
		}
	}
	if seg, ok := formatContext(in, cfg, th, sym, compact); ok {
		segs = append(segs, seg)
	}
	if cfg.ShowTokens || cfg.ShowCost {
		if seg, ok := formatUsage(in, cfg, th, sym); ok {
			segs = append(segs, seg)
		}
	}
	if len(segs) == 0 {
		return " "
	}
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

func formatUsage(in *Input, cfg Config, th theme.Theme, sym symbolSet) (segment, bool) {
	var parts []string
	if cfg.ShowTokens && in.ContextWindow != nil {
		if inTok, outTok := in.ContextWindow.TotalInputTokens, in.ContextWindow.TotalOutputTokens; inTok > 0 || outTok > 0 {
			parts = append(parts, fmt.Sprintf("%s%s %s%s", sym.tokIn, formatCount(inTok), sym.tokOut, formatCount(outTok)))
		}
	}
	if cfg.ShowCost && in.Cost != nil && in.Cost.TotalCostUSD > 0 {
		parts = append(parts, fmt.Sprintf("$%.2f", in.Cost.TotalCostUSD))
	}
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
