# Searchtower

Keyboard-driven app launcher + file runner. Floating 600×600 popup. Fuzzy-filter → select → execute → close.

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
