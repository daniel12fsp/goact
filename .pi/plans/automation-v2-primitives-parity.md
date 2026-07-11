# Plan / Prompt — `automation/v2`: Harness & Test Primitives with X11/Headless Parity

Working directory: `/mnt/6e55b6e6-2f8f-4cf8-9f04-e2e2cfb28569/home/code/personal/ui_toolkit_v1`
Target package: `toolkit/automation/v2` (new; incremental migration from `toolkit/automation`)
Status: PLAN — approved for saving by user; implementation still requires a separate implementation request.

---

## 1. Goal

Build a small, complete set of exported automation primitives that an AI agent or Go test uses to launch an app, emulate a user, observe semantic state, wait for async behavior, assert conditions, checkpoint diffs, and report structured pass/fail.

Design priorities:
1. Determinism: same input yields same result; no fixed sleeps.
2. Token efficiency: compact semantic observations; no default pixel dumps or full render-node dumps.
3. Explainability: every action/assertion reports what happened and what changed.
4. Full X11/headless parity: every MVP primitive works in both backends through the same framework flow.
5. Incremental migration: migrate simple consumers first, then keyboard-heavy integration tests, then delete v1 when unused.

## 2. Mandatory X11/Headless Parity Contract

The previous plan's "headless-only MVP" is rejected. MVP must support both backends.

For every primitive added or changed:
- implement the primitive once in `automation/v2`, not separately per backend;
- select backend through injected `StartConfig.Mode`;
- drive both backends through the same framework session/frame code;
- use `renderer/headless.Rasterizer` for rasterization in both modes, matching `renderer/x11/doc.go`;
- keep platform-specific behavior confined to `core.Driver` adapters (`adapter/headless`, `adapter/x11`);
- add parity tests that execute the same scenario in headless and X11;
- when X11 is unavailable, X11 tests may skip only through explicit X11/Xvfb availability checks.

Required shared flow for both modes:

```text
driver.Poll
→ EventPipeline.Process
→ Runtime.MarkDirty when events/state require it
→ app.Render
→ ui.ConvertWithMountScope
→ layout.LayoutNode
→ EventPipeline.UpdateTree
→ EventPipeline.PropagateStatus / PropagateFocus
→ layout.BuildDrawOps
→ renderer/headless.Rasterizer.Rasterize
→ driver.Present
→ Runtime.EndFrame
```

No primitive may bypass this framework path in one backend.

## 3. Existing Building Blocks to Reuse

- `core.AppDefinition`, `core.Runtime`, `core.EventPipeline`, `core.Run` frame logic.
- `adapter/headless.Driver` for pure-Go offscreen mode.
- `adapter/x11.Driver` plus `testkit.XvfbHarness` for X11 mode.
- `renderer/headless.Rasterizer`, already documented as the rasterizer for both headless and X11 modes.
- `layout.LayoutNode`, `layout.BuildDrawOps`, hit regions, handler maps.
- `testkit.Diagnostics`, runtime counters, X11 parity helpers.
- `automation` v1 only as migration reference.

## 4. Backend Model

Add explicit backend selection:

```go
type BackendMode string

const (
    BackendHeadless BackendMode = "headless"
    BackendX11      BackendMode = "x11"
)

type StartConfig struct {
    Mode       BackendMode
    Width      int
    Height     int
    FPS        int
    Fixture    string
    AppFactory func(fixture string) (core.AppDefinition, error)
    XvfbPolicy testkit.XvfbPolicy
}
```

Tests must pass `Mode` explicitly. Production helpers may default later, but parity tests must not hide backend choice.

## 5. MVP Exported Primitive Surface

### Lifecycle and observation

```go
Start(cfg StartConfig) (*Session, error)
(s *Session) Reset(fixture string) error
(s *Session) Observe(req ObserveRequest) (Observation, error)
(s *Session) Snapshot() Snapshot
(s *Session) Find(sel Selector) ([]Ref, error)
```

### User emulation

```go
(s *Session) Click(sel Selector) (ActResult, error)
(s *Session) Type(sel Selector, text string) (ActResult, error)
(s *Session) ReplaceText(sel Selector, text string) (ActResult, error)
(s *Session) Press(keys ...Key) (ActResult, error)
(s *Session) Scroll(sel Selector, dx, dy int) (ActResult, error)
(s *Session) Focus(sel Selector) (ActResult, error)
(s *Session) Blur() (ActResult, error)
```

### Sync, assertion, evidence, finish

```go
(s *Session) WaitUntil(cond Condition, timeout time.Duration) error
(s *Session) Assert(a Assertion) error
(s *Session) AssertEventually(a Assertion, timeout time.Duration) error
(s *Session) ReadLogs(filter LogFilter) ([]LogEntry, error)
(s *Session) Checkpoint(name string, capture ...CaptureKind) Diff
(s *Session) Finish() Result
```

