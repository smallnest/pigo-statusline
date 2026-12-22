# pigo-statusline

A fast, zero-dependency Go statusline for Claude Code, following the layout and visual style of [agybar](https://github.com/smallnest/agybar).

```
 ~/games/treeline-downhill  ⎇ main ●  ✦ medium  ◔ ▰▰▰▰▰▰▰▰ 23% (45.1k/200.0k)
```

## Features

- Single static Go binary, no Node/npx startup cost.
- agybar-compatible rendering: 19 themes + `custom` overrides, styles `powerline`, `starship`, `badge`, `capsule`, `minimal`, `tui`; unicode/text charsets; progress bar styles `blocks`, `smooth`, `braille`, `slider`, `dots`, `micro`.
- Segments: working directory (short/basename/fish/full), Git branch + dirty flag (local `git status` fallback), model name, thinking enabled + effort level, context window usage with bar and token counts, optional session tokens/cost, last response time, session duration, prompt count, and lines added/removed.
- Two-line output for the ribbon styles: workspace/model/thinking/context on line 1, usage and metrics on line 2 (set `"multiline": false` to keep everything on one line); `tui` renders a multi-line boxed panel.
- Compact details (token counts; in `tui`, the label and bottom directory/Git rows) collapse when `terminal_width > 0` and below `--compact-at` columns (default 88). A missing `terminal_width` keeps the full layout.
- Context segment colors shift at 75% (warning) and 90% (critical); usage ≥ 90% also appends a `/compact` hint.

## Install

```bash
go build -o ~/.local/bin/pigo-statusline .
pigo-statusline setup
```

Then point at it in `~/.config/pigo/config.toml`:

```toml
[status_line]
type = "command"
command = "~/.local/bin/pigo-statusline"
```

## Commands

```
pigo-statusline [flags]                        render from stdin
pigo-statusline preview [flags]                preview styles, all themes, high-usage and compact layouts, and bar styles
pigo-statusline setup [flags]                  configure [status_line] in ~/.config/pigo/config.toml; visual flags are also saved to the config file
pigo-statusline theme [name]                   set persistent theme (no name: list available)
pigo-statusline style [name]                   set persistent style (minimal | powerline | starship | badge | capsule | tui)
pigo-statusline charset [unicode|text]         set persistent charset
pigo-statusline bar [style]                    set persistent bar style (blocks | smooth | braille | slider | dots | micro)
pigo-statusline config                         show active configuration
pigo-statusline version                        print version (also -v/--version)
pigo-statusline help                           print help (also -h/--help)
```

Flags may appear before or after the subcommand. Setter subcommands update only their own key in the config file, preserving unknown keys. Style `pill` is accepted as an alias for `capsule`.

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
  "multiline": true,
  "show_thinking": true,
  "show_tokens": false,
  "show_cost": false,
  "show_last_response": true,
  "show_duration": true,
  "show_messages": true,
  "show_lines": true,
  "colors": { "model": { "bg": "#191b29", "fg": "#fca7ea", "bold": true } }
}
```

`multiline`, `show_thinking`, `show_tokens`, `show_cost`, `show_last_response`, `show_duration`, `show_messages` and `show_lines` are config-file only (no flag or env var). `thinking.enabled` and `effort.level` render as `✦ On · medium` using the `state` segment color (also addressable as `thinking` / `effort`). Session duration (`cost.total_duration_ms`) and line counts (`cost.total_lines_added` / `total_lines_removed`) come from the stdin payload; cost prefers `cost.total_cost_usd` and falls back to transcript usage pricing for known Claude models. Last response time and prompt count are read from `transcript_path` (Claude Code's JSONL transcript or pigo's mirror); the metrics share the `tokens` segment color (also addressable as `metrics`). `colors` accepts segment names such as `directory`, `git`, `model`, `state`, `thinking`, `context`, `context_warning`, `context_critical`, `tokens`, `metrics`; `custom` uses the `dark` palette with these overrides.

Flags: `--style`, `--theme`, `--bar`, `--charset`, `--dir-style`, `--compact-at`, `--colors '<json>'`, `--config <path>`, `--settings <path>` (for `setup`), `--bin <path>` (for `setup`).

Environment: `PIGO_STATUSLINE_STYLE`, `PIGO_STATUSLINE_THEME`, `PIGO_STATUSLINE_BAR`, `PIGO_STATUSLINE_CHARSET`, `PIGO_STATUSLINE_DIR_STYLE`, `PIGO_STATUSLINE_CONFIG`, `PIGO_STATUSLINE_COLOR` (`truecolor`/`24bit` force 24-bit color; any other value forces 256-color).

## Development

```bash
go test ./...
go vet ./...
```

Theme definitions are adapted from agybar, MIT licensed.
