package main

type boxChars struct {
	topLeft     string
	topRight    string
	bottomLeft  string
	bottomRight string
	horizontal  string
	vertical    string
	teeLeft     string
	teeRight    string
}

type symbolSet struct {
	powerlineRight string
	capsuleLeft    string
	capsuleRight   string
	model          string
	thinking       string
	branch         string
	dirty          string
	context        string
	tokIn          string
	tokOut         string
	lastResponse   string
	duration       string
	messages       string
	linesAdded     string
	linesRemoved   string
	arrow          string
	dot            string
	barFull        string
	barPartial     string
	barEmpty       string
	box            boxChars
}

var unicodeSymbols = symbolSet{
	powerlineRight: "\ue0b0",
	capsuleLeft:    "\ue0b6",
	capsuleRight:   "\ue0b4",
	model:          "✦",
	thinking:       "✦",
	branch:         "⎇",
	dirty:          "●",
	context:        "◔",
	tokIn:          "↑",
	tokOut:         "↓",
	lastResponse:   "Δ",
	duration:       "⧗",
	messages:       "◆",
	linesAdded:     "+",
	linesRemoved:   "-",
	arrow:          "→",
	dot:            "·",
	barFull:        "▰",
	barPartial:     "▱",
	barEmpty:       "▱",
	box: boxChars{
		topLeft:     "╭",
		topRight:    "╮",
		bottomLeft:  "╰",
		bottomRight: "╯",
		horizontal:  "─",
		vertical:    "│",
		teeLeft:     "├",
		teeRight:    "┤",
	},
}

var textSymbols = symbolSet{
	powerlineRight: "|",
	capsuleLeft:    "[",
	capsuleRight:   "]",
	model:          "*",
	thinking:       "T",
	branch:         "git:",
	dirty:          "+",
	context:        "ctx",
	tokIn:          "in ",
	tokOut:         "out ",
	lastResponse:   "L",
	duration:       "T",
	messages:       "#",
	linesAdded:     "+",
	linesRemoved:   "-",
	arrow:          "->",
	dot:            "|",
	barFull:        "#",
	barPartial:     "+",
	barEmpty:       "-",
	box: boxChars{
		topLeft:     "+",
		topRight:    "+",
		bottomLeft:  "+",
		bottomRight: "+",
		horizontal:  "-",
		vertical:    "|",
		teeLeft:     "+",
		teeRight:    "+",
	},
}
