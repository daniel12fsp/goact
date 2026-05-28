# Go Run Apps DAG Spec

## DAG

```mermaid
flowchart TD
  A[Define objective and acceptance gates] --> B[Confirm Go command-package layout]
  B --> C[Move reusable app packages out of apps/*]
  C --> D[Create apps/bar/main.go command]
  C --> E[Create apps/sample/main.go command]

  A --> F[Lock core runtime contracts]
  F --> G[Define app runner contract]
  F --> H[Define render pipeline contract]
  F --> I[Define platform adapter contract]

  G --> J[Implement headless app runner]
  H --> K[Wire headless renderer path]
  I --> L[Verify headless driver parity]
  J --> M[Headless bar smoke test]
  K --> M
  L --> M
  J --> N[Headless sample smoke test]
  K --> N
  L --> N

  I --> O[Replace X11 stubs with runnable X11 driver]
  H --> P[Replace X11 renderer stub with runnable raster/present path]
  O --> Q[X11 lifecycle: init poll present close]
  P --> Q
  Q --> R[X11 bar smoke test]
  Q --> S[X11 sample smoke test]

  D --> T[go run ./apps/bar]
  E --> U[go run ./apps/sample]
  R --> T
  S --> U
  M --> T
  N --> U

  T --> V[Final verification]
  U --> V
```

## Critical constraint

`go run ./apps/bar` and `go run ./apps/sample` require those directories to be `package main`.

Current repo has reusable packages in:

- `apps/bar` as `package bar`
- `apps/sample` as `package sample`

So `main.go` cannot be added there without a package conflict. Required fix: move reusable app code to non-command packages first, then make `apps/*` command-only.

Recommended target layout:

```txt
apps/
  bar/
    main.go              # package main only
  sample/
    main.go              # package main only
internal/
  apps/
    bar/                 # reusable bar app package
    sample/              # reusable sample app package
core/                    # contracts/runtime stay here
adapter/
  headless/              # pure-Go platform adapter
  x11/                   # real X11 adapter, not final stub
renderer/
  headless/              # pure-Go rasterizer
  x11/                   # real X11 presentation/raster path, not final stub
```

## Acceptance gates

1. `go test ./...` passes.
2. `go run ./apps/bar` starts the bar app through X11 by default.
3. `go run ./apps/sample` starts the sample app through X11 by default.
4. Both apps can run through headless mode for deterministic tests.
5. `apps/bar/main.go` and `apps/sample/main.go` contain wiring only: config, services, runtime, adapter, runner.
6. No rendering logic or platform logic lives in `apps/*/main.go`.
7. X11 adapter does not return `ErrX11Unavailable` in the normal runnable build path.
8. Frame loop avoids unnecessary work when runtime is not dirty.
9. Runtime respects frame budget: 60 FPS target, 16.67 ms total frame time, UI work under 1-2 ms where measured.

## Task definitions

| ID | Task | Depends on | Done when |
|---|---|---|---|
| A | Define objective and acceptance gates | none | This spec names final commands and constraints. |
| B | Confirm Go command-package layout | A | `apps/bar` and `apps/sample` are reserved for `package main`. |
| C | Move reusable app packages out of `apps/*` | B | Existing `package bar` and `package sample` code imports from `internal/apps/...` or equivalent. |
| D | Create `apps/bar/main.go` command | C, G, I | File compiles as `package main`; no app/render/platform logic. |
| E | Create `apps/sample/main.go` command | C, G, I | File compiles as `package main`; no app/render/platform logic. |
| F | Lock core runtime contracts | A | `core` owns lifecycle, driver, renderer-facing contracts, event model, clock/scheduler seams. |
| G | Define app runner contract | F | One runner can launch bar/sample with injected app, driver, renderer, scheduler, clock. |
| H | Define render pipeline contract | F | App render tree can become layout/draw ops and be rasterized by headless or X11. |
| I | Define platform adapter contract | F | Headless and X11 satisfy same core driver/lifecycle surface. |
| J | Implement headless app runner | G | Runner works without display and supports deterministic fake clock/scheduler. |
| K | Wire headless renderer path | H | Render output reaches headless pixel buffer/golden snapshots. |
| L | Verify headless driver parity | I | Headless supports init, poll, present, size, close, cursor, clipboard, images, diagnostics. |
| M | Headless bar smoke test | J, K, L | Bar renders one deterministic frame headlessly. |
| N | Headless sample smoke test | J, K, L | Sample renders one deterministic frame headlessly. |
| O | Replace X11 driver stub | I | X11 driver can init display/window, poll events, present, close. |
| P | Replace X11 renderer stub | H | X11 render path can present visible placeholder frame. |
| Q | X11 lifecycle integration | O, P | Init -> poll -> render -> present -> close works. |
| R | X11 bar smoke test | Q | Bar opens a minimal visible X11 window/frame. |
| S | X11 sample smoke test | Q | Sample opens a minimal visible X11 window/frame. |
| T | `go run ./apps/bar` | D, M, R | Command starts bar app using default X11 path. |
| U | `go run ./apps/sample` | E, N, S | Command starts sample app using default X11 path. |
| V | Final verification | T, U | Tests pass and both commands run. |

## Missing requirements to resolve next

1. X11 dependency choice: pure Xlib binding, cgo Xlib, xgb, GLFW, SDL, or other.
2. Build tags: whether X11 is default, optional, or replaced by headless in CI.
3. Exit behavior for `go run`: close window, Esc key, Ctrl+C, timeout flag, or all.
4. CLI flags: `--headless`, `--width`, `--height`, `--fps`, `--duration`, `--snapshot`.
5. Default app sizes: bar likely fixed height; sample likely normal window size.
6. Render scope for first milestone: placeholder frame only vs real app tree rendering.
7. Event scope for first milestone: close event only vs mouse/keyboard input.
8. Snapshot/golden contract for headless smoke tests.
9. Performance measurements and where diagnostics are emitted.
10. Error policy when X11 display is unavailable.
