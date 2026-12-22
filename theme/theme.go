package theme

import (
	"math"
	"strconv"
	"strings"
)

// RGB represents a 24-bit TrueColor value.
type RGB struct {
	R, G, B uint8
}

// SegmentColor defines background, foreground, and optional bold styling for a segment.
type SegmentColor struct {
	Bg   RGB
	Fg   RGB
	Bold bool
}

// SegmentOverride defines optional hex color and bold overrides for a single segment.
type SegmentOverride struct {
	Bg   string
	Fg   string
	Bold *bool
}

// Theme defines per-segment powerline colors alongside semantic & TUI colors.
type Theme struct {
	Name    string
	IsLight bool

	Directory       SegmentColor
	Git             SegmentColor
	Model           SegmentColor
	Context         SegmentColor
	ContextWarning  SegmentColor
	ContextCritical SegmentColor
	Tokens          SegmentColor
	Quota           SegmentColor
	Plan            SegmentColor
	State           SegmentColor
	Subagents       SegmentColor
	Tasks           SegmentColor
	Artifacts       SegmentColor
	Sandbox         SegmentColor
	Mode            SegmentColor

	Border RGB
	Muted  RGB
	Good   RGB
	Warn   RGB
	High   RGB
	Crit   RGB
}

func mustHex(hex string) RGB {
	c, ok := ParseHex(hex)
	if !ok {
		panic("invalid hex color: " + hex)
	}
	return c
}

func seg(bgHex, fgHex string) SegmentColor {
	return SegmentColor{Bg: mustHex(bgHex), Fg: mustHex(fgHex)}
}

// ParseHex parses a #RGB or #RRGGBB hex string into an RGB color.
func ParseHex(hex string) (RGB, bool) {
	s := strings.TrimSpace(hex)
	if !strings.HasPrefix(s, "#") {
		return RGB{}, false
	}
	digits := s[1:]
	if len(digits) == 3 {
		digits = string([]byte{
			digits[0], digits[0],
			digits[1], digits[1],
			digits[2], digits[2],
		})
	}
	if len(digits) != 6 {
		return RGB{}, false
	}
	v, err := strconv.ParseUint(digits, 16, 32)
	if err != nil {
		return RGB{}, false
	}
	return RGB{
		R: uint8((v >> 16) & 0xff),
		G: uint8((v >> 8) & 0xff),
		B: uint8(v & 0xff),
	}, true
}

// ColorDistance computes Euclidean RGB distance between two colors.
func ColorDistance(a, b RGB) float64 {
	dr := float64(a.R) - float64(b.R)
	dg := float64(a.G) - float64(b.G)
	db := float64(a.B) - float64(b.B)
	return math.Sqrt(dr*dr + dg*dg + db*db)
}

