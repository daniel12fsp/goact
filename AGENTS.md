# ui_toolkit — Go workspace

frameworks folder - ./toolkit/ has flex, automation, displayer X11, png

apps that uses the framework is ./apps/

## Guardrails

- `toolkit` must not import `bar`, `demo`, or `search_tower`.
- Interface-first: consume interfaces, not concrete types. Flag cross-boundary concrete imports as violations.
- Component implementations: `*.component.go`. Interface definitions: `*.interfaces.go`.
- State changes via `flux.Store`. No direct mutation.
- Images via `render.ImageProvider` (inject, don't use directly).
- Modules get `ModuleHost` via factory. Use for config, scheduling, events.
- Display backend via `DisplayBackend`/`BarSurface` interfaces. No bypass.
- Log via `toolkit/log`. Every error path logged.
- Tests colocated (`*_test.go`).
- Never use `//nolint:`. Fix the issue, don't suppress.

## Tests

- Tests are writable. When changing an existing assertion, ask first: explain why the assertion is wrong and what you propose to change it to.
- Before finishing, all command bellow must pass (exit 0):

```bash
golangci-lint run
go build ./... && go clean -testcache
go test -count=1 -race -timeout 3m ./...
go test -count=1 -tags integration -timeout 3m ./test/integration/...
```
