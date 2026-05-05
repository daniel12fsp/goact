# ui_toolkit — Go workspace

Framework code is in `./toolkit/` (flex, automation, displayer X11, png).
Apps using the framework are in `./apps/`.

## Guardrails

- `toolkit` must not import `bar`, `demo`, or `search_tower`.
- Interface-first: consume interfaces, not concrete types. Flag cross-boundary concrete imports as violations.
- Component implementations: `*.component.go`. Interface definitions: `*.interfaces.go`.
- State changes via `flux.Store`. No direct mutation.
- Images via `render.ImageProvider` (inject, do not call concrete image loaders directly).
- Modules receive `ModuleHost` via factory. Use it for config, scheduling, and events.
- Display backend access must go through `DisplayBackend`/`BarSurface` interfaces only.
- Log through `toolkit/log`. Every error path must be logged.
- Tests colocated (`*_test.go`).
- Never use `//nolint:`. Fix the issue instead of suppressing it.

## Agent feedback loop

- If you discover a repeated rule, recurring fix, or common pitfall used across tasks, add a short note to `AGENTS.md` under a relevant section.
- Keep each new note concrete and testable (what to do, what to avoid, where it applies).
- Do not add one-off task noise; only add guidance that is likely to be reused.

## Token efficiency

- Be concise by default: short answers, minimal filler, and only necessary context.
- Prefer bullets/checklists over long prose.
- When editing code, report only: files changed, what changed, and required follow-ups.

## Test policy

- Tests are writable. When changing an existing assertion, ask first: explain why the assertion is wrong and what you propose to change it to.
- Hard stop: do not finish a task until `./scripts/verify.sh` has been run and exits with code `0`.
- `golangci-lint run` is mandatory (enforced by `./scripts/verify.sh`) and must exit `0`.
- If verification fails, fix issues and rerun until it exits `0`.
- Final response must include the verify command and exit code.

```bash
./scripts/verify.sh
```
