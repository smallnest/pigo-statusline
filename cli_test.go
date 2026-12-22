package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func isolateEnv(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, key := range []string{
		"PIGO_STATUSLINE_CONFIG",
		"PIGO_STATUSLINE_STYLE",
		"PIGO_STATUSLINE_THEME",
		"PIGO_STATUSLINE_BAR",
		"PIGO_STATUSLINE_CHARSET",
		"PIGO_STATUSLINE_DIR_STYLE",
		"XDG_CONFIG_HOME",
	} {
		t.Setenv(key, "")
	}
	return home
}

func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(args, strings.NewReader(""), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func readJSONFile(t *testing.T, path string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("unmarshal %s: %v", path, err)
	}
	return m
}

func writeTestFile(t *testing.T, path, content string, perm os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), perm); err != nil {
		t.Fatal(err)
	}
}

func TestSetCommandsPersistToConfigFile(t *testing.T) {
	home := isolateEnv(t)
	cfgPath := filepath.Join(home, ".config", "pigo", "pigo-statusline.json")
	writeTestFile(t, cfgPath, `{
  "display": { "widthReserve": 12 },
  "colors": { "model": { "bg": "#191b29", "fg": "#fca7ea", "bold": true } }
}
`, 0o644)

	cases := []struct {
		name      string
		args      []string
		wantOut   string
		jsonKey   string
		jsonValue string
	}{
		{"theme", []string{"theme", "nord"}, "Theme set to nord (" + cfgPath + ")", "theme", "nord"},
		{"style pill alias", []string{"style", "pill"}, "Style set to capsule (" + cfgPath + ")", "style", "capsule"},
		{"charset", []string{"charset", "text"}, "Charset set to text (" + cfgPath + ")", "charset", "text"},
		{"bar", []string{"bar", "smooth"}, "Bar style set to smooth (" + cfgPath + ")", "bar_style", "smooth"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, out, errOut := runCLI(t, tc.args...)
			if code != 0 {
				t.Fatalf("exit=%d stderr=%q", code, errOut)
			}
			if !strings.Contains(out, tc.wantOut) {
				t.Errorf("stdout %q missing %q", out, tc.wantOut)
			}
			m := readJSONFile(t, cfgPath)
			if got, _ := m[tc.jsonKey].(string); got != tc.jsonValue {
				t.Errorf("%s = %q, want %q", tc.jsonKey, got, tc.jsonValue)
			}
		})
	}

	// Persistence across commands: all values plus unknown keys/colors survive.
	m := readJSONFile(t, cfgPath)
	for k, want := range map[string]string{"theme": "nord", "style": "capsule", "charset": "text", "bar_style": "smooth"} {
		if got, _ := m[k].(string); got != want {
			t.Errorf("final %s = %q, want %q", k, got, want)
		}
	}
	display, ok := m["display"].(map[string]any)
	if !ok || display["widthReserve"] != float64(12) {
		t.Errorf("display.widthReserve not preserved: %#v", m["display"])
	}
	colors, ok := m["colors"].(map[string]any)
	if !ok || colors["model"] == nil {
		t.Errorf("colors not preserved: %#v", m["colors"])
	}
}

func TestSetCommandsInvalidAndNoArg(t *testing.T) {
	isolateEnv(t)
	invalid := []struct {
		args     []string
		contains []string
	}{
		{[]string{"theme", "nope"}, []string{"nope", "dark", "custom"}},
		{[]string{"style", "nope"}, []string{"nope", "minimal", "tui"}},
		{[]string{"charset", "nope"}, []string{"nope", "unicode", "text"}},
		{[]string{"bar", "nope"}, []string{"nope", "blocks", "micro"}},
	}
	for _, tc := range invalid {
		code, _, errOut := runCLI(t, tc.args...)
		if code != 1 {
			t.Errorf("%v exit = %d, want 1", tc.args, code)
		}
		for _, want := range tc.contains {
			if !strings.Contains(errOut, want) {
				t.Errorf("%v stderr %q missing %q", tc.args, errOut, want)
			}
		}
	}

	lists := []struct {
		args     []string
		contains []string
	}{
		{[]string{"theme"}, []string{"Available themes:", "nord", "custom"}},
		{[]string{"style"}, []string{"Available styles:", "minimal", "capsule", "tui"}},
		{[]string{"charset"}, []string{"Available charsets:", "unicode", "text"}},
		{[]string{"bar"}, []string{"Available bar styles:", "blocks", "braille", "micro"}},
	}
	for _, tc := range lists {
		code, out, errOut := runCLI(t, tc.args...)
		if code != 0 {
			t.Errorf("%v exit = %d, stderr=%q", tc.args, code, errOut)
		}
		for _, want := range tc.contains {
			if !strings.Contains(out, want) {
				t.Errorf("%v stdout %q missing %q", tc.args, out, want)
			}
		}
	}
}