## 6. Session Internals

`Session` should own a backend-neutral runner rather than duplicating mode-specific behavior:

```go
type Session struct {
    mode      BackendMode
    driver    core.Driver
    app       core.AppDefinition
    runtime   *core.Runtime
    pipeline  *core.EventPipeline
    raster    *headless.Rasterizer
    mount     *ui.MountScope
    clock     core.Clock
    scheduler *testkit.Scheduler
    lastTree  render.RenderTree
    lastHits  []core.HitResult
}
```

Backend differences:
- Headless: create `adapter/headless.NewDriver(width, height)`.
- X11: start Xvfb when requested/needed, create `adapter/x11.NewDriver()`, initialize with same window config.

Everything after driver creation uses the same session step/frame methods.

## 7. Semantic Observation Contract

`Observe` returns compact semantic JSON-like state:

```text
role, name, text, value, enabled, visible, focused, selected, checked,
expanded, position, size, children
```

Rules:
- semantic observation is default;
- screenshot/golden capture is opt-in only;
- `Observe` renders/settles through the shared frame path once per request;
- selectors are resolved from fresh semantic/layout state, never stale node pointers;
- `Checkpoint` diffs semantic properties, not pixels by default.

## 8. Action and Wait Contract

Each action must:
1. refresh/observe enough state to resolve the selector;
2. re-resolve selector against the current tree;
3. inject backend-compatible events through the session driver/event route;
4. advance the shared framework flow until idle or timeout;
5. return `ActResult` with target, event list, and semantic changes.

No `time.Sleep` in `automation/v2`.

`ApplicationIdle` means:

```text
!Runtime.IsDirty()
&& !Runtime.IsPending()
&& driver event queue empty/settled
&& scheduler empty/settled
```

If queue emptiness is not currently exposed by all needed adapters, add a small framework/test seam instead of guessing.

## 9. Error Contract

Errors must follow project format and preserve causes with `%w`/structured ferror style.

Required automation error codes:
- `NO_MATCH`
- `AMBIGUOUS`
- `STALE_REFERENCE`
- `TIMEOUT`
- `UNSUPPORTED_BACKEND`
- `START_FAILED`
- `OBSERVE_FAILED`
- `ACTION_FAILED`
- `ASSERT_FAILED`

Each error includes operation, cause, minimal reproducing input, severity, and source.

## 10. Package Layout

```text
automation/v2/
  doc.go
  capabilities.go
  backend.go          # BackendMode, X11/headless construction seams
  session.go          # Start/Reset/Finish and shared runner ownership
  frame.go            # shared poll/process/render/layout/raster/present step
  observe.go          # Observe/Snapshot -> CompactNode
  selector.go         # Selector resolution, Ref, selector errors
  act.go              # Click/Type/ReplaceText/Scroll/Focus/Blur
  press.go            # first-class keyboard chords
  wait.go             # WaitUntil and ApplicationIdle
  assert.go           # Assert and AssertEventually
  logs.go             # ReadLogs
  checkpoint.go       # semantic checkpoint diff
  parity_test.go      # shared backend parity scenarios
  session_test.go
```

## 11. Ordered Implementation Steps

1. Add `automation/v2` package skeleton, `BackendMode`, `StartConfig`, `Session`, capability declarations.
2. Extract/build a shared session frame step that mirrors `core.Run` flow without starting an uncontrolled real-time loop.
3. Implement backend construction for headless and X11, including Xvfb lifecycle handling for tests.
4. Implement selector model and structured automation errors.
5. Implement `Observe`, `Snapshot`, and semantic compact tree construction.
6. Implement `WaitUntil(ApplicationIdle)` and bounded `AssertEventually`.
7. Implement actions: `Click`, `Type`, `ReplaceText`, `Press`, `Scroll`, `Focus`, `Blur`.
8. Implement `ReadLogs`, `Checkpoint`, and `Finish`.
9. Add backend parity tests for every primitive.
10. Migrate consumers in two passes:
    - first: `apps/searchtower/app/shorteditor_golden_test.go` because it is the simpler golden/geometry consumer;
    - later: `apps/searchtower/app/tower_integration_test.go` because it validates keyboard-heavy interaction flows.
11. After all imports of `toolkit/automation` are gone, delete v1 automation files in a separate cleanup change.

## 12. Migration Plan

### Migration 1 — simple validation target

File: `apps/searchtower/app/shorteditor_golden_test.go`

