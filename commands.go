package main

import (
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
	fmt.Fprintf(stdout, "  multiline:   %v\n", cfg.Multiline)
	fmt.Fprintf(stdout, "  show_model:  %v\n", cfg.ShowModel)
	fmt.Fprintf(stdout, "  show_thinking: %v\n", cfg.ShowThinking)
	fmt.Fprintf(stdout, "  show_tokens: %v\n", cfg.ShowTokens)
	fmt.Fprintf(stdout, "  show_cost:   %v\n", cfg.ShowCost)
	fmt.Fprintf(stdout, "  show_last_response: %v\n", cfg.ShowLastResponse)
	fmt.Fprintf(stdout, "  show_duration: %v\n", cfg.ShowDuration)
	fmt.Fprintf(stdout, "  show_messages: %v\n", cfg.ShowMessages)
	fmt.Fprintf(stdout, "  show_lines:  %v\n", cfg.ShowLines)
	return 0
}

func defaultSettingsPath() string {
	if dir := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); dir != "" {
		return filepath.Join(dir, "pigo", "config.toml")
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join(".config", "pigo", "config.toml")
	}
	return filepath.Join(home, ".config", "pigo", "config.toml")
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

// configureStatusLine upserts the [status_line] table (type = "command",
// command = binPath) in the TOML config at settingsPath, preserving all other
// content and the existing file mode (0600 for new files).
func configureStatusLine(settingsPath, binPath string) (string, error) {
	p := strings.TrimSpace(settingsPath)
	if p == "" {
		p = defaultSettingsPath()
	}
	if p == "" {
		return "", fmt.Errorf("cannot determine settings path")
	}

	perm := os.FileMode(0o600)
	content := ""
	if info, err := os.Stat(p); err == nil {
		if m := info.Mode().Perm(); m != 0 {
			perm = m
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return "", fmt.Errorf("read config file: %w", err)
		}
		content = string(raw)
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("stat config file: %w", err)
	}

	encoded := upsertStatusLineTOML(content, binPath)
	if err := writeFileAtomic(p, encoded, perm); err != nil {
		return "", fmt.Errorf("write config file: %w", err)
	}
	return p, nil
}

// upsertStatusLineTOML rewrites type and command inside the [status_line]
// table, preserving the rest of the TOML document and any extra keys in that
// table. It appends the table when it does not exist.
func upsertStatusLineTOML(content, binPath string) []byte {
	typeLine := `type = "command"`
	commandLine := "command = " + quoteTOMLString(binPath)

	start := -1
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		if isStatusLineHeader(line) {
			start = i
			break
		}
	}
	if start == -1 {
		existing := strings.TrimRight(content, "\n")
		var b strings.Builder
		if strings.TrimSpace(existing) != "" {
			b.WriteString(existing)
			b.WriteString("\n\n")
		}
		b.WriteString("[status_line]\n")
		b.WriteString(typeLine)
		b.WriteByte('\n')
		b.WriteString(commandLine)
		b.WriteByte('\n')
		return []byte(b.String())
	}

	end := len(lines)
	for i := start + 1; i < len(lines); i++ {
		if isTOMLTableHeader(lines[i]) {
			end = i
			break
		}
	}

	body := lines[start+1 : end]
	rewritten := make([]string, 0, len(body)+2)
	seenType, seenCommand := false, false
	for _, line := range body {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && !strings.HasPrefix(trimmed, "#") {
			if eq := strings.IndexByte(trimmed, '='); eq >= 0 {
				switch strings.TrimSpace(trimmed[:eq]) {
				case "type":
					rewritten = append(rewritten, typeLine)
					seenType = true
					continue
				case "command":
					rewritten = append(rewritten, commandLine)
					seenCommand = true
					continue
				}
			}
		}
		rewritten = append(rewritten, line)
	}
	prefix := make([]string, 0, 2)
	if !seenType {
		prefix = append(prefix, typeLine)
	}
	if !seenCommand {
		prefix = append(prefix, commandLine)
	}

	newLines := make([]string, 0, len(lines)+len(prefix))
	newLines = append(newLines, lines[:start+1]...)
	newLines = append(newLines, prefix...)
	newLines = append(newLines, rewritten...)
	newLines = append(newLines, lines[end:]...)
	return []byte(strings.Join(newLines, "\n"))
}

func isTOMLTableHeader(line string) bool {
	t := strings.TrimSpace(line)
	return strings.HasPrefix(t, "[") && strings.Contains(t, "]")
}

func isStatusLineHeader(line string) bool {
	t := strings.TrimSpace(line)
	if !strings.HasPrefix(t, "[status_line]") {
		return false
	}
	rest := strings.TrimSpace(t[len("[status_line]"):])
	return rest == "" || strings.HasPrefix(rest, "#")
}

func quoteTOMLString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 || r == 0x7f {
				fmt.Fprintf(&b, `\u%04X`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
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
