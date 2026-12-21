package statusline

import (
	"fmt"
	"os"
	"strings"
)

const (
	ansiReset   = "\x1b[0m"
	ansiBoldOn  = "\x1b[1m"
	ansiBoldOff = "\x1b[22m"
)

// ansiColors holds the escape writers for the current color depth.
type ansiColors struct {
	truecolor bool
}

// DetectTrueColor reports whether the terminal prefers 24-bit color.
func DetectTrueColor() bool {
	if v := strings.ToLower(strings.TrimSpace(os.Getenv("PIGO_STATUSLINE_COLOR"))); v != "" {
		return v == "truecolor" || v == "24bit"
	}
	switch strings.ToLower(strings.TrimSpace(os.Getenv("TERM_PROGRAM"))) {
	case "apple_terminal":
		return false
	case "iterm.app", "wezterm", "vscode", "warpterminal", "ghostty", "alacritty", "kitty", "hyper", "tabby", "rio":
		return true
	}
	ct := strings.ToLower(strings.TrimSpace(os.Getenv("COLORTERM")))
	if ct == "truecolor" || ct == "24bit" {
		return true
	}
	term := strings.ToLower(strings.TrimSpace(os.Getenv("TERM")))
	if strings.Contains(term, "truecolor") || strings.Contains(term, "24bit") || strings.Contains(term, "direct") {
		return true
	}
	return !strings.HasSuffix(term, "256color") && term != "dumb"
}

func (c ansiColors) bg(rgb RGB) string {
	if c.truecolor {
		return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", rgb.R, rgb.G, rgb.B)
	}
	return fmt.Sprintf("\x1b[48;5;%dm", rgbToANSI256(rgb))
}

func (c ansiColors) fg(rgb RGB) string {
	if c.truecolor {
		return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", rgb.R, rgb.G, rgb.B)
	}
	return fmt.Sprintf("\x1b[38;5;%dm", rgbToANSI256(rgb))
}

func rgbToANSI256(c RGB) uint8 {
	to6 := func(v uint8) int {
		if v < 48 {
			return 0
		}
		if v < 115 {
			return 1
		}
		return (int(v) - 35) / 40
	}
	return uint8(16 + 36*to6(c.R) + 6*to6(c.G) + to6(c.B))
}
