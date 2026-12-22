package main

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"pigo-statusline/theme"
)

const wsGuard = "\x1b[0m"

func tuiFg(c theme.RGB, s string) string {
	colors := ansiColors{truecolor: detectTrueColor()}
	return colors.fg(c) + s + ansiReset
}

func tuiFgBold(c theme.RGB, s string) string {
	return ansiBoldOn + tuiFg(c, s)
}

// renderTUI draws agybar's boxed panel for the tui style using the fields
// available in Claude Code's payload.
func renderTUI(in *Input, cfg Config) string {
	if in == nil {
		in = &Input{}
	}
	th := cfg.resolveTheme()
	sym := symbolsFor(cfg.Charset)
	b := sym.box

	panelWidth := 76
	if in.TerminalWidth > 0 {
		panelWidth = in.TerminalWidth
		if panelWidth < 36 {
			panelWidth = 36
		}
		if panelWidth > 96 {
			panelWidth = 96
		}
	}
	innerWidth := panelWidth - 2
	contentWidth := innerWidth - 2
	if contentWidth < 0 {
		contentWidth = 0
	}
	narrow := panelWidth < 55
	compact := in.TerminalWidth > 0 && in.TerminalWidth < cfg.CompactAt

	var rows []string
	rows = append(rows, tuiTitleRow(in, cfg, th, sym, b, innerWidth))
	if row := tuiContextRow(in, cfg, th, sym, contentWidth, compact); row != "" {
		rows = append(rows, tuiContentRow(b, th.Border, row, innerWidth))
	}
	var stats sessionMetrics
	if usageEnabled(cfg) {
		stats = metricsForInput(in, cfg)
	}
	if row := tuiMetricsRow(in, cfg, th, sym, stats); row != "" {
		rows = append(rows, tuiContentRow(b, th.Border, row, innerWidth))
	}
	if !compact {
		leftBottom := tuiBottomLeft(in, cfg, th, sym)
		rightBottom := tuiBottomRight(in, th, sym)
		if leftBottom != "" || rightBottom != "" {
			rows = append(rows, tuiFg(th.Border, b.teeLeft+strings.Repeat(b.horizontal, innerWidth)+b.teeRight))
			if narrow && leftBottom != "" && rightBottom != "" {
				rows = append(rows, tuiContentRow(b, th.Border, leftBottom, innerWidth))
				rows = append(rows, tuiContentRow(b, th.Border, rightBottom, innerWidth))
			} else {
				rows = append(rows, tuiContentRow(b, th.Border, spreadTwo(leftBottom, rightBottom, contentWidth), innerWidth))
			}
		}
	}
	rows = append(rows, tuiFg(th.Border, b.bottomLeft+strings.Repeat(b.horizontal, innerWidth)+b.bottomRight))

	for i, r := range rows {
		rows[i] = wsGuard + r
	}
	return strings.Join(rows, "\n")
}

func tuiTitleRow(in *Input, cfg Config, th theme.Theme, sym symbolSet, b boxChars, innerWidth int) string {
	var titleParts []string
	if model := formatModel(in, sym); model != "" {
		titleParts = append(titleParts, tuiFgBold(th.TuiFg(th.Model), model))
	}
	if cfg.ShowThinking {
		if thinking := formatThinking(in, sym); thinking != "" {
			titleParts = append(titleParts, tuiFg(th.TuiFg(th.State), thinking))
		}
	}
	leftPart := ""
	if len(titleParts) > 0 {
		leftPart = " " + strings.Join(titleParts, "  ") + " "
	}
	if leftPart == "" {
		return tuiFg(th.Border, b.topLeft+strings.Repeat(b.horizontal, innerWidth)+b.topRight)
	}
	leftLen := visibleLen(leftPart)
	if leftLen+2 > innerWidth {
		maxLeft := innerWidth - 2
		if maxLeft < 0 {
			maxLeft = 0
		}
		leftPart = truncateANSI(leftPart, maxLeft)
		leftLen = visibleLen(leftPart)
	}
	midCount := innerWidth - 1 - leftLen - 1
	if midCount < 0 {
		midCount = 0
	}
	return tuiFg(th.Border, b.topLeft+b.horizontal) + leftPart +
		tuiFg(th.Border, strings.Repeat(b.horizontal, midCount)) +
		tuiFg(th.Border, b.horizontal+b.topRight)
}

