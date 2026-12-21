package statusline

type symbolSet struct {
	powerlineRight string
	capsuleLeft    string
	capsuleRight   string
	model          string
	branch         string
	dirty          string
	context        string
	tokIn          string
	tokOut         string
	arrow          string
	dot            string
	barFull        string
	barPartial     string
	barEmpty       string
}

var unicodeSymbols = symbolSet{
	powerlineRight: "\ue0b0",
	capsuleLeft:    "\ue0b6",
	capsuleRight:   "\ue0b4",
	model:          "✦",
	branch:         "⎇",
	dirty:          "●",
	context:        "◔",
	tokIn:          "↑",
	tokOut:         "↓",
	arrow:          "→",
	dot:            "·",
	barFull:        "▰",
	barPartial:     "▱",
	barEmpty:       "▱",
}

var textSymbols = symbolSet{
	powerlineRight: "|",
	capsuleLeft:    "[",
	capsuleRight:   "]",
	model:          "*",
	branch:         "git:",
	dirty:          "+",
	context:        "ctx",
	tokIn:          "in ",
	tokOut:         "out ",
	arrow:          "->",
	dot:            "|",
	barFull:        "#",
	barPartial:     "+",
	barEmpty:       "-",
}
