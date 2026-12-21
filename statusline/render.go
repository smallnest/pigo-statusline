package statusline

import (
	"fmt"
	"os"
	"strings"
)

// Input is the render input for the shared powerline layout. It mirrors the
// fields pigo-statusline consumes from Claude Code's stdin payload so callers
// (the CLI and pigo's TUI status bar) can both feed the same renderer.
type Input struct {
	Dir           string
	GitBranch     string
	GitDirty      bool
	Model         string
	ContextPct    float64 // 0..100, valid only when HasContext
	HasContext    bool
	ContextTokens int64 // current tokens in context, 0 = unknown
	WindowSize    int64 // context window size, 0 = unknown
	TerminalWidth int
}

// Config controls the renderer. Defaults match pigo-statusline.
type Config struct {
	Style      string
	Theme      string
	BarStyle   string
	Charset    string
	DirStyle   string
	CompactAt  int
	ShowModel  bool
	ShowTokens bool
	ShowCost   bool
	Colors     map[string]SegmentOverride
}

// DefaultConfig returns the pigo-statusline defaults.
func DefaultConfig() Config {
	return Config{
		Style:     "powerline",
		Theme:     "dark",
		BarStyle:  "blocks",
		Charset:   "unicode",
		DirStyle:  "short",
		CompactAt: 88,
		ShowModel: true,
	}
}

// ResolveTheme returns the theme named by cfg, falling back to dark and
// applying per-segment overrides.
func (cfg Config) ResolveTheme() Theme {
	base := cfg.Theme
	if strings.EqualFold(strings.TrimSpace(base), "custom") {
		base = "dark"
	}
	th := Get(base)
	if len(cfg.Colors) > 0 {
		th = ApplyOverrides(th, cfg.Colors)
	}
	return th
}

// Segment is one colored block in the rendered statusline.
type Segment struct {
	Text  string
	Color SegmentColor
}

// Render builds the powerline row: directory, git, model, context. The
// layout follows agybar: assets on the left, usage on the right. A payload
// without any visible fields renders a single space.
func Render(in *Input, cfg Config) string {
	if in == nil {
		in = &Input{}
	}
	th := cfg.ResolveTheme()
	sym := symbolsFor(cfg.Charset)
	compact := in.TerminalWidth > 0 && in.TerminalWidth < cfg.CompactAt

	segs := BuildSegments(in, cfg, th, sym, compact)
	if len(segs) == 0 {
		return " "
	}
	return RenderSegments(segs, cfg.Style, sym, DetectTrueColor())
}

// BuildSegments assembles the visible segments in display order.
func BuildSegments(in *Input, cfg Config, th Theme, sym symbolSet, compact bool) []Segment {
	var segs []Segment
	if dir := formatDirPath(in.Dir, cfg.DirStyle); dir != "" {
		segs = append(segs, Segment{Text: dir, Color: th.Directory})
	}
	if in.GitBranch != "" {
		text := sym.branch + " " + in.GitBranch
		if in.GitDirty {
			text += " " + sym.dirty
		}
		segs = append(segs, Segment{Text: text, Color: th.Git})
	}
	if cfg.ShowModel && in.Model != "" {
		segs = append(segs, Segment{Text: sym.model + " " + in.Model, Color: th.Model})
	}
	if seg, ok := formatContext(in, cfg, th, sym, compact); ok {
		segs = append(segs, seg)
	}
	return segs
}

func formatContext(in *Input, cfg Config, th Theme, sym symbolSet, compact bool) (Segment, bool) {
	if !in.HasContext {
		return Segment{}, false
	}
	pct := clampPct(in.ContextPct)
	col := th.ContextSegmentColor(pct)
	bar := ProgressBarOnBg(pct, 8, cfg.BarStyle, cfg.Charset, col, sym)
	txt := fmt.Sprintf("%s %s %s%.0f%%%s", sym.context, bar, ansiBoldOn, pct, ansiBoldOff)
	if !compact && in.WindowSize > 0 && in.ContextTokens > 0 {
		txt += fmt.Sprintf(" (%s/%s)", formatCount(in.ContextTokens), formatCount(in.WindowSize))
	}
	if pct >= 90 {
		txt += fmt.Sprintf(" %s%s /compact%s", ansiBoldOn, sym.arrow, ansiBoldOff)
	}
	return Segment{Text: txt, Color: col}, true
}

// RenderSegments draws segs in the given style.
func RenderSegments(segs []Segment, style string, sym symbolSet, truecolor bool) string {
	formatter := ansiColors{truecolor: truecolor}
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
	case "capsule":
		for i, s := range segs {
			if i > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(formatter.fg(s.Color.Bg))
			b.WriteString(sym.capsuleLeft)
			b.WriteString(ansiReset)
			writeBody(&b, s, formatter, " ")
			b.WriteString(ansiReset)
			b.WriteString(formatter.fg(s.Color.Bg))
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

func writeBody(b *strings.Builder, s Segment, c ansiColors, pad string) {
	b.WriteString(c.bg(s.Color.Bg))
	b.WriteString(c.fg(s.Color.Fg))
	if s.Color.Bold {
		b.WriteString(ansiBoldOn)
	}
	b.WriteString(pad)
	b.WriteString(s.Text)
	b.WriteString(pad)
	if s.Color.Bold {
		b.WriteString(ansiBoldOff)
	}
}

func renderPowerline(segs []Segment, c ansiColors, sym symbolSet) string {
	var b strings.Builder
	for i, s := range segs {
		writeBody(&b, s, c, " ")
		b.WriteString(ansiReset)
		if i+1 < len(segs) {
			b.WriteString(c.bg(segs[i+1].Color.Bg))
			b.WriteString(c.fg(s.Color.Bg))
			b.WriteString(sym.powerlineRight)
		} else {
			b.WriteString(c.fg(s.Color.Bg))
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
	cleaned := cleanPath(dir)
	switch strings.ToLower(strings.TrimSpace(style)) {
	case "basename":
		return basePath(cleaned)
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
		if rest == "" || strings.HasPrefix(rest, "/") {
			return "~" + rest
		}
	}
	return p
}

func fishPath(p string) string {
	parts := strings.Split(p, "/")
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
	return strings.Join(parts, "/")
}

func shortenPath(p string) string {
	p = collapseHome(p)
	parts := strings.Split(cleanPath(p), "/")
	if len(parts) <= 3 {
		return p
	}
	return strings.Join([]string{parts[0], "…", parts[len(parts)-2], parts[len(parts)-1]}, "/")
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

func cleanPath(p string) string {
	if p == "" {
		return ""
	}
	// path.Clean without importing path: keep it simple and POSIX-only since
	// pigo-statusline is POSIX-oriented.
	out := []string{}
	abs := strings.HasPrefix(p, "/")
	for _, part := range strings.Split(p, "/") {
		switch part {
		case "", ".":
		case "..":
			if len(out) > 0 && out[len(out)-1] != ".." {
				out = out[:len(out)-1]
			}
		default:
			out = append(out, part)
		}
	}
	res := strings.Join(out, "/")
	if abs {
		return "/" + res
	}
	if res == "" {
		return "."
	}
	return res
}

func basePath(p string) string {
	if p == "/" {
		return "/"
	}
	i := strings.LastIndex(p, "/")
	if i < 0 {
		return p
	}
	return p[i+1:]
}

func symbolsFor(charset string) symbolSet {
	if strings.EqualFold(strings.TrimSpace(charset), "text") {
		return textSymbols
	}
	return unicodeSymbols
}

func clampPct(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}