func TestConfigPrecedenceFileEnvFlags(t *testing.T) {
	home := isolateEnv(t)
	cfgPath := filepath.Join(home, ".config", "pigo", "pigo-statusline.json")
	writeTestFile(t, cfgPath, `{
  "theme": "gruvbox",
  "style": "badge",
  "bar_style": "dots",
  "charset": "text",
  "dir_style": "basename",
  "compact_at": 70
}`, 0o644)

	t.Setenv("PIGO_STATUSLINE_THEME", "nord")
	t.Setenv("PIGO_STATUSLINE_STYLE", "capsule")
	t.Setenv("PIGO_STATUSLINE_BAR", "smooth")
	t.Setenv("PIGO_STATUSLINE_CHARSET", "unicode")
	t.Setenv("PIGO_STATUSLINE_DIR_STYLE", "fish")

	// Env beats file.
	code, out, errOut := runCLI(t, "config")
	if code != 0 {
		t.Fatalf("config exit=%d stderr=%q", code, errOut)
	}
	for _, want := range []string{
		"Config file: " + cfgPath,
		"theme:       nord",
		"style:       capsule",
		"charset:     unicode",
		"bar_style:   smooth",
		"dir_style:   fish",
		"compact_at:  70",
		"show_model:  true",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("config output missing %q:\n%s", want, out)
		}
	}

	// Flags beat env, and flag syntax works before/after the subcommand.
	code, out, errOut = runCLI(t, "--theme", "everforest", "config", "--style=minimal", "--bar", "micro", "--charset=text", "--dir-style", "full", "--compact-at=100")
	if code != 0 {
		t.Fatalf("config with flags exit=%d stderr=%q", code, errOut)
	}
	for _, want := range []string{
		"theme:       everforest",
		"style:       minimal",
		"charset:     text",
		"bar_style:   micro",
		"dir_style:   full",
		"compact_at:  100",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("flagged config output missing %q:\n%s", want, out)
		}
	}
}

func TestConfigFlagOverridesEnvPath(t *testing.T) {
	home := isolateEnv(t)
	envCfg := filepath.Join(home, "env.json")
	flagCfg := filepath.Join(home, "flag.json")
	writeTestFile(t, envCfg, `{"theme":"nord"}`, 0o644)
	writeTestFile(t, flagCfg, `{"theme":"tokyo-night"}`, 0o644)
	t.Setenv("PIGO_STATUSLINE_CONFIG", envCfg)

	code, out, errOut := runCLI(t, "config")
	if code != 0 {
		t.Fatalf("exit=%d stderr=%q", code, errOut)
	}
	if !strings.Contains(out, "Config file: "+envCfg) || !strings.Contains(out, "theme:       nord") {
		t.Errorf("env config not used:\n%s", out)
	}

	code, out, errOut = runCLI(t, "config", "--config", flagCfg)
	if code != 0 {
		t.Fatalf("exit=%d stderr=%q", code, errOut)
	}
	if !strings.Contains(out, "Config file: "+flagCfg) || !strings.Contains(out, "theme:       tokyo-night") {
		t.Errorf("--config did not override env:\n%s", out)
	}
}

func TestUnknownFlagAndInvalidValueExitOne(t *testing.T) {
	isolateEnv(t)
	if code, _, errOut := runCLI(t, "--bogus"); code != 1 || !strings.Contains(errOut, "unknown flag") {
		t.Errorf("unknown flag exit=%d stderr=%q", code, errOut)
	}
	if code, _, errOut := runCLI(t, "config", "--style", "bogus"); code != 1 || !strings.Contains(errOut, "minimal") {
		t.Errorf("invalid style exit=%d stderr=%q", code, errOut)
	}
}