Intent:
- replace `automation.Snapshot` with `automation/v2` session snapshot/capture;
- keep existing two-column geometry assertions as direct layout checks where useful;
- add parity-backed snapshot/observe validation for the short editor fixture;
- prove the new session can render the existing short editor screen without changing app code.

Validation focus:
- default short editor semantic tree exists;
- expected parameter labels and placeholders are observable;
- optional screenshot/golden capture still works;
- headless and X11 produce the same semantic observation.

### Migration 2 — keyboard-heavy validation target

File: `apps/searchtower/app/tower_integration_test.go`

Intent:
- migrate from manual `core.EventPipeline`/layout orchestration and v1 snapshots to v2 primitives;
- use `Press`, `Type`, `Click`, `WaitUntil`, and `Assert` to validate actual user behavior;
- cover the known keyboard regression area: ArrowUp/Down, Enter, Escape, Tab.

Validation focus:
- typing filters entries with no manual pipeline setup;
- `Press(ArrowDown)` moves selection;
- `Press(Enter)` executes selected entry;
- `Press(Escape)` closes/cancels according to mode;
- semantic observations match across headless and X11.

## 13. Required Parity Tests

For each scenario, run the same test body with `BackendHeadless` and `BackendX11`:

- `Observe` returns the same compact semantic tree for a fixed fixture.
- `Click(selector)` focuses/activates the same target.
- `Type(selector, "g")` produces the same input value and filtered result.
- `Press(ArrowDown)` changes selection identically.
- `Press(Enter)` activates/executes identically.
- `Press(Escape)` closes/cancels identically.
- `WaitUntil(ApplicationIdle)` reaches the same settled state.
- `Checkpoint` reports the same semantic property diff.

Pixel parity is required only when screenshot/golden capture is requested, using existing parity helpers/artifacts.

## 14. Files Likely to Change

New:
- `automation/v2/doc.go`
- `automation/v2/capabilities.go`
- `automation/v2/backend.go`
- `automation/v2/session.go`
- `automation/v2/frame.go`
- `automation/v2/observe.go`
- `automation/v2/selector.go`
- `automation/v2/act.go`
- `automation/v2/press.go`
- `automation/v2/wait.go`
- `automation/v2/assert.go`
- `automation/v2/logs.go`
- `automation/v2/checkpoint.go`
- `automation/v2/*_test.go`

Migrated first:
- `apps/searchtower/app/shorteditor_golden_test.go`

Migrated later:
- `apps/searchtower/app/tower_integration_test.go`

Potential support seams, only if needed:
- `testkit/driver.go`
- `adapter/headless/driver.go`
- `adapter/x11/driver.go`
- `testkit/xvfb.go`

Reference only:
- `automation/automation.go`
- `automation/snapshot.go`
- `core/run.go`
- `core/runtime.go`
- `core/event_pipeline.go`
- `core/launch.go`
- `renderer/x11/doc.go`
- `renderer/headless/renderer.go`
- `testkit/harness.go`
- `testkit/x11_parity.go`
- `apps/searchtower/AGENTS.md`

## 15. Success Path Tests

- `shorteditor_golden_test.go` migrated and passing against v2.
- Short editor semantic observation includes expected fields: `format`, `utc`, `when`, `dry-run` and placeholders/flags.
- Headless/X11 parity tests pass for the short editor fixture.
- `tower_integration_test.go` later migrates keyboard tests to `Press`/`Type` without fixed sleeps.
- `Press(ArrowDown)` selection movement is tested through v2 in both modes.
- `Find` returns `NO_MATCH` for zero matches and `AMBIGUOUS` for multiple matches.
- `Checkpoint` reports semantic property-level changes.

## 16. Validation Commands

After core v2 implementation:

```sh
go test ./automation/v2/...
go test ./testkit/...
go test ./adapter/headless/...
go test ./adapter/x11/...
go test ./renderer/headless/...
```

After migration 1:

```sh
go test ./apps/searchtower/app -run 'TestShortEditor'
```

After migration 2:

```sh
go test ./apps/searchtower/app -run 'TestIntegration|TestTower|TestSearchtower'
```

Final quality gate:

```sh
./verify.sh
```

## 17. Risks / Rollback

- Risk: X11 availability makes tests flaky. Mitigation: use `testkit.XvfbHarness` and explicit skip only when unavailable.
- Risk: shared session step diverges from `core.Run`. Mitigation: copy the order from `core.Run` and add tests that assert event/focus/render ordering.
- Risk: semantic observation omits needed fields. Mitigation: add fields only when a migrated test needs them; keep default compact.
- Risk: driver queue emptiness is not uniformly observable. Mitigation: add a narrow adapter/test seam, not sleeps.
- Rollback: `automation/v2` is additive; app migrations can be reverted independently while v1 remains until final cleanup.
