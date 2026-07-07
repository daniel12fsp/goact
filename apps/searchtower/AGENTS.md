# Searchtower

Keyboard-driven app launcher + file runner. Floating 640×590 popup. Fuzzy-filter → select → execute → close.

Two modes share one UI:

- **command** — filter entries from `Mode` plugins. Execute on Enter.
- **path** (Tab on command entry) — browse filesystem. Locked command + picked path → `sh -c "cmd path"`.

Entry: `apps/searchtower/main.go` — `framework.Main(app.New(app.DefaultConfig()))`. No CLI flags.

## Keyboard Bindings

| Key          | Command mode           | Path mode                         |
| ------------ | ---------------------- | --------------------------------- |
| Escape       | Close                  | Back to command mode              |
| Tab          | Enter path mode        | Tab-complete path                 |
| Enter        | Execute + close        | Execute locked cmd + path + close |
| ArrowUp/Down | Move selection (wraps) | Same                              |
| ArrowLeft    | —                      | Parent directory                  |
| ArrowRight   | —                      | Into selected directory           |
| Blur         | Close                  | Close                             |

Short modes (reached via the `short` group drill-in) keep these universal
rows: **Blur always closes**; **ArrowUp/Down** move the selection — the
highlighted action in the short action list, field focus in the parameter
editor, and the scroll position in the dry-run output. **Escape** drills
back out (editor → action list → command → close). **Tab** is unused in
short modes so every screen shares one navigation grammar.

## Features

### Mode Plugin System

Data sources are `Mode` plugins implementing:

```go
type Mode interface {
    Name() string
    Entries() ([]Entry, error)
    Execute(entry Entry) error
}
```

`ModeRegistry` concatenates entries from all registered modes. `Execute` tries each mode until one succeeds. Configure via `Config{Modes: []Mode{...}}`.

**Built-in: `drun`** — scans XDG data directories (`/usr/share/applications`, `~/.local/share/applications`) for `.desktop` files. Parses `Name`, `Exec`, `Icon` keys. Entries cached after first load.

### Shared Chrome

Every mode renders inside the same chrome:

- **Header breadcrumb** — current mode plus context (`command`, `path > <command>`, `short actions`, `edit > <action>`, `output > <action>`).
- **Footer hints** — context-specific key grammar using ASCII text only for bitmap-font/headless parity.
- **Empty state** — zero-result lists render `No matches` instead of a blank panel.
- **Visual hierarchy** — idle rows are flat and muted; the selected row is the only glowing/accented result row.

### Command Mode

Default mode on launch. Text input auto-focused with placeholder "Type to search...".

- Real-time fuzzy filtering on every keystroke — no submit needed.
- ArrowUp/Down moves selection (wraps). Enter executes the selected entry via `Mode.Execute()` and closes the window.
- Tab locks the selected command and switches to path mode.
- Escape closes the window.
- Click directly on a row selects and executes.

### Path Mode

Activated by pressing Tab on a command entry. Locks the selected command and switches to filesystem browsing.

- **Input** — path prompt starting at `~/`. Parsed as `dir + prefix`; empty input defaults to `$HOME`.
- **Directory navigation** — ArrowLeft goes to parent, ArrowRight enters selected directory.
- **History** — per-command MRU paths persisted to `~/.cache/searchtower/history.json` (JSON, 50-entry cap). History entries appear at top of list with max score.
- **Tab completion** — single match completes immediately with trailing `/` for dirs. Multiple matches complete to longest common prefix. Missing path components walk up to an existing ancestor and prefix-match the next component.
- **Execution** — Enter runs `sh -c "cmd path"`, saves path to history, closes window.

### Fuzzy Filtering

`Filter(query, entries)` converts each query token to lowercase and matches against `Label + " " + Meta`:

1. **Exact substring match** — highest score. Bonus for word-boundary position.
2. **Word-prefix match** — token appears at start of any space-delimited word.
3. **Fuzzy (character-order) match** — each token rune appears in order (non-contiguous). Lower score with gap penalty.

Non-matching entries are excluded. Results sorted by score descending. Zero-length query returns all entries.

Matched ranges are returned per entry. The list renders matched segments in accent color (cyan). Unmatched text is muted on idle rows and primary on the selected row.

### Icon Loading

Icons are loaded asynchronously off the render path (never blocks scrolling). Resolution chain:

- Absolute path with supported extension (`.png`, `.svg`, `.jpg`, `.jpeg`).
- Name lookup through XDG icon theme directories (`hicolor/*/apps`, `pixmaps`) with size fallback (`512x512` → `symbolic`).
- Thumbnailed to 24×24 and cached in memory.

### Configuration

```go
cfg := app.DefaultConfig()  // Modes: [NewDrunMode()]
cfg.Modes = []Mode{NewDrunMode(), myCustomMode}
tower, err := app.New(cfg)
```