func TestSetupMergesSettingsAndConfig(t *testing.T) {
	home := isolateEnv(t)
	settingsPath := filepath.Join(home, "pigo-config.toml")
	configPath := filepath.Join(home, "pigo.json")
	writeTestFile(t, settingsPath, `# Pigo configuration
connection = "custom"
theme = "dark"

[connections.custom]
provider = "openai-chat"

[status_line]
# keep the comment
type = "command"
command = "/old/bin"
enabled = false
padding = 2
`, 0o640)
	writeTestFile(t, configPath, `{
  "display": { "widthReserve": 8 },
  "colors": { "model": { "bg": "#111111", "fg": "#eeeeee" } }
}`, 0o644)

	args := []string{"setup", "--settings", settingsPath, "--bin", "/opt/pigo-statusline", "--config", configPath, "--theme", "nord", "--style", "badge"}
	code, out, errOut := runCLI(t, args...)
	if code != 0 {
		t.Fatalf("setup exit=%d stderr=%q", code, errOut)
	}
	if !strings.Contains(out, "Updated "+settingsPath+" (command: /opt/pigo-statusline)") {
		t.Errorf("stdout missing settings update: %q", out)
	}
	if !strings.Contains(out, "Updated "+configPath) {
		t.Errorf("stdout missing config update: %q", out)
	}

	rawSettings, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	settings := string(rawSettings)
	for _, want := range []string{
		"# Pigo configuration",
		"connection = \"custom\"",
		"theme = \"dark\"",
		"[connections.custom]",
		"provider = \"openai-chat\"",
		"[status_line]",
		"# keep the comment",
		"type = \"command\"",
		"command = \"/opt/pigo-statusline\"",
		"enabled = false",
		"padding = 2",
	} {
		if !strings.Contains(settings, want) {
			t.Errorf("settings missing %q:\n%s", want, settings)
		}
	}
	if strings.Contains(settings, "/old/bin") {
		t.Errorf("old command not replaced:\n%s", settings)
	}
	info, err := os.Stat(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o640 {
		t.Errorf("settings mode = %o, want 640", info.Mode().Perm())
	}

	cfg := readJSONFile(t, configPath)
	if cfg["theme"] != "nord" || cfg["style"] != "badge" {
		t.Errorf("config not updated: %#v", cfg)
	}
	if display, _ := cfg["display"].(map[string]any); display["widthReserve"] != float64(8) {
		t.Errorf("config unknown key lost: %#v", cfg["display"])
	}
	if colors, _ := cfg["colors"].(map[string]any); colors["model"] == nil {
		t.Errorf("config colors lost: %#v", cfg["colors"])
	}

	// Idempotent second run produces identical files.
	firstConfig, _ := os.ReadFile(configPath)
	code, _, errOut = runCLI(t, args...)
	if code != 0 {
		t.Fatalf("second setup exit=%d stderr=%q", code, errOut)
	}
	secondSettings, _ := os.ReadFile(settingsPath)
	secondConfig, _ := os.ReadFile(configPath)
	if settings != string(secondSettings) {
		t.Errorf("settings not idempotent:\nfirst=%s\nsecond=%s", settings, secondSettings)
	}
	if string(firstConfig) != string(secondConfig) {
		t.Errorf("config not idempotent:\nfirst=%s\nsecond=%s", firstConfig, secondConfig)
	}
}

func TestSetupDefaultSettingsPathAndMode(t *testing.T) {
	home := isolateEnv(t)
	code, out, errOut := runCLI(t, "setup", "--bin", "relative-pigo-bin")
	if code != 0 {
		t.Fatalf("setup exit=%d stderr=%q", code, errOut)
	}
	settingsPath := filepath.Join(home, ".config", "pigo", "config.toml")
	if !strings.Contains(out, "Updated "+settingsPath) {
		t.Errorf("stdout %q missing default settings path %q", out, settingsPath)
	}
	raw, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	settings := string(raw)
	if !strings.Contains(settings, "[status_line]\ntype = \"command\"\ncommand = \"") {
		t.Errorf("default config missing status_line table:\n%s", settings)
	}
	var cmd string
	for _, line := range strings.Split(settings, "\n") {
		if strings.HasPrefix(line, "command = \"") {
			cmd = strings.TrimSuffix(strings.TrimPrefix(line, "command = \""), "\"")
		}
	}
	if !filepath.IsAbs(cmd) {
		t.Errorf("relative --bin not made absolute: %q", cmd)
	}
	info, err := os.Stat(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("default settings mode = %o, want 600", info.Mode().Perm())
	}
}

func TestSetupAppendsStatusLineSection(t *testing.T) {
	home := isolateEnv(t)
	settingsPath := filepath.Join(home, "config.toml")
	writeTestFile(t, settingsPath, "theme = \"light-colorblind\"\n\n[connections.custom]\nprovider = \"openai-chat\"\n", 0o600)
	code, _, errOut := runCLI(t, "setup", "--settings", settingsPath, "--bin", "/opt/pigo-statusline")
	if code != 0 {
		t.Fatalf("setup exit=%d stderr=%q", code, errOut)
	}
	raw, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	got := string(raw)
	want := "theme = \"light-colorblind\"\n\n[connections.custom]\nprovider = \"openai-chat\"\n\n[status_line]\ntype = \"command\"\ncommand = \"/opt/pigo-statusline\"\n"
	if got != want {
		t.Errorf("config =\n%q\nwant\n%q", got, want)
	}
}

func TestPreviewShowsStylesThemesAndBars(t *testing.T) {
	isolateEnv(t)
	code, out, errOut := runCLI(t, "preview")
	if code != 0 {
		t.Fatalf("preview exit=%d stderr=%q", code, errOut)
	}
	plain := stripANSI(out)
	for _, want := range []string{
		"=== pigo-statusline preview (theme=dark, style=powerline, charset=unicode, bar=blocks) ===",
		"Styles (theme: dark)",
		"── style: minimal ──",
		"── style: powerline ──",
		"── style: starship ──",
		"── style: badge ──",
		"── style: capsule ──",
		"── style: tui ──",
		"Themes (style: starship)",
		"── theme: nord ──",
		"catppuccin-latte (light)",
		"high usage warning",
		"compact mode",
		"Progress Bar Styles (theme: dark)",
		"blocks",
		"smooth",
		"braille",
		"slider",
		"dots",
		"micro",
	} {
		if !strings.Contains(plain, want) {
			t.Errorf("preview output missing %q", want)
		}
	}

	// --style is reflected in the header and theme preview style.
	code, out, errOut = runCLI(t, "preview", "--style=badge", "--theme=nord")
	if code != 0 {
		t.Fatalf("preview flags exit=%d stderr=%q", code, errOut)
	}
	plain = stripANSI(out)
	for _, want := range []string{
		"=== pigo-statusline preview (theme=nord, style=badge, charset=unicode, bar=blocks) ===",
		"Themes (style: badge)",
	} {
		if !strings.Contains(plain, want) {
			t.Errorf("flagged preview output missing %q", want)
		}
	}
}

func TestTUIBoxedOutput(t *testing.T) {
	cfg := defaultConfig()
	cfg.Style = "tui"
	in := &Input{
		Workspace: &WorkspaceInfo{CurrentDir: "/nonexistent/pigo-tui-demo"},
		Model:     &ModelInfo{DisplayName: "Claude Opus"},
		ContextWindow: &ContextWindow{
			TotalInputTokens:  92400,
			TotalOutputTokens: 11600,
			ContextWindowSize: 200000,
			UsedPercentage:    ptr(52),
		},
		TerminalWidth: 120,
	}

	out := render(in, cfg)
	if !strings.Contains(out, "\n") {
		t.Fatalf("tui style should be multi-line, got %q", out)
	}
	if strings.Contains(out, "\x1b[48;") {
		t.Errorf("tui style should not use background blocks: %q", out)
	}
	plain := stripANSI(out)
	for _, want := range []string{"╭", "╰", "│", "Claude Opus", "52%"} {
		if !strings.Contains(plain, want) {
			t.Errorf("tui output missing %q:\n%s", want, plain)
		}
	}
	if !strings.Contains(plain, "pigo-tui-demo") {
		t.Errorf("tui bottom row missing directory:\n%s", plain)
	}

	textCfg := cfg
	textCfg.Charset = "text"
	textOut := stripANSI(render(in, textCfg))
	for _, want := range []string{"+", "-", "|"} {
		if !strings.Contains(textOut, want) {
			t.Errorf("text-charset tui output missing %q:\n%s", want, textOut)
		}
	}
	for _, boxRune := range []string{"╭", "╮", "╰", "╯", "│", "─"} {
		if strings.Contains(textOut, boxRune) {
			t.Errorf("text-charset tui output contains unicode box char %q:\n%s", boxRune, textOut)
		}
	}
}

func TestTUICompactOmitsBottomRow(t *testing.T) {
	cfg := defaultConfig()
	cfg.Style = "tui"
	in := &Input{
		Workspace:     &WorkspaceInfo{CurrentDir: "/nonexistent/pigo-tui-demo"},
		Model:         &ModelInfo{DisplayName: "Claude Opus"},
		ContextWindow: &ContextWindow{UsedPercentage: ptr(52), ContextWindowSize: 200000},
		TerminalWidth: 60,
	}
	plain := stripANSI(render(in, cfg))
	if strings.Contains(plain, "pigo-tui-demo") {
		t.Errorf("compact tui should omit bottom directory row:\n%s", plain)
	}
	if !strings.Contains(plain, "╭") || !strings.Contains(plain, "╰") {
		t.Errorf("compact tui missing borders:\n%s", plain)
	}
}
