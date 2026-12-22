package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"pigo-statusline/theme"
)

type Config struct {
	Style            string
	Theme            string
	BarStyle         string
	Charset          string
	DirStyle         string
	CompactAt        int
	Multiline        bool
	ShowModel        bool
	ShowThinking     bool
	ShowCost         bool
	ShowTokens       bool
	ShowLastResponse bool
	ShowDuration     bool
	ShowMessages     bool
	ShowLines        bool
	Colors           map[string]theme.SegmentOverride
}

func defaultConfig() Config {
	return Config{
		Style:            "powerline",
		Theme:            "dark",
		BarStyle:         "blocks",
		Charset:          "unicode",
		DirStyle:         "short",
		CompactAt:        88,
		Multiline:        true,
		ShowModel:        true,
		ShowThinking:     true,
		ShowCost:         false,
		ShowTokens:       false,
		ShowLastResponse: true,
		ShowDuration:     true,
		ShowMessages:     true,
		ShowLines:        true,
	}
}

// ValidStyles returns supported visual style names in display order.
func ValidStyles() []string {
	return []string{"minimal", "powerline", "starship", "badge", "capsule", "tui"}
}

// ValidCharsets returns supported character set modes.
func ValidCharsets() []string {
	return []string{"unicode", "text"}
}

// ValidBarStyles returns supported progress bar styles.
func ValidBarStyles() []string {
	return []string{"blocks", "smooth", "braille", "slider", "dots", "micro"}
}

// ValidDirStyles returns supported directory formatting styles.
func ValidDirStyles() []string {
	return []string{"short", "basename", "fish", "full"}
}

// NormalizeStyle validates a style name and maps the legacy pill alias to capsule.
func NormalizeStyle(s string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "minimal":
		return "minimal", true
	case "powerline":
		return "powerline", true
	case "starship":
		return "starship", true
	case "badge":
		return "badge", true
	case "capsule", "pill":
		return "capsule", true
	case "tui":
		return "tui", true
	default:
		return "", false
	}
}

// NormalizeCharset validates a charset name.
func NormalizeCharset(s string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "unicode":
		return "unicode", true
	case "text":
		return "text", true
	default:
		return "", false
	}
}

// NormalizeBarStyle validates a progress bar style name.
func NormalizeBarStyle(s string) (string, bool) {
	key := strings.ToLower(strings.TrimSpace(s))
	for _, valid := range ValidBarStyles() {
		if key == valid {
			return valid, true
		}
	}
	return "", false
}

// NormalizeDirStyle validates a directory display style name.
func NormalizeDirStyle(s string) (string, bool) {
	key := strings.ToLower(strings.TrimSpace(s))
	for _, valid := range ValidDirStyles() {
		if key == valid {
			return valid, true
		}
	}
	return "", false
}

// normalizeTheme validates a built-in theme name or "custom".
func normalizeTheme(s string) (string, bool) {
	key := strings.ToLower(strings.TrimSpace(s))
	if !theme.Exists(key) {
		return "", false
	}
	return key, true
}

func themeListForError() string {
	return strings.Join(theme.Names(), ", ") + ", custom"
}

// applyArgs applies CLI flags to cfg. Positional arguments are rejected so the
// helper remains usable for the statusline render path and existing tests.
func applyArgs(cfg *Config, args []string) error {
	opts, err := parseCLIArgs(args)
	if err != nil {
		return err
	}
	if len(opts.positionals) > 0 {
		return fmt.Errorf("unknown argument %q", opts.positionals[0])
	}
	if opts.showHelp || opts.showVersion {
		return nil
	}
	return applyOptionsToConfig(cfg, opts)
}

// applyOptionsToConfig validates and applies the visual CLI flags in opts.
func applyOptionsToConfig(cfg *Config, opts cliOptions) error {
	if opts.themeSet {
		norm, ok := normalizeTheme(opts.theme)
		if !ok {
			return fmt.Errorf("unknown theme %q (available: %s)", opts.theme, themeListForError())
		}
		cfg.Theme = norm
	}
	if opts.styleSet {
		norm, ok := NormalizeStyle(opts.style)
		if !ok {
			return fmt.Errorf("unknown style %q (available: %s)", opts.style, strings.Join(ValidStyles(), ", "))
		}
		cfg.Style = norm
	}
	if opts.charsetSet {
		norm, ok := NormalizeCharset(opts.charset)
		if !ok {
			return fmt.Errorf("unknown charset %q (available: %s)", opts.charset, strings.Join(ValidCharsets(), ", "))
		}
		cfg.Charset = norm
	}
	if opts.barSet {
		norm, ok := NormalizeBarStyle(opts.bar)
		if !ok {
			return fmt.Errorf("unknown bar style %q (available: %s)", opts.bar, strings.Join(ValidBarStyles(), ", "))
		}
		cfg.BarStyle = norm
	}
	if opts.dirStyleSet {
		norm, ok := NormalizeDirStyle(opts.dirStyle)
		if !ok {
			return fmt.Errorf("unknown dir-style %q (available: %s)", opts.dirStyle, strings.Join(ValidDirStyles(), ", "))
		}
		cfg.DirStyle = norm
	}
	if opts.compactAtSet {
		cfg.CompactAt = opts.compactAt
	}
	if opts.colorsSet {
		cfg.Colors = opts.colors
	}
	return nil
}

