package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// Statusline layout follows smallnest/agybar: assets on the left, usage on the
// right, rendered as a single powerline row. Claude Code has no quota/plan
// fields, so those segments are intentionally absent.
//
// Usage: claude-powerline [--style=powerline] [--theme=dark] [--bar=blocks]
//
//	[--charset=unicode] [--dir-style=short]
func main() {
	args := os.Args[1:]
	if hasFlag(args, "-h", "--help") {
		fmt.Print(usage)
		return
	}
	if hasFlag(args, "-v", "--version") {
		fmt.Println("claude-powerline (Go port of agybar layout) 1.0.0")
		return
	}
	cfg := defaultConfig()
	loadEnv(&cfg)
	loadConfigFile(&cfg)
	if err := applyArgs(&cfg, args); err != nil {
		fmt.Fprintln(os.Stderr, "claude-powerline:", err)
		os.Exit(2)
	}
	data, _ := io.ReadAll(os.Stdin)
	in, err := parseInput(data)
	if err != nil {
		fmt.Fprintln(os.Stderr, "claude-powerline:", err)
		os.Exit(1)
	}
	fmt.Print(render(in, cfg))
}

const usage = `claude-powerline - single-line powerline statusline for Claude Code

Flags:
  --style STYLE     powerline | minimal | starship | badge | capsule (default powerline)
  --theme NAME      dark (default), nord, tokyo-night, catppuccin-mocha, ...
  --bar STYLE       blocks | smooth | braille | slider | dots | micro (default blocks)
  --charset MODE    unicode | text (default unicode)
  --dir-style MODE  short | basename | fish | full (default short)
  --compact-at N    terminal width below which git/context details collapse (default 88)
  --colors JSON     per-segment overrides, e.g. '{"model":{"bg":"#191b29","fg":"#fca7ea"}}'
  -h, --help        show help
  -v, --version     show version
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
