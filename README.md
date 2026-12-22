# pigo-statusline

A fast, zero-dependency Go powerline statusline for Claude Code, following the layout and visual style of [agybar](https://github.com/smallnest/agybar).

```
 ~/games/treeline-downhill  ⎇ main ●  ✦ medium  ◔ ▰▰▰▰▰▰▰▰ 23% (45.1k/200.0k)
```

## Features

- Single static Go binary, no Node/npx startup cost.
- agybar-compatible rendering: 19 themes + `custom` overrides, styles `powerline`, `starship`, `badge`, `capsule`, `minimal`, `tui`; unicode/text charsets; progress bar styles `blocks`, `smooth`, `braille`, `slider`, `dots`, `micro`.
- Segments: working directory (short/basename/fish/full), Git branch + dirty flag (local `git status` fallback), model name, context window usage with bar and token counts, optional session tokens/cost.
- Single-line output for the ribbon styles; `tui` renders a multi-line boxed panel. Compact details collapse below `--compact-at` columns (default 88) or when `terminal_width` is missing.
- Context usage ≥ 90% appends a `/compact` hint.

## Install

```bash
go build -o ~/.local/bin/pigo-statusline .
```

Then point Claude Code at it in `~/.claude/settings.json`:

```json
{
  "statusLine": {
    "type": "command",
    "command": "~/.local/bin/pigo-statusline"
  }
}
```

## Commands

```
pigo-statusline [flags]                        render from stdin (existing behavior)
pigo-statusline preview [flags]                preview all styles, themes, responsive layouts
pigo-statusline setup [flags]                  configure ~/.claude/settings.json
pigo-statusline theme <name>                   set persistent theme
pigo-statusline style <style>                  set persistent style (minimal | powerline | starship | badge | capsule | tui)
pigo-statusline charset <unicode|text>         set persistent charset
pigo-statusline bar <blocks|smooth|braille|slider|dots|micro>  set persistent progress bar style
pigo-statusline config                         show active configuration
pigo-statusline version                        print version (also -v/--version)
pigo-statusline help                           print help (also -h/--help)
```

## Configuration

Priority: CLI flags > environment variables > config file > defaults.

Config file: `~/.config/pigo/pigo-statusline.json` (or `PIGO_STATUSLINE_CONFIG`):

```json
{
  "theme": "dark",
  "style": "powerline",
  "bar_style": "blocks",
  "charset": "unicode",
  "dir_style": "short",
  "compact_at": 88,
  "show_tokens": false,
  "show_cost": false,
  "colors": { "model": { "bg": "#191b29", "fg": "#fca7ea", "bold": true } }
}
```

Flags: `--style`, `--theme`, `--bar`, `--charset`, `--dir-style`, `--compact-at`, `--colors '<json>'`, `--config <path>`, `--settings <path>`, `--bin <path>`.

Environment: `PIGO_STATUSLINE_STYLE`, `PIGO_STATUSLINE_THEME`, `PIGO_STATUSLINE_BAR`, `PIGO_STATUSLINE_CHARSET`, `PIGO_STATUSLINE_DIR_STYLE`, `PIGO_STATUSLINE_CONFIG`, `PIGO_STATUSLINE_COLOR` (`truecolor` | `256`).

## Development

```bash
go test ./...
go vet ./...
```

Theme definitions are copied from agybar (`internal/theme`), MIT licensed.