func tuiContentRow(b boxChars, borderCol theme.RGB, content string, innerWidth int) string {
	maxContent := innerWidth - 2
	if maxContent < 0 {
		maxContent = 0
	}
	clipped := truncateANSI(content, maxContent)
	padded := padRight(clipped, maxContent)
	return tuiFg(borderCol, b.vertical) + " " + padded + " " + tuiFg(borderCol, b.vertical)
}

func tuiContextRow(in *Input, cfg Config, th theme.Theme, sym symbolSet, contentWidth int, compact bool) string {
	pct, ok := in.ContextWindow.usedPct()
	if !ok {
		return ""
	}
	labelText := sym.context + " Context"
	if compact {
		labelText = sym.context
	}
	label := tuiFg(th.TuiFg(th.Context), labelText)
	pctStr := tuiFgBold(th.UsageColor(pct), fmt.Sprintf("%.0f%%", pct))

	suffix := pctStr
	if !compact && in.ContextWindow != nil && in.ContextWindow.ContextWindowSize > 0 {
		if used := in.ContextWindow.currentTokens(); used > 0 {
			suffix += " " + tuiFg(th.Muted, fmt.Sprintf("(%s/%s)", formatCount(used), formatCount(in.ContextWindow.ContextWindowSize)))
		}
	}
	if pct >= 90 {
		suffix += " " + tuiFgBold(th.Crit, sym.arrow+" /compact")
	}

	fixedWidth := visibleLen(label) + 1 + 1 + visibleLen(suffix)
	barWidth := contentWidth - fixedWidth
	if barWidth > 28 {
		barWidth = 28
	}
	if barWidth < 6 {
		barWidth = 6
	}
	seg := th.ContextSegmentColor(pct)
	barSeg := theme.SegmentColor{Bg: th.Muted, Fg: th.TuiFg(seg)}
	bar := progressBarOnBg(pct, barWidth, cfg.BarStyle, cfg.Charset, barSeg, sym)
	return label + " " + bar + " " + suffix
}

func tuiMetricsRow(in *Input, cfg Config, th theme.Theme, sym symbolSet, stats sessionMetrics) string {
	parts := usageParts(in, cfg, sym, stats)
	if len(parts) == 0 {
		return ""
	}
	colored := make([]string, len(parts))
	for i, p := range parts {
		colored[i] = tuiFg(th.TuiFg(th.Tokens), p)
	}
	return strings.Join(colored, " "+tuiFg(th.Muted, sym.dot)+" ")
}

func tuiBottomLeft(in *Input, cfg Config, th theme.Theme, sym symbolSet) string {
	if dir := in.dir(); dir != "" {
		return tuiFg(th.TuiFg(th.Directory), formatDirPath(dir, cfg.DirStyle))
	}
	return ""
}

func tuiBottomRight(in *Input, th theme.Theme, sym symbolSet) string {
	if gi, ok := gitStatus(in.dir()); ok {
		return tuiFg(th.TuiFg(th.Git), formatGit(gi, sym))
	}
	return ""
}

// stripANSISeq removes ANSI CSI escape sequences for width calculations.
func stripANSISeq(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	inEsc := false
	for i := 0; i < len(s); i++ {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			inEsc = true
			i++
			continue
		}
		if inEsc {
			if (s[i] >= 'A' && s[i] <= 'Z') || (s[i] >= 'a' && s[i] <= 'z') {
				inEsc = false
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func visibleLen(s string) int {
	return utf8.RuneCountInString(stripANSISeq(s))
}

func truncateANSI(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if visibleLen(s) <= maxWidth {
		return s
	}
	var b strings.Builder
	vis := 0
	limit := maxWidth - 1
	for i := 0; i < len(s); {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) {
				if (s[j] >= 'A' && s[j] <= 'Z') || (s[j] >= 'a' && s[j] <= 'z') {
					j++
					break
				}
				j++
			}
			b.WriteString(s[i:j])
			i = j
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if vis >= limit {
			b.WriteRune('…')
			b.WriteString(ansiReset)
			return b.String()
		}
		b.WriteRune(r)
		vis++
		i += size
	}
	return b.String()
}

func padRight(s string, width int) string {
	v := visibleLen(s)
	if v >= width {
		return s
	}
	return s + strings.Repeat(" ", width-v)
}

func spreadTwo(left, right string, totalWidth int) string {
	if right == "" {
		return left
	}
	if left == "" {
		return right
	}
	leftW := visibleLen(left)
	rightW := visibleLen(right)
	gap := totalWidth - leftW - rightW
	if gap < 2 {
		return left + "  " + right
	}
	return left + strings.Repeat(" ", gap) + right
}