var presets = map[string]Theme{
	"dark": {
		Name:            "dark",
		Directory:       seg("#8b4513", "#ffffff"),
		Git:             seg("#404040", "#ffffff"),
		Model:           seg("#2d2d2d", "#ffffff"),
		Context:         seg("#4a5568", "#cbd5e0"),
		ContextWarning:  seg("#92400e", "#fbbf24"),
		ContextCritical: seg("#991b1b", "#fca5a5"),
		State:           seg("#2a2a4a", "#b0a8e0"),
		Tokens:          seg("#202020", "#00ffff"),
		Quota:           seg("#2a2a3a", "#a0c4e8"),
		Plan:            seg("#3b2f1e", "#fbbf24"),
		Subagents:       seg("#374151", "#d1d5db"),
		Tasks:           seg("#1f3a3a", "#7fd1c4"),
		Artifacts:       seg("#3a3a4a", "#b8b8d0"),
		Sandbox:         seg("#2d2d3d", "#d0a0d0"),
		Mode:            seg("#1e3a5f", "#7dd3fc"),
		Border:          mustHex("#4a5568"),
		Muted:           mustHex("#6b7280"),
		Good:            mustHex("#98fb98"),
		Warn:            mustHex("#fbbf24"),
		High:            mustHex("#f59e0b"),
		Crit:            mustHex("#fca5a5"),
	},
	"light": {
		Name:            "light",
		IsLight:         true,
		Directory:       seg("#ff6b47", "#ffffff"),
		Git:             seg("#4fb3d9", "#ffffff"),
		Model:           seg("#87ceeb", "#000000"),
		Context:         seg("#718096", "#ffffff"),
		ContextWarning:  seg("#d97706", "#ffffff"),
		ContextCritical: seg("#dc2626", "#ffffff"),
		State:           seg("#7c3aed", "#ffffff"),
		Tokens:          seg("#da70d6", "#ffffff"),
		Quota:           seg("#6366f1", "#ffffff"),
		Plan:            seg("#d97706", "#ffffff"),
		Subagents:       seg("#10b981", "#ffffff"),
		Tasks:           seg("#0f766e", "#ffffff"),
		Artifacts:       seg("#8b7dd8", "#ffffff"),
		Sandbox:         seg("#6b7280", "#ffffff"),
		Mode:            seg("#0284c7", "#ffffff"),
		Border:          mustHex("#718096"),
		Muted:           mustHex("#9ca3af"),
		Good:            mustHex("#059669"),
		Warn:            mustHex("#d97706"),
		High:            mustHex("#ea580c"),
		Crit:            mustHex("#dc2626"),
	},
	"nord": {
		Name:            "nord",
		Directory:       seg("#434c5e", "#d8dee9"),
		Git:             seg("#3b4252", "#a3be8c"),
		Model:           seg("#4c566a", "#81a1c1"),
		Context:         seg("#5e81ac", "#eceff4"),
		ContextWarning:  seg("#d08770", "#2e3440"),
		ContextCritical: seg("#bf616a", "#eceff4"),
		State:           seg("#4c566a", "#b48ead"),
		Tokens:          seg("#2e3440", "#88c0d0"),
		Quota:           seg("#3b4252", "#88c0d0"),
		Plan:            seg("#4c566a", "#ebcb8b"),
		Subagents:       seg("#434c5e", "#a3be8c"),
		Tasks:           seg("#2e3440", "#8fbcbb"),
		Artifacts:       seg("#3b4252", "#ebcb8b"),
		Sandbox:         seg("#4c566a", "#d8dee9"),
		Mode:            seg("#3b4252", "#8fbcbb"),
		Border:          mustHex("#4c566a"),
		Muted:           mustHex("#616e88"),
		Good:            mustHex("#a3be8c"),
		Warn:            mustHex("#ebcb8b"),
		High:            mustHex("#d08770"),
		Crit:            mustHex("#bf616a"),
	},
	"tokyo-night": {
		Name:            "tokyo-night",
		Directory:       seg("#2f334d", "#82aaff"),
		Git:             seg("#1e2030", "#c3e88d"),
		Model:           seg("#191b29", "#fca7ea"),
		Context:         seg("#414868", "#c0caf5"),
		ContextWarning:  seg("#ff9e64", "#1a1b26"),
		ContextCritical: seg("#f7768e", "#1a1b26"),
		State:           seg("#2d2b55", "#bb9af7"),
		Tokens:          seg("#222436", "#86e1fc"),
		Quota:           seg("#2d3748", "#7aa2f7"),
		Plan:            seg("#332e42", "#e0af68"),
		Subagents:       seg("#1f2e2a", "#9ece6a"),
		Tasks:           seg("#2a3d3d", "#73daca"),
		Artifacts:       seg("#292e42", "#bb9af7"),
		Sandbox:         seg("#24283b", "#fca7ea"),
		Mode:            seg("#1f2e3a", "#7dcfff"),
		Border:          mustHex("#414868"),
		Muted:           mustHex("#565f89"),
		Good:            mustHex("#9ece6a"),
		Warn:            mustHex("#e0af68"),
		High:            mustHex("#ff9e64"),
		Crit:            mustHex("#f7768e"),
	},
	"rose-pine": {
		Name:            "rose-pine",
		Directory:       seg("#26233a", "#c4a7e7"),
		Git:             seg("#1f1d2e", "#9ccfd8"),
		Model:           seg("#191724", "#ebbcba"),
		Context:         seg("#393552", "#e0def4"),
		ContextWarning:  seg("#f6c177", "#191724"),
		ContextCritical: seg("#eb6f92", "#191724"),
		State:           seg("#2a273f", "#c4a7e7"),
		Tokens:          seg("#26233a", "#f6c177"),
		Quota:           seg("#21202e", "#9ccfd8"),
		Plan:            seg("#312c42", "#f6c177"),
		Subagents:       seg("#2a273f", "#eb6f92"),
		Tasks:           seg("#1f2d2e", "#9ccfd8"),
		Artifacts:       seg("#524f67", "#e0def4"),
		Sandbox:         seg("#26233a", "#908caa"),
		Mode:            seg("#212e36", "#9ccfd8"),
		Border:          mustHex("#524f67"),
		Muted:           mustHex("#6e6a86"),
		Good:            mustHex("#9ccfd8"),
		Warn:            mustHex("#f6c177"),
		High:            mustHex("#ea9a97"),
		Crit:            mustHex("#eb6f92"),
	},
	"gruvbox": {
		Name:            "gruvbox",
		Directory:       seg("#504945", "#ebdbb2"),
		Git:             seg("#3c3836", "#b8bb26"),
		Model:           seg("#665c54", "#83a598"),
		Context:         seg("#458588", "#ebdbb2"),
		ContextWarning:  seg("#d79921", "#282828"),
		ContextCritical: seg("#cc241d", "#ebdbb2"),
		State:           seg("#3c3046", "#d3869b"),
		Tokens:          seg("#282828", "#8ec07c"),
		Quota:           seg("#3c3836", "#fabd2f"),
		Plan:            seg("#453d38", "#fe8019"),
		Subagents:       seg("#504945", "#b8bb26"),
		Tasks:           seg("#2f3b34", "#8ec07c"),
		Artifacts:       seg("#3c3836", "#fe8019"),
		Sandbox:         seg("#504945", "#d3869b"),
		Mode:            seg("#3c3836", "#83a598"),
		Border:          mustHex("#665c54"),
		Muted:           mustHex("#7c6f64"),
		Good:            mustHex("#b8bb26"),
		Warn:            mustHex("#fabd2f"),
		High:            mustHex("#fe8019"),
		Crit:            mustHex("#cc241d"),
	},
	"everforest": {
		Name:            "everforest",
		Directory:       seg("#475258", "#d3c6aa"),
		Git:             seg("#343f44", "#a7c080"),
		Model:           seg("#2d353b", "#7fbbb3"),
		Context:         seg("#3d484d", "#d3c6aa"),
		ContextWarning:  seg("#dbbc7f", "#2d353b"),
		ContextCritical: seg("#e67e80", "#2d353b"),
		State:           seg("#343f44", "#d699b6"),
		Tokens:          seg("#2d353b", "#83c092"),
		Quota:           seg("#3d484d", "#dbbc7f"),
		Plan:            seg("#343f44", "#e69875"),
		Subagents:       seg("#475258", "#a7c080"),
		Tasks:           seg("#343f44", "#83c092"),
		Artifacts:       seg("#475258", "#e69875"),
		Sandbox:         seg("#343f44", "#9da9a0"),
		Mode:            seg("#3d484d", "#7fbbb3"),
		Border:          mustHex("#4f585e"),
		Muted:           mustHex("#7a8478"),
		Good:            mustHex("#a7c080"),
		Warn:            mustHex("#dbbc7f"),
		High:            mustHex("#e69875"),
		Crit:            mustHex("#e67e80"),
	},
	"catppuccin": {
		Name:            "catppuccin",
		Directory:       seg("#45475a", "#89b4fa"),
		Git:             seg("#313244", "#a6e3a1"),
		Model:           seg("#1e1e2e", "#cba6f7"),
		Context:         seg("#585b70", "#cdd6f4"),
		ContextWarning:  seg("#fab387", "#1e1e2e"),
		ContextCritical: seg("#f38ba8", "#1e1e2e"),
		State:           seg("#313244", "#cba6f7"),
		Tokens:          seg("#1e1e2e", "#94e2d5"),
		Quota:           seg("#313244", "#f9e2af"),
		Plan:            seg("#2b2c3d", "#fab387"),
		Subagents:       seg("#45475a", "#cba6f7"),
		Tasks:           seg("#313244", "#94e2d5"),
		Artifacts:       seg("#45475a", "#a6adc8"),
		Sandbox:         seg("#313244", "#6c7086"),
		Mode:            seg("#313244", "#89dceb"),
		Border:          mustHex("#585b70"),
		Muted:           mustHex("#6c7086"),
		Good:            mustHex("#a6e3a1"),
		Warn:            mustHex("#f9e2af"),
		High:            mustHex("#fab387"),
		Crit:            mustHex("#f38ba8"),
	},
	"mono": {
		Name:            "mono",
		Directory:       seg("#484848", "#f0f0f0"),
		Git:             seg("#343434", "#d8d8d8"),
		Model:           seg("#222222", "#ffffff"),
		Context:         seg("#545454", "#f5f5f5"),
		ContextWarning:  seg("#d7af5f", "#1a1a1a"),
		ContextCritical: seg("#f38ba8", "#1a1a1a"),
		State:           seg("#383838", "#e0e0e0"),
		Tokens:          seg("#242424", "#c8c8c8"),
		Quota:           seg("#3c3c3c", "#e8e8e8"),
		Plan:            seg("#4a4a4a", "#f5f5f5"),
		Subagents:       seg("#2c2c2c", "#d0d0d0"),
		Tasks:           seg("#424242", "#e0e0e0"),
		Artifacts:       seg("#303030", "#b8b8b8"),
		Sandbox:         seg("#222222", "#909090"),
		Mode:            seg("#383838", "#e8e8e8"),
		Border:          mustHex("#545454"),
		Muted:           mustHex("#767676"),
		Good:            mustHex("#d2d2d2"),
		Warn:            mustHex("#ebcb8b"),
		High:            mustHex("#fab387"),
		Crit:            mustHex("#f38ba8"),
	},
	"catppuccin-latte": {
		Name:            "catppuccin-latte",
		IsLight:         true,
		Directory:       seg("#fe640b", "#ffffff"),
		Git:             seg("#df8e1d", "#ffffff"),
		Model:           seg("#40a02b", "#ffffff"),
		Context:         seg("#209fb5", "#ffffff"),
		ContextWarning:  seg("#fe640b", "#ffffff"),
		ContextCritical: seg("#d20f39", "#ffffff"),
		State:           seg("#8839ef", "#ffffff"),
		Tokens:          seg("#179299", "#ffffff"),
		Quota:           seg("#7287fd", "#ffffff"),
		Plan:            seg("#df8e1d", "#ffffff"),
		Subagents:       seg("#1e66f5", "#ffffff"),
		Tasks:           seg("#04a5e5", "#ffffff"),
		Artifacts:       seg("#ea76cb", "#ffffff"),
		Sandbox:         seg("#6c6f85", "#ffffff"),
		Mode:            seg("#04a5e5", "#ffffff"),
		Border:          mustHex("#acb0be"),
		Muted:           mustHex("#7c7f93"),
		Good:            mustHex("#40a02b"),
		Warn:            mustHex("#df8e1d"),
		High:            mustHex("#fe640b"),
		Crit:            mustHex("#d20f39"),
	},
	"catppuccin-mocha": {
		Name:            "catppuccin-mocha",
		Directory:       seg("#fab387", "#11111b"),
		Git:             seg("#f9e2af", "#11111b"),
		Model:           seg("#a6e3a1", "#11111b"),
		Context:         seg("#74c7ec", "#11111b"),
		ContextWarning:  seg("#fab387", "#11111b"),
		ContextCritical: seg("#f38ba8", "#11111b"),
		State:           seg("#cba6f7", "#11111b"),
		Tokens:          seg("#94e2d5", "#11111b"),
		Quota:           seg("#b4befe", "#11111b"),
		Plan:            seg("#f9e2af", "#11111b"),
		Subagents:       seg("#89b4fa", "#11111b"),
		Tasks:           seg("#89dceb", "#11111b"),
		Artifacts:       seg("#f5c2e7", "#11111b"),
		Sandbox:         seg("#eba0ac", "#11111b"),
		Mode:            seg("#89dceb", "#11111b"),
		Border:          mustHex("#585b70"),
		Muted:           mustHex("#7f849c"),
		Good:            mustHex("#a6e3a1"),
		Warn:            mustHex("#f9e2af"),
		High:            mustHex("#fab387"),
		Crit:            mustHex("#f38ba8"),
	},
	"catppuccin-macchiato": {
		Name:            "catppuccin-macchiato",
		Directory:       seg("#f5a97f", "#181926"),
		Git:             seg("#eed49f", "#181926"),
		Model:           seg("#a6da95", "#181926"),
		Context:         seg("#7dc4e4", "#181926"),
		ContextWarning:  seg("#f5a97f", "#181926"),
		ContextCritical: seg("#ed8796", "#181926"),
		State:           seg("#c6a0f6", "#181926"),
		Tokens:          seg("#8bd5ca", "#181926"),
		Quota:           seg("#b7bdf8", "#181926"),
		Plan:            seg("#eed49f", "#181926"),
		Subagents:       seg("#8aadf4", "#181926"),
		Tasks:           seg("#91d7e3", "#181926"),
		Artifacts:       seg("#f5bde6", "#181926"),
		Sandbox:         seg("#ee99a0", "#181926"),
		Mode:            seg("#91d7e3", "#181926"),
		Border:          mustHex("#5b6078"),
		Muted:           mustHex("#8087a2"),
		Good:            mustHex("#a6da95"),
		Warn:            mustHex("#eed49f"),
		High:            mustHex("#f5a97f"),
		Crit:            mustHex("#ed8796"),
	},
	"catppuccin-frappe": {
		Name:            "catppuccin-frappe",
		Directory:       seg("#ef9f76", "#232634"),
		Git:             seg("#e5c890", "#232634"),
		Model:           seg("#a6d189", "#232634"),
		Context:         seg("#85c1dc", "#232634"),
		ContextWarning:  seg("#ef9f76", "#232634"),
		ContextCritical: seg("#e78284", "#232634"),
		State:           seg("#ca9ee6", "#232634"),
		Tokens:          seg("#81c8be", "#232634"),
		Quota:           seg("#babbf1", "#232634"),
		Plan:            seg("#e5c890", "#232634"),
		Subagents:       seg("#8caaee", "#232634"),
		Tasks:           seg("#99d1db", "#232634"),
		Artifacts:       seg("#f4b8e4", "#232634"),
		Sandbox:         seg("#ea999c", "#232634"),
		Mode:            seg("#99d1db", "#232634"),
		Border:          mustHex("#626880"),
		Muted:           mustHex("#838ba7"),
		Good:            mustHex("#a6d189"),
		Warn:            mustHex("#e5c890"),
		High:            mustHex("#ef9f76"),
		Crit:            mustHex("#e78284"),
	},
	"ayu-light": {
		Name:            "ayu-light",
		IsLight:         true,
		Directory:       seg("#ff7e33", "#fcfcfc"),
		Git:             seg("#f2a300", "#1f2430"),
		Model:           seg("#86b300", "#fcfcfc"),
		Context:         seg("#399ee6", "#fcfcfc"),
		ContextWarning:  seg("#ff7e33", "#fcfcfc"),
		ContextCritical: seg("#e65050", "#fcfcfc"),
		State:           seg("#a37acc", "#fcfcfc"),
		Tokens:          seg("#4cbf99", "#fcfcfc"),
		Quota:           seg("#478acc", "#fcfcfc"),
		Plan:            seg("#f2a300", "#1f2430"),
		Subagents:       seg("#55b4d4", "#fcfcfc"),
		Tasks:           seg("#ed9366", "#1f2430"),
		Artifacts:       seg("#ff7383", "#fcfcfc"),
		Sandbox:         seg("#787b80", "#fcfcfc"),
		Mode:            seg("#399ee6", "#fcfcfc"),
		Border:          mustHex("#b0b9c4"),
		Muted:           mustHex("#828e9f"),
		Good:            mustHex("#86b300"),
		Warn:            mustHex("#f2a300"),
		High:            mustHex("#ff7e33"),
		Crit:            mustHex("#e65050"),
	},
	"rose-pine-dawn": {
		Name:            "rose-pine-dawn",
		IsLight:         true,
		Directory:       seg("#f2d5cf", "#575279"),
		Git:             seg("#f7e3c6", "#575279"),
		Model:           seg("#d6e9ec", "#286983"),
		Context:         seg("#e4dcf0", "#575279"),
		ContextWarning:  seg("#ea9d34", "#fffaf3"),
		ContextCritical: seg("#b4637a", "#fffaf3"),
		State:           seg("#ebdce4", "#575279"),
		Tokens:          seg("#dce8eb", "#286983"),
		Quota:           seg("#f2e9e1", "#575279"),
		Plan:            seg("#f5e0c8", "#794c24"),
		Subagents:       seg("#dfdad9", "#575279"),
		Tasks:           seg("#d6e9ec", "#286983"),
		Artifacts:       seg("#e4dcf0", "#575279"),
		Sandbox:         seg("#cecacd", "#575279"),
		Mode:            seg("#d6e9ec", "#286983"),
		Border:          mustHex("#cecacd"),
		Muted:           mustHex("#797593"),
		Good:            mustHex("#286983"),
		Warn:            mustHex("#ea9d34"),
		High:            mustHex("#d7827e"),
		Crit:            mustHex("#b4637a"),
	},
	"tokyo-night-day": {
		Name:            "tokyo-night-day",
		IsLight:         true,
		Directory:       seg("#2e7de9", "#ffffff"),
		Git:             seg("#587539", "#ffffff"),
		Model:           seg("#9854f1", "#ffffff"),
		Context:         seg("#007197", "#ffffff"),
		ContextWarning:  seg("#b15c00", "#ffffff"),
		ContextCritical: seg("#f52a65", "#ffffff"),
		State:           seg("#7847bd", "#ffffff"),
		Tokens:          seg("#118c74", "#ffffff"),
		Quota:           seg("#3760bf", "#ffffff"),
		Plan:            seg("#8c6c3e", "#ffffff"),
		Subagents:       seg("#387068", "#ffffff"),
		Tasks:           seg("#8c6c3e", "#ffffff"),
		Artifacts:       seg("#68709a", "#ffffff"),
		Sandbox:         seg("#848cb5", "#ffffff"),
		Mode:            seg("#007197", "#ffffff"),
		Border:          mustHex("#9aa5ce"),
		Muted:           mustHex("#68709a"),
		Good:            mustHex("#587539"),
		Warn:            mustHex("#8c6c3e"),
		High:            mustHex("#b15c00"),
		Crit:            mustHex("#f52a65"),
	},
	"gruvbox-light": {
		Name:            "gruvbox-light",
		IsLight:         true,
		Directory:       seg("#d65d0e", "#fbf1c7"),
		Git:             seg("#b57614", "#fbf1c7"),
		Model:           seg("#427b58", "#fbf1c7"),
		Context:         seg("#076678", "#fbf1c7"),
		ContextWarning:  seg("#af3a03", "#fbf1c7"),
		ContextCritical: seg("#9d0006", "#fbf1c7"),
		State:           seg("#8f3f71", "#fbf1c7"),
		Tokens:          seg("#79740e", "#fbf1c7"),
		Quota:           seg("#458588", "#fbf1c7"),
		Plan:            seg("#b57614", "#fbf1c7"),
		Subagents:       seg("#689d6a", "#fbf1c7"),
		Tasks:           seg("#b16286", "#fbf1c7"),
		Artifacts:       seg("#7c6f64", "#fbf1c7"),
		Sandbox:         seg("#665c54", "#fbf1c7"),
		Mode:            seg("#076678", "#fbf1c7"),
		Border:          mustHex("#bdae93"),
		Muted:           mustHex("#7c6f64"),
		Good:            mustHex("#79740e"),
		Warn:            mustHex("#b57614"),
		High:            mustHex("#af3a03"),
		Crit:            mustHex("#9d0006"),
	},
	"solarized-light": {
		Name:            "solarized-light",
		IsLight:         true,
		Directory:       seg("#cb4b16", "#fdf6e3"),
		Git:             seg("#b58900", "#fdf6e3"),
		Model:           seg("#859900", "#fdf6e3"),
		Context:         seg("#2aa198", "#fdf6e3"),
		ContextWarning:  seg("#cb4b16", "#fdf6e3"),
		ContextCritical: seg("#dc322f", "#fdf6e3"),
		State:           seg("#6c71c4", "#fdf6e3"),
		Tokens:          seg("#268bd2", "#fdf6e3"),
		Quota:           seg("#d33682", "#fdf6e3"),
		Plan:            seg("#b58900", "#fdf6e3"),
		Subagents:       seg("#586e75", "#fdf6e3"),
		Tasks:           seg("#2aa198", "#fdf6e3"),
		Artifacts:       seg("#657b83", "#fdf6e3"),
		Sandbox:         seg("#839496", "#fdf6e3"),
		Mode:            seg("#268bd2", "#fdf6e3"),
		Border:          mustHex("#93a1a1"),
		Muted:           mustHex("#657b83"),
		Good:            mustHex("#859900"),
		Warn:            mustHex("#b58900"),
		High:            mustHex("#cb4b16"),
		Crit:            mustHex("#dc322f"),
	},
	"pastel-light": {
		Name:            "pastel-light",
		IsLight:         true,
		Directory:       seg("#ffd6c9", "#3b231d"),
		Git:             seg("#fdf0b8", "#3d3314"),
		Model:           seg("#cfeeda", "#1b3b2a"),
		Context:         seg("#cfe8fb", "#18344c"),
		ContextWarning:  seg("#f59e0b", "#1f2937"),
		ContextCritical: seg("#ef4444", "#ffffff"),
		State:           seg("#e5d7fb", "#32204d"),
		Tokens:          seg("#ccefed", "#173c3a"),
		Quota:           seg("#d7e0fc", "#232e54"),
		Plan:            seg("#fde6ba", "#4a3310"),
		Subagents:       seg("#d5eed6", "#1d3b22"),
		Tasks:           seg("#d6ecfa", "#19354a"),
		Artifacts:       seg("#f9d7ec", "#4a1e38"),
		Sandbox:         seg("#e2e5ec", "#374151"),
		Mode:            seg("#ccefed", "#173c3a"),
		Border:          mustHex("#cbd5e1"),
		Muted:           mustHex("#64748b"),
		Good:            mustHex("#16a34a"),
		Warn:            mustHex("#ca8a04"),
		High:            mustHex("#ea580c"),
		Crit:            mustHex("#dc2626"),
	},
}

