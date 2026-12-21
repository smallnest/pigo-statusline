package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"claude-powerline/theme"
)

type Config struct {
	Style      string
	Theme      string
	BarStyle   string
	Charset    string
	DirStyle   string
	CompactAt  int
	ShowModel  bool
	ShowCost   bool
	ShowTokens bool
	Colors     map[string]theme.SegmentOverride
}

func defaultConfig() Config {
	return Config{
		Style:      "powerline",
		Theme:      "dark",
		BarStyle:   "blocks",
		Charset:    "unicode",
		DirStyle:   "short",
		CompactAt:  88,
		ShowModel:  true,
		ShowCost:   false,
		ShowTokens: false,
	}
}

func applyArgs(cfg *Config, args []string) error {
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, val, has := splitFlag(a)
		if !has {
			return fmt.Errorf("unknown argument %q", a)
		}
		if val == "" && i+1 < len(args) && !strings.HasPrefix(args[i+1], "--") {
			i++
			val = args[i]
		}
		switch name {
		case "--style":
			cfg.Style = val
		case "--theme":
			cfg.Theme = val
		case "--bar":
			cfg.BarStyle = val
		case "--charset":
			cfg.Charset = val
		case "--dir-style":
			cfg.DirStyle = val
		case "--compact-at":
			if _, err := fmt.Sscanf(val, "%d", &cfg.CompactAt); err != nil {
				return fmt.Errorf("invalid --compact-at %q", val)
			}
		case "--colors":
			var m map[string]struct {
				Bg   string `json:"bg"`
				Fg   string `json:"fg"`
				Bold *bool  `json:"bold"`
			}
			if err := json.Unmarshal([]byte(val), &m); err != nil {
				return fmt.Errorf("invalid --colors JSON: %w", err)
			}
			cfg.Colors = make(map[string]theme.SegmentOverride, len(m))
			for k, v := range m {
				cfg.Colors[k] = theme.SegmentOverride{Bg: v.Bg, Fg: v.Fg, Bold: v.Bold}
			}
		default:
			return fmt.Errorf("unknown flag %s", name)
		}
	}
	return nil
}

func splitFlag(a string) (name, val string, ok bool) {
	if !strings.HasPrefix(a, "--") {
		return "", "", false
	}
	if i := strings.IndexByte(a, '='); i >= 0 {
		return a[:i], a[i+1:], true
	}
	return a, "", true
}

// loadConfigFile merges the user config (~/.claude/claude-powerline.json or
// --config path). CLI flags still win because applyArgs runs afterwards.
func loadConfigFile(cfg *Config) {
	path := os.Getenv("CLAUDE_POWERLINE_CONFIG")
	if path == "" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			path = home + "/.claude/claude-powerline.json"
		}
	}
	if path == "" {
		return
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var fc struct {
		Style      string `json:"style"`
		Theme      string `json:"theme"`
		BarStyle   string `json:"bar_style"`
		Charset    string `json:"charset"`
		DirStyle   string `json:"dir_style"`
		CompactAt  int    `json:"compact_at"`
		ShowTokens *bool  `json:"show_tokens"`
		ShowCost   *bool  `json:"show_cost"`
		Colors     map[string]struct {
			Bg   string `json:"bg"`
			Fg   string `json:"fg"`
			Bold *bool  `json:"bold"`
		} `json:"colors"`
		Display struct {
			WidthReserve int `json:"widthReserve"`
		} `json:"display"`
	}
	if err := json.Unmarshal(raw, &fc); err != nil {
		return
	}
	if fc.Style != "" {
		cfg.Style = fc.Style
	}
	if fc.Theme != "" {
		cfg.Theme = fc.Theme
	}
	if fc.BarStyle != "" {
		cfg.BarStyle = fc.BarStyle
	}
	if fc.Charset != "" {
		cfg.Charset = fc.Charset
	}
	if fc.DirStyle != "" {
		cfg.DirStyle = fc.DirStyle
	}
	if fc.CompactAt > 0 {
		cfg.CompactAt = fc.CompactAt
	}
	if fc.ShowTokens != nil {
		cfg.ShowTokens = *fc.ShowTokens
	}
	if fc.ShowCost != nil {
		cfg.ShowCost = *fc.ShowCost
	}
	if len(fc.Colors) > 0 {
		cfg.Colors = make(map[string]theme.SegmentOverride, len(fc.Colors))
		for k, v := range fc.Colors {
			cfg.Colors[k] = theme.SegmentOverride{Bg: v.Bg, Fg: v.Fg, Bold: v.Bold}
		}
	}
}

// loadEnv applies CLAUDE_POWERLINE_* overrides on top of defaults.
func loadEnv(cfg *Config) {
	if v := os.Getenv("CLAUDE_POWERLINE_STYLE"); v != "" {
		cfg.Style = v
	}
	if v := os.Getenv("CLAUDE_POWERLINE_THEME"); v != "" {
		cfg.Theme = v
	}
	if v := os.Getenv("CLAUDE_POWERLINE_BAR"); v != "" {
		cfg.BarStyle = v
	}
}

func (cfg Config) resolveTheme() theme.Theme {
	base := cfg.Theme
	if strings.EqualFold(strings.TrimSpace(base), "custom") {
		base = "dark"
	}
	th := theme.Get(base)
	if len(cfg.Colors) > 0 {
		th = theme.ApplyOverrides(th, cfg.Colors)
	}
	return th
}