// validateOptions checks every provided CLI flag value without mutating cfg.
func validateOptions(opts cliOptions) error {
	cfg := defaultConfig()
	return applyOptionsToConfig(&cfg, opts)
}

func parseColorsJSON(val string) (map[string]theme.SegmentOverride, error) {
	var m map[string]struct {
		Bg   string `json:"bg"`
		Fg   string `json:"fg"`
		Bold *bool  `json:"bold"`
	}
	if err := json.Unmarshal([]byte(val), &m); err != nil {
		return nil, fmt.Errorf("invalid --colors JSON: %w", err)
	}
	out := make(map[string]theme.SegmentOverride, len(m))
	for k, v := range m {
		out[k] = theme.SegmentOverride{Bg: v.Bg, Fg: v.Fg, Bold: v.Bold}
	}
	return out, nil
}

// defaultConfigPath returns ~/.config/pigo/pigo-statusline.json.
func defaultConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return home + "/.config/pigo/pigo-statusline.json"
}

// resolveConfigPath picks the config file path: --config > PIGO_STATUSLINE_CONFIG > default.
func resolveConfigPath(flagPath string) string {
	if p := strings.TrimSpace(flagPath); p != "" {
		return p
	}
	if p := strings.TrimSpace(os.Getenv("PIGO_STATUSLINE_CONFIG")); p != "" {
		return p
	}
	return defaultConfigPath()
}

// loadConfigFile merges the user config (~/.config/pigo/pigo-statusline.json or
// PIGO_STATUSLINE_CONFIG). CLI flags still win because applyArgs runs afterwards.
func loadConfigFile(cfg *Config) {
	loadConfigFileFrom(resolveConfigPath(""), cfg)
}

