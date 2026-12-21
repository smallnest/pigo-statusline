# claude-powerline

A fast, zero-dependency Go powerline statusline for Claude Code, following the layout and visual style of [agybar](https://github.com/smallnest/agybar).

```
 ~/games/treeline-downhill  ⎇ main ●  ✦ medium  ◔ ▰▰▰▰▰▰▰▰ 23% (45.1k/200.0k)
```

## Features

- Single static Go binary, no Node/npx startup cost.
- agybar-compatible rendering: 19 themes + `custom` overrides, styles `powerline`, `starship`, `badge`, `capsule`, `minimal`; unicode/text charsets; progress bar styles `blocks`, `smooth`, `braille`, `slider`, `dots`, `micro`.
- Segments: working directory (short/basename/fish/full), Git branch + dirty flag (local `git status` fallback), model name, context window usage with bar and token counts, optional session tokens/cost.
- One-line output. Compact details collapse below `--compact-at` columns (default 88) or when `terminal_width` is missing.
- Context usage ≥ 90% appends a `/compact` hint.

## Install

```bash
go build -o ~/.local/bin/claude-powerline .
```

Then point Claude Code at it in `~/.claude/settings.json`:

```json
{
  "statusLine": {
    "type": "command",
    "command": "~/.local/bin/claude-powerline"
  }
}
```

## Configuration

Priority: CLI flags > environment variables > config file > defaults.

Config file: `~/.claude/claude-powerline.json` (or `CLAUDE_POWERLINE_CONFIG`):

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

Flags: `--style`, `--theme`, `--bar`, `--charset`, `--dir-style`, `--compact-at`, `--colors '<json>'`.

Environment: `CLAUDE_POWERLINE_STYLE`, `CLAUDE_POWERLINE_THEME`, `CLAUDE_POWERLINE_BAR`, `CLAUDE_POWERLINE_CONFIG`, `CLAUDE_POWERLINE_COLOR` (`truecolor` | `256`).

## Development

```bash
go test ./...
go vet ./...
```

Theme definitions are copied from agybar (`internal/theme`), MIT licensed.