// ResolveName normalizes a built-in theme name to its canonical key.
func ResolveName(name string) (string, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	if _, ok := presets[key]; ok {
		return key, true
	}
	return "", false
}

// Get returns the named built-in theme, falling back to dark if unknown.
func Get(name string) Theme {
	if canonical, ok := ResolveName(name); ok {
		return presets[canonical]
	}
	return presets["dark"]
}

// Exists reports whether name is a built-in theme or "custom".
func Exists(name string) bool {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "custom" {
		return true
	}
	_, ok := ResolveName(n)
	return ok
}

// Names returns all built-in theme names in display order.
func Names() []string {
	return []string{
		"dark",
		"light",
		"catppuccin-latte",
		"ayu-light",
		"rose-pine-dawn",
		"tokyo-night-day",
		"gruvbox-light",
		"solarized-light",
		"pastel-light",
		"catppuccin-mocha",
		"catppuccin-macchiato",
		"catppuccin-frappe",
		"catppuccin",
		"nord",
		"tokyo-night",
		"rose-pine",
		"gruvbox",
		"everforest",
		"mono",
	}
}

// ApplyOverrides overlays hex/bold segment overrides onto a base theme.
func ApplyOverrides(base Theme, overrides map[string]SegmentOverride) Theme {
	if len(overrides) == 0 {
		return base
	}
	apply := func(target *SegmentColor, ov SegmentOverride) {
		if ov.Bg != "" {
			if c, ok := ParseHex(ov.Bg); ok {
				target.Bg = c
			}
		}
		if ov.Fg != "" {
			if c, ok := ParseHex(ov.Fg); ok {
				target.Fg = c
			}
		}
		if ov.Bold != nil {
			target.Bold = *ov.Bold
		}
	}
	for k, ov := range overrides {
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "directory":
			apply(&base.Directory, ov)
		case "git":
			apply(&base.Git, ov)
		case "model":
			apply(&base.Model, ov)
		case "context":
			apply(&base.Context, ov)
		case "context_warning", "contextwarning":
			apply(&base.ContextWarning, ov)
		case "context_critical", "contextcritical":
			apply(&base.ContextCritical, ov)
		case "tokens", "metrics":
			apply(&base.Tokens, ov)
		case "quota":
			apply(&base.Quota, ov)
		case "plan", "plan_tier", "plantier":
			apply(&base.Plan, ov)
		case "state", "thinking", "effort":
			apply(&base.State, ov)
		case "subagents":
			apply(&base.Subagents, ov)
		case "tasks":
			apply(&base.Tasks, ov)
		case "artifacts":
			apply(&base.Artifacts, ov)
		case "sandbox":
			apply(&base.Sandbox, ov)
		case "mode":
			apply(&base.Mode, ov)
		}
	}
	return base
}