// loadConfigFileFrom merges the JSON config at path into cfg without touching env.
func loadConfigFileFrom(path string, cfg *Config) {
	if strings.TrimSpace(path) == "" {
		return
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var fc struct {
		Style            string `json:"style"`
		Theme            string `json:"theme"`
		BarStyle         string `json:"bar_style"`
		Charset          string `json:"charset"`
		DirStyle         string `json:"dir_style"`
		CompactAt        int    `json:"compact_at"`
		Multiline        *bool  `json:"multiline"`
		ShowThinking     *bool  `json:"show_thinking"`
		ShowTokens       *bool  `json:"show_tokens"`
		ShowCost         *bool  `json:"show_cost"`
		ShowLastResponse *bool  `json:"show_last_response"`
		ShowDuration     *bool  `json:"show_duration"`
		ShowMessages     *bool  `json:"show_messages"`
		ShowLines        *bool  `json:"show_lines"`
		Colors           map[string]struct {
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
		if norm, ok := NormalizeStyle(fc.Style); ok {
			cfg.Style = norm
		} else {
			cfg.Style = strings.TrimSpace(fc.Style)
		}
	}
	if fc.Theme != "" {
		cfg.Theme = strings.ToLower(strings.TrimSpace(fc.Theme))
	}
	if fc.BarStyle != "" {
		if norm, ok := NormalizeBarStyle(fc.BarStyle); ok {
			cfg.BarStyle = norm
		} else {
			cfg.BarStyle = strings.TrimSpace(fc.BarStyle)
		}
	}
	if fc.Charset != "" {
		if norm, ok := NormalizeCharset(fc.Charset); ok {
			cfg.Charset = norm
		} else {
			cfg.Charset = strings.TrimSpace(fc.Charset)
		}
	}
	if fc.DirStyle != "" {
		if norm, ok := NormalizeDirStyle(fc.DirStyle); ok {
			cfg.DirStyle = norm
		} else {
			cfg.DirStyle = strings.TrimSpace(fc.DirStyle)
		}
	}
	if fc.CompactAt > 0 {
		cfg.CompactAt = fc.CompactAt
	}
	if fc.Multiline != nil {
		cfg.Multiline = *fc.Multiline
	}
	if fc.ShowThinking != nil {
		cfg.ShowThinking = *fc.ShowThinking
	}
	if fc.ShowTokens != nil {
		cfg.ShowTokens = *fc.ShowTokens
	}
	if fc.ShowCost != nil {
		cfg.ShowCost = *fc.ShowCost
	}
	if fc.ShowLastResponse != nil {
		cfg.ShowLastResponse = *fc.ShowLastResponse
	}
	if fc.ShowDuration != nil {
		cfg.ShowDuration = *fc.ShowDuration
	}
	if fc.ShowMessages != nil {
		cfg.ShowMessages = *fc.ShowMessages
	}
	if fc.ShowLines != nil {
		cfg.ShowLines = *fc.ShowLines
	}
	if len(fc.Colors) > 0 {
		cfg.Colors = make(map[string]theme.SegmentOverride, len(fc.Colors))
		for k, v := range fc.Colors {
			cfg.Colors[k] = theme.SegmentOverride{Bg: v.Bg, Fg: v.Fg, Bold: v.Bold}
		}
	}
}

// loadEnv applies PIGO_STATUSLINE_* overrides on top of the config file.
func loadEnv(cfg *Config) {
	if v := strings.TrimSpace(os.Getenv("PIGO_STATUSLINE_STYLE")); v != "" {
		if norm, ok := NormalizeStyle(v); ok {
			cfg.Style = norm
		}
	}
	if v := strings.TrimSpace(os.Getenv("PIGO_STATUSLINE_THEME")); v != "" {
		cfg.Theme = strings.ToLower(v)
	}
	if v := strings.TrimSpace(os.Getenv("PIGO_STATUSLINE_BAR")); v != "" {
		if norm, ok := NormalizeBarStyle(v); ok {
			cfg.BarStyle = norm
		}
	}
	if v := strings.TrimSpace(os.Getenv("PIGO_STATUSLINE_CHARSET")); v != "" {
		if norm, ok := NormalizeCharset(v); ok {
			cfg.Charset = norm
		}
	}
	if v := strings.TrimSpace(os.Getenv("PIGO_STATUSLINE_DIR_STYLE")); v != "" {
		if norm, ok := NormalizeDirStyle(v); ok {
			cfg.DirStyle = norm
		}
	}
}

// saveConfigFile merges cfg into the JSON object at path, preserving unknown
// keys and existing colors, and writes it atomically.
func saveConfigFile(path string, cfg Config) error {
	p := strings.TrimSpace(path)
	if p == "" {
		p = defaultConfigPath()
	}
	if p == "" {
		return fmt.Errorf("cannot determine config path")
	}

	perm := os.FileMode(0o644)
	data := map[string]any{}
	if info, err := os.Stat(p); err == nil {
		if m := info.Mode().Perm(); m != 0 {
			perm = m
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return fmt.Errorf("read config file: %w", err)
		}
		trimmed := strings.TrimSpace(string(raw))
		if trimmed != "" {
			dec := json.NewDecoder(bytes.NewReader([]byte(trimmed)))
			dec.UseNumber()
			if err := dec.Decode(&data); err != nil {
				return fmt.Errorf("parse existing config JSON: %w", err)
			}
			if data == nil {
				data = map[string]any{}
			}
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("stat config file: %w", err)
	}

	data["theme"] = cfg.Theme
	data["style"] = cfg.Style
	data["bar_style"] = cfg.BarStyle
	data["charset"] = cfg.Charset
	data["dir_style"] = cfg.DirStyle
	data["compact_at"] = cfg.CompactAt
	data["multiline"] = cfg.Multiline
	data["show_thinking"] = cfg.ShowThinking
	data["show_tokens"] = cfg.ShowTokens
	data["show_cost"] = cfg.ShowCost
	data["show_last_response"] = cfg.ShowLastResponse
	data["show_duration"] = cfg.ShowDuration
	data["show_messages"] = cfg.ShowMessages
	data["show_lines"] = cfg.ShowLines
	if len(cfg.Colors) > 0 {
		colors := make(map[string]map[string]any, len(cfg.Colors))
		for k, ov := range cfg.Colors {
			m := map[string]any{}
			if ov.Bg != "" {
				m["bg"] = ov.Bg
			}
			if ov.Fg != "" {
				m["fg"] = ov.Fg
			}
			if ov.Bold != nil {
				m["bold"] = *ov.Bold
			}
			colors[k] = m
		}
		data["colors"] = colors
	}

	encoded, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config JSON: %w", err)
	}
	encoded = append(encoded, '\n')
	if err := writeFileAtomic(p, encoded, perm); err != nil {
		return fmt.Errorf("write config file: %w", err)
	}
	return nil
}

// writeFileAtomic writes data to path through a temp file in the same directory
// and renames it into place, creating parent directories as needed.
func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create directory: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".pigo-statusline-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod temp file: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("replace file: %w", err)
	}
	cleanup = false
	return nil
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
