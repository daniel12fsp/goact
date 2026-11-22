# Search Tower — Agent Hints

## What It Is

A rofi-like launcher. User types to fuzzy-filter items, Enter to select, Tab to switch modes.

## Modes (Tabs)

- **desktop** — launches apps from `.desktop` files. Items come from `$XDG_DATA_DIRS/applications`.
- **path mode** — finds and launches executables from `$PATH`. `TabTypePath` in config.

User flow: open → desktop → select item → Tab → path mode → filter → select → launch.

## Glossary (grep these to explore)

| Term | What it means |
|------|---------------|
| `desktop` / `DesktopTabSource` / `TabTypeDesktop` | Desktop entry mode |
| `path` / `PathTabSource` / `TabTypePath` | Path mode (`$PATH` executables) |
| `fuzzy` / `Matcher` | DP-based fuzzy search with diacritic normalization |
| `MatchSpan` / `Matches` | Rune-index match ranges threaded through to render highlighting |
| `applyHistoryBoost` | Reorders filtered items by history count descending |
| `HistoryEntry` | `{Exec string, Count int}` — persisted per-command usage |
| `historyMap` | `map[string]int` — in-memory exec→count lookup for boosting |
| `SearchTower` | Controller: owns tabs, history, `Items()`, `UIItems()`, `UISelect()` |
| `SearchTowerController` | UI interface consumed by the component |
| `SearchTowerComponent` | UI component: input field, key handling, rendering |
| `buildItemNode` | Splits label into dim/highlight segments for rendering |
| `TabItem` | `{ID, Label, Exec, MatchStr, Matches}` — single result item |
| `TabSource` | Interface: `GetItems`, `Filter`, `OnSelect` |
| `DesktopEntry` | Parsed `.desktop` file fields |

## Key Behaviors

- **Fuzzy search** matches desktop names and individual metadata fields independently (never pool characters across fields); PATH mode searches `MatchStr`. Launcher matchers preserve literal punctuation/symbols. Only label-relative spans are stored on `TabItem.Matches`.
- **History boosts sort order** — more frequently selected items rise to top.
- **History entries from desktop** (e.g. `firefox`) and **path mode** (e.g. `/usr/bin/firefox`) use different exec keys.
- **Highlighting** — `buildItemNode` splits label into styled text segments. Matched parts get highlight color, unmatched get dim.
- **Empty query** returns all items with no Matches (no highlighting). Expected.
- **Path mode currently only scans `$PATH`** — history entries not in current `$PATH` are invisible (known gap).
