package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"pigo-statusline/theme"
)

const version = "1.0.0"

// cliOptions holds parsed command-line flags and positional arguments.
type cliOptions struct {
	theme    string
	themeSet bool

	style    string
	styleSet bool

	bar    string
	barSet bool

	charset    string
	charsetSet bool

	dirStyle    string
	dirStyleSet bool

	compactAt    int
	compactAtSet bool

	colors    map[string]theme.SegmentOverride
	colorsSet bool

	configPath   string
	configSet    bool
	settingsPath string
	settingsSet  bool
	binPath      string
	binSet       bool

	showHelp    bool
	showVersion bool
	positionals []string
}

// parseCLIArgs parses flags in --flag=value and --flag value forms, allowing
// flags before or after the subcommand. Non-flag arguments are collected as
// positionals; the first one selects the subcommand.
func parseCLIArgs(args []string) (cliOptions, error) {
	var opts cliOptions
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "-h", "--help":
			opts.showHelp = true
			continue
		case "-v", "--version":
			opts.showVersion = true
			continue
		}
		if strings.HasPrefix(arg, "--") {
			name := arg[2:]
			val := ""
			hasEq := false
			if idx := strings.IndexByte(name, '='); idx >= 0 {
				val = name[idx+1:]
				name = name[:idx]
				hasEq = true
			}
			switch name {
			case "theme", "style", "bar", "charset", "dir-style", "compact-at", "colors", "config", "settings", "bin":
				if !hasEq {
					if i+1 >= len(args) {
						return opts, fmt.Errorf("flag --%s requires a value", name)
					}
					i++
					val = args[i]
				}
				switch name {
				case "theme":
					opts.theme = val
					opts.themeSet = true
				case "style":
					opts.style = val
					opts.styleSet = true
				case "bar":
					opts.bar = val
					opts.barSet = true
				case "charset":
					opts.charset = val
					opts.charsetSet = true
				case "dir-style":
					opts.dirStyle = val
					opts.dirStyleSet = true
				case "compact-at":
					n, err := strconv.Atoi(strings.TrimSpace(val))
					if err != nil {
						return opts, fmt.Errorf("invalid --compact-at %q", val)
					}
					opts.compactAt = n
					opts.compactAtSet = true
				case "colors":
					colors, err := parseColorsJSON(val)
					if err != nil {
						return opts, err
					}
					opts.colors = colors
					opts.colorsSet = true
				case "config":
					opts.configPath = val
					opts.configSet = true
				case "settings":
					opts.settingsPath = val
					opts.settingsSet = true
				case "bin":
					opts.binPath = val
					opts.binSet = true
				}
			default:
				return opts, fmt.Errorf("unknown flag --%s", name)
			}
			continue
		}
		if strings.HasPrefix(arg, "-") && arg != "-" {
			return opts, fmt.Errorf("unknown flag %s", arg)
		}
		opts.positionals = append(opts.positionals, arg)
	}
	return opts, nil
}

func (opts cliOptions) hasVisualFlags() bool {
	return opts.themeSet || opts.styleSet || opts.charsetSet || opts.barSet ||
		opts.dirStyleSet || opts.compactAtSet || opts.colorsSet
}

// resolveConfig builds the effective config: defaults < config file < env < flags.
func resolveConfig(opts cliOptions) (Config, error) {
	cfg := defaultConfig()
	loadConfigFileFrom(resolveConfigPath(opts.configPath), &cfg)
	loadEnv(&cfg)
	if err := applyOptionsToConfig(&cfg, opts); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	opts, err := parseCLIArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "pigo-statusline: %v\n", err)
		return 1
	}
	if opts.showHelp {
		fmt.Fprint(stdout, usage)
		return 0
	}
	if opts.showVersion {
		printVersion(stdout)
		return 0
	}
	if err := validateOptions(opts); err != nil {
		fmt.Fprintf(stderr, "pigo-statusline: %v\n", err)
		return 1
	}

	if len(opts.positionals) > 0 {
		switch opts.positionals[0] {
		case "preview":
			return runPreview(opts, stdout, stderr)
		case "setup":
			return runSetup(opts, stdout, stderr)
		case "theme":
			return runSetTheme(opts, stdout, stderr)
		case "style":
			return runSetStyle(opts, stdout, stderr)
		case "charset":
			return runSetCharset(opts, stdout, stderr)
		case "bar":
			return runSetBar(opts, stdout, stderr)
		case "config":
			return runShowConfig(opts, stdout, stderr)
		case "version":
			printVersion(stdout)
			return 0
		case "help":
			fmt.Fprint(stdout, usage)
			return 0
		default:
			fmt.Fprintf(stderr, "pigo-statusline: unknown command %q\n", opts.positionals[0])
			return 1
		}
	}

	cfg, err := resolveConfig(opts)
	if err != nil {
		fmt.Fprintf(stderr, "pigo-statusline: %v\n", err)
		return 1
	}
	data, _ := io.ReadAll(stdin)
	in, err := parseInput(data)
	if err != nil {
		fmt.Fprintf(stderr, "pigo-statusline: %v\n", err)
		return 1
	}
	fmt.Fprint(stdout, render(in, cfg))
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func printVersion(w io.Writer) {
	fmt.Fprintf(w, "pigo-statusline (Go port of agybar layout) %s\n", version)
}

const usage = `pigo-statusline - single-line powerline statusline for Claude Code

Usage:
  pigo-statusline [flags]                        Read statusline JSON from stdin and render
  pigo-statusline preview [flags]                Preview all styles, themes, and responsive layouts
  pigo-statusline setup [flags]                  Configure ~/.claude/settings.json
  pigo-statusline theme <name>                   Set persistent theme
  pigo-statusline style <style>                  Set persistent style (minimal | powerline | starship | badge | capsule | tui)
  pigo-statusline charset <unicode|text>         Set persistent charset
  pigo-statusline bar <blocks|smooth|braille|slider|dots|micro>  Set persistent progress bar style
  pigo-statusline config                         Show active configuration
  pigo-statusline version                        Print version
  pigo-statusline help                           Show help

Flags:
  --style STYLE     minimal | powerline | starship | badge | capsule | tui (default powerline)
  --theme NAME      dark (default), nord, tokyo-night, catppuccin-mocha, ..., custom
  --bar STYLE       blocks | smooth | braille | slider | dots | micro (default blocks)
  --charset MODE    unicode | text (default unicode)
  --dir-style MODE  short | basename | fish | full (default short)
  --compact-at N    terminal width below which git/context details collapse (default 88)
  --colors JSON     per-segment overrides, e.g. '{"model":{"bg":"#191b29","fg":"#fca7ea"}}'
  --config PATH     custom config file path (default ~/.config/pigo/pigo-statusline.json)
  --settings PATH   custom Claude Code settings.json path (for setup)
  --bin PATH        custom binary path (for setup)
  -h, --help        show help
  -v, --version     show version

Environment:
  PIGO_STATUSLINE_STYLE      override style
  PIGO_STATUSLINE_THEME      override theme
  PIGO_STATUSLINE_BAR        override progress bar style
  PIGO_STATUSLINE_CHARSET    override charset
  PIGO_STATUSLINE_DIR_STYLE  override directory display style
  PIGO_STATUSLINE_COLOR      force color mode (truecolor | 256)
  PIGO_STATUSLINE_CONFIG     custom config file path
`

func hasFlag(args []string, names ...string) bool {
	for _, a := range args {
		for _, n := range names {
			if a == n {
				return true
			}
		}
	}
	return false
}

func parseInput(data []byte) (*Input, error) {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return &Input{}, nil
	}
	return decodeInput([]byte(trimmed))
}
