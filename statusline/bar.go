package statusline

import (
	"math"
	"strings"
)

func barChars(style, charset string) (fillChar, halfChar, emptyChar string) {
	if strings.EqualFold(charset, "text") {
		switch strings.ToLower(strings.TrimSpace(style)) {
		case "dots":
			return "*", "*", "."
		case "micro":
			return "#", "#", "-"
		default:
			return "=", "=", "-"
		}
	}
	switch strings.ToLower(strings.TrimSpace(style)) {
	case "smooth":
		return "━", "╸", "─"
	case "braille":
		return "⣿", "⣤", "⣀"
	case "dots":
		return "•", "•", "•"
	case "micro":
		return "▪", "▪", "▪"
	default: // blocks
		return "▰", "▰", "▰"
	}
}

func sliderChars(charset string) (trackChar, thumbChar string) {
	if strings.EqualFold(charset, "text") {
		return "-", "o"
	}
	return "─", "•"
}

// ProgressBarOnBg mirrors agybar's ProgressBarOnBg: a filled/empty bar drawn
// with foreground-only switches so the segment background never resets.
// ProgressBarOnBg draws a filled/empty progress bar on the segment background.
func ProgressBarOnBg(pct float64, width int, style, charset string, seg SegmentColor, sym symbolSet) string {
	if width <= 0 {
		return ""
	}
	pct = clampPct(pct)
	normStyle := strings.ToLower(strings.TrimSpace(style))
	emptyCol := lerpRGB(seg.Bg, seg.Fg, 0.35)
	fg := func(c RGB) string { return ansiColors{truecolor: DetectTrueColor()}.fg(c) }

	if normStyle == "slider" {
		trackChar, thumbChar := sliderChars(charset)
		thumbIdx := int(math.Round(pct / 100 * float64(width-1)))
		if thumbIdx < 0 {
			thumbIdx = 0
		}
		if thumbIdx >= width {
			thumbIdx = width - 1
		}
		var b strings.Builder
		if pct == 0 {
			b.WriteString(fg(emptyCol))
			for i := 0; i < width; i++ {
				if i == 0 {
					b.WriteString(thumbChar)
				} else {
					b.WriteString(trackChar)
				}
			}
			b.WriteString(fg(seg.Fg))
			return b.String()
		}
		b.WriteString(fg(seg.Fg))
		for i := 0; i < width; i++ {
			switch {
			case i < thumbIdx:
				b.WriteString(trackChar)
			case i == thumbIdx:
				b.WriteString(ansiBoldOn)
				b.WriteString(thumbChar)
				b.WriteString(ansiBoldOff)
			default:
				b.WriteString(fg(emptyCol))
				b.WriteString(trackChar)
				b.WriteString(fg(seg.Fg))
			}
		}
		return b.String()
	}

	filledExact := (pct / 100) * float64(width)
	filledFull := int(math.Floor(filledExact))
	frac := filledExact - float64(filledFull)
	fillChar, halfChar, emptyChar := barChars(normStyle, charset)

	var b strings.Builder
	inEmpty := false
	b.WriteString(fg(seg.Fg))
	for i := 0; i < width; i++ {
		filled := i < filledFull || (i == filledFull && frac >= 0.35)
		if filled {
			if inEmpty {
				b.WriteString(fg(seg.Fg))
				inEmpty = false
			}
			if i < filledFull {
				b.WriteString(fillChar)
			} else {
				b.WriteString(halfChar)
			}
		} else {
			if !inEmpty {
				b.WriteString(fg(emptyCol))
				inEmpty = true
			}
			b.WriteString(emptyChar)
		}
	}
	if inEmpty {
		b.WriteString(fg(seg.Fg))
	}
	return b.String()
}

func lerpRGB(a, b RGB, t float64) RGB {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return RGB{
		R: uint8(float64(a.R) + (float64(b.R)-float64(a.R))*t),
		G: uint8(float64(a.G) + (float64(b.G)-float64(a.G))*t),
		B: uint8(float64(a.B) + (float64(b.B)-float64(a.B))*t),
	}
}
