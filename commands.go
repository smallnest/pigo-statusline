package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// loadFileOnlyConfig returns defaults merged with the resolved config file,
// without environment overrides.
func loadFileOnlyConfig(opts cliOptions) (Config, string) {
	path := resolveConfigPath(opts.configPath)
	cfg := defaultConfig()
	loadConfigFileFrom(path, &cfg)
	return cfg, path
}

func runSetTheme(opts cliOptions, stdout, stderr io.Writer) int {
	args := opts.positionals[1:]
	if len(args) == 0 {
		fmt.Fprintf(stdout, "Available themes: %s\n", themeListForError())
		return 0
	}
	name, ok := normalizeTheme(args[0])
	if !ok {
		fmt.Fprintf(stderr, "pigo-statusline: Unknown theme %q. Available: %s\n", args[0], themeListForError())
		return 1
	}
	cfg, path := loadFileOnlyConfig(opts)
	cfg.Theme = name
	if err := saveConfigFile(path, cfg); err != nil {
		fmt.Fprintf(stderr, "pigo-statusline: Failed to save config: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Theme set to %s (%s)\n", name, path)
	return 0
}

func runSetStyle(opts cliOptions, stdout, stderr io.Writer) int {
	args := opts.positionals[1:]
	if len(args) == 0 {
		fmt.Fprintf(stdout, "Available styles: %s\n", strings.Join(ValidStyles(), ", "))
		return 0
	}
	st, ok := NormalizeStyle(args[0])
	if !ok {
		fmt.Fprintf(stderr, "pigo-statusline: Unknown style %q. Available: %s\n", args[0], strings.Join(ValidStyles(), ", "))
		return 1
	}
	cfg, path := loadFileOnlyConfig(opts)
	cfg.Style = st
	if err := saveConfigFile(path, cfg); err != nil {
		fmt.Fprintf(stderr, "pigo-statusline: Failed to save config: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Style set to %s (%s)\n", st, path)
	return 0
}

func runSetCharset(opts cliOptions, stdout, stderr io.Writer) int {
	args := opts.positionals[1:]
	if len(args) == 0 {
		fmt.Fprintf(stdout, "Available charsets: %s\n", strings.Join(ValidCharsets(), ", "))
		return 0
	}
	cs, ok := NormalizeCharset(args[0])
	if !ok {
		fmt.Fprintf(stderr, "pigo-statusline: Unknown charset %q. Available: %s\n", args[0], strings.Join(ValidCharsets(), ", "))
		return 1
	}
	cfg, path := loadFileOnlyConfig(opts)
	cfg.Charset = cs
	if err := saveConfigFile(path, cfg); err != nil {
		fmt.Fprintf(stderr, "pigo-statusline: Failed to save config: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Charset set to %s (%s)\n", cs, path)
	return 0
}

func runSetBar(opts cliOptions, stdout, stderr io.Writer) int {
	args := opts.positionals[1:]
	if len(args) == 0 {
		fmt.Fprintf(stdout, "Available bar styles: %s\n", strings.Join(ValidBarStyles(), ", "))
		return 0
	}
	bs, ok := NormalizeBarStyle(args[0])
	if !ok {
		fmt.Fprintf(stderr, "pigo-statusline: Unknown bar style %q. Available: %s\n", args[0], strings.Join(ValidBarStyles(), ", "))
		return 1
	}
	cfg, path := loadFileOnlyConfig(opts)
	cfg.BarStyle = bs
	if err := saveConfigFile(path, cfg); err != nil {
		fmt.Fprintf(stderr, "pigo-statusline: Failed to save config: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Bar style set to %s (%s)\n", bs, path)
	return 0
}

func runShowConfig(opts cliOptions, stdout, stderr io.Writer) int {
	cfg, err := resolveConfig(opts)
	if err != nil {
		fmt.Fprintf(stderr, "pigo-statusline: %v\n", err)
		return 1
	}
	path := resolveConfigPath(opts.configPath)
	fmt.Fprintf(stdout, "Config file: %s\n", path)
	fmt.Fprintf(stdout, "  theme:       %s\n", cfg.Theme)
	fmt.Fprintf(stdout, "  style:       %s\n", cfg.Style)
	fmt.Fprintf(stdout, "  charset:     %s\n", cfg.Charset)
	fmt.Fprintf(stdout, "  bar_style:   %s\n", cfg.BarStyle)
	fmt.Fprintf(stdout, "  dir_style:   %s\n", cfg.DirStyle)
	fmt.Fprintf(stdout, "  compact_at:  %d\n", cfg.CompactAt)
	fmt.Fprintf(stdout, "  show_model:  %v\n", cfg.ShowModel)
	fmt.Fprintf(stdout, "  show_tokens: %v\n", cfg.ShowTokens)
	fmt.Fprintf(stdout, "  show_cost:   %v\n", cfg.ShowCost)
	return 0
}

func defaultSettingsPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join(".claude", "settings.json")
	}
	return filepath.Join(home, ".claude", "settings.json")
}

// resolveBinPath returns the explicit --bin path (made absolute when relative),
// or the running executable resolved through symlinks.
func resolveBinPath(flagPath string) (string, error) {
	binPath := strings.TrimSpace(flagPath)
	if binPath == "" {
		exe, err := os.Executable()
		if err != nil {
			return "", fmt.Errorf("resolve executable path: %w", err)
		}
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		return exe, nil
	}
	if !filepath.IsAbs(binPath) {
		abs, err := filepath.Abs(binPath)
		if err != nil {
			return "", fmt.Errorf("resolve binary path: %w", err)
		}
		binPath = abs
	}
	return binPath, nil
}

// configureStatusLine merges statusLine.type and statusLine.command into the
// Claude Code settings JSON at settingsPath, preserving all other keys and the
// existing file mode (0600 for new files).
func configureStatusLine(settingsPath, binPath string) (string, error) {
	p := strings.TrimSpace(settingsPath)
	if p == "" {
		p = defaultSettingsPath()
	}
	if p == "" {
		return "", fmt.Errorf("cannot determine settings path")
	}

	perm := os.FileMode(0o600)
	data := map[string]any{}
	if info, err := os.Stat(p); err == nil {
		if m := info.Mode().Perm(); m != 0 {
			perm = m
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return "", fmt.Errorf("read settings file: %w", err)
		}
		trimmed := strings.TrimSpace(string(raw))
		if trimmed != "" {
			dec := json.NewDecoder(bytes.NewReader([]byte(trimmed)))
			dec.UseNumber()
			if err := dec.Decode(&data); err != nil {
				return "", fmt.Errorf("parse existing settings JSON: %w", err)
			}
			if data == nil {
				data = map[string]any{}
			}
		}
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("stat settings file: %w", err)
	}

	statusLine := map[string]any{}
	if existing, ok := data["statusLine"].(map[string]any); ok && existing != nil {
		for k, v := range existing {
			statusLine[k] = v
		}
	}
	statusLine["type"] = "command"
	statusLine["command"] = binPath
	data["statusLine"] = statusLine

	encoded, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal settings JSON: %w", err)
	}
	encoded = append(encoded, '\n')
	if err := writeFileAtomic(p, encoded, perm); err != nil {
		return "", fmt.Errorf("write settings file: %w", err)
	}
	return p, nil
}

func runSetup(opts cliOptions, stdout, stderr io.Writer) int {
	binPath, err := resolveBinPath(opts.binPath)
	if err != nil {
		fmt.Fprintf(stderr, "pigo-statusline: Failed to resolve executable path: %v\n", err)
		return 1
	}
	updatedPath, err := configureStatusLine(opts.settingsPath, binPath)
	if err != nil {
		fmt.Fprintf(stderr, "pigo-statusline: Failed to configure settings.json: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Updated %s (command: %s)\n", updatedPath, binPath)

	if opts.hasVisualFlags() {
		cfg, path := loadFileOnlyConfig(opts)
		if err := applyOptionsToConfig(&cfg, opts); err != nil {
			fmt.Fprintf(stderr, "pigo-statusline: %v\n", err)
			return 1
		}
		if err := saveConfigFile(path, cfg); err != nil {
			fmt.Fprintf(stderr, "pigo-statusline: Failed to save config: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "Updated %s\n", path)
	}
	return 0
}