// ContextSegmentColor picks the normal, warning, or critical context segment color.
func (t Theme) ContextSegmentColor(usedPct float64) SegmentColor {
	switch {
	case usedPct >= 90:
		return t.ContextCritical
	case usedPct >= 75:
		return t.ContextWarning
	default:
		return t.Context
	}
}

// ModeSegmentColor picks the segment color for an execution cycle mode kind.
func (t Theme) ModeSegmentColor(kind string) SegmentColor {
	if kind == "warn" {
		return t.ContextWarning
	}
	return t.Mode
}

// ModeTuiColor picks the semantic foreground color for an execution cycle mode kind in TUI panels.
func (t Theme) ModeTuiColor(kind string) RGB {
	switch kind {
	case "auto":
		return t.Good
	case "edits":
		return t.Warn
	case "warn":
		return t.High
	default:
		return t.TuiFg(t.Mode)
	}
}

// UsageColor picks a semantic color based on used percentage [0, 100].
func (t Theme) UsageColor(usedPct float64) RGB {
	switch {
	case usedPct >= 90:
		return t.Crit
	case usedPct >= 75:
		return t.High
	case usedPct >= 50:
		return t.Warn
	default:
		return t.Good
	}
}

// QuotaRemainingColor picks a semantic color based on remaining percentage [0, 100].
func (t Theme) QuotaRemainingColor(remPct float64) RGB {
	switch {
	case remPct <= 10:
		return t.Crit
	case remPct <= 25:
		return t.High
	case remPct <= 50:
		return t.Warn
	default:
		return t.Good
	}
}

// TuiFg resolves a readable foreground color for background-less TUI panels.
func (t Theme) TuiFg(seg SegmentColor) RGB {
	terminalRef := RGB{30, 30, 30}
	if t.IsLight {
		terminalRef = RGB{240, 240, 240}
	}
	if ColorDistance(seg.Fg, terminalRef) < 60 {
		return seg.Bg
	}
	return seg.Fg
}
