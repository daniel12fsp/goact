# Plan: Remove cross-bar singleton interference (scoped component instances)

## Weak point / why change is needed
Current DSL (`toolkit/dsl.Component`) caches module instances in a **package-global** `sync.Map` (`componentInstances`). Two bars (or two framework runtimes) that build trees with the same module names will share the same `RuntimeComponent` pointers. This causes:

- Config overwrite across bars/monitors (e.g. traybar/workspace MonitorConfig clobbering)
- Start/Stop / poller ownership conflicts
- Non-deterministic rendering (visual regressions, ERR segments) when lifecycles are per-app but instances are global

## Goal
Make module instances **scoped per runtime/app** (per bar instance / per framework runtime), while still allowing **dedupe within a single app tree** when desired.

## Architecture changes

### 1) Introduce a per-runtime instance scope
**New file:** `toolkit/dsl/scope.go`

Add:
- `type Scope struct { mu sync.Mutex; instances map[string]components.RuntimeComponent }`
- `func NewScope() *Scope`
- `func (s *Scope) Component(def components.ComponentDef, props map[string]any) Element`

Semantics:
- Determine identity key:
  - If `props["name"]` is a non-empty string: use it
  - Else use `def.ComponentName()`
- Cache instances **inside the Scope** only.
- Store instance pointer on DSL element exactly as today (`props[dsl.PropModuleInstance] = inst`).

This yields React-like identity behavior per app, not global.

### 2) Remove (or deprecate) global singleton caching
**File:** `toolkit/dsl/dsl.go`

Remove:
- `var componentInstances sync.Map`

Change `dsl.Component(def, props)` behavior to avoid cross-runtime sharing:
- Option A (preferred): `dsl.Component` always creates a **fresh** instance (no caching).
- Option B: keep `dsl.Component` but implement as `NewScope().Component(...)` (still fresh per call).

Either way, global caching is gone.

### 3) Update apps to build trees using a Scope
Replace direct uses of `dsl.Component(...)` in app render/build functions.

Target files (expected):
- `apps/bar/render.go`
- `apps/demo/...` (where it composes components)
- `apps/search_tower/...`

Pattern:
- Create a scope at the top-level render/build entrypoint:
  - `scope := dsl.NewScope()`
- Replace `dsl.Component(cpu.CPU, ...)` with `scope.Component(cpu.CPU, ...)`.

Result:
- 2 bars => 2 scopes => 2 independent module sets
- Within one bar tree, repeated component identity (`name`) can still dedupe.

### 4) Clarify identity / allow multiple instances if needed
Policy:
- Component identity key uses `props["name"]` when provided.
- Callers can intentionally create multiple instances by using different names (`cpu#1`, `cpu#2`, etc.).

### 5) Lifecycle remains owned by `toolkit/ui/components.App`
This plan assumes module lifecycle is invoked by the component system (App), not by apps/bar.

App should:
- Collect runtime modules from the node tree
- Start them once per app (dedupe by pointer)
- Stop them on app Stop

Scoped instances make pointer-dedupe safe and prevent cross-bar interference.

## Tests to add/adjust

### New unit tests: scoped isolation
**Package:** `toolkit/dsl`

Add tests:
- Two different scopes produce different module pointers for same def/name.
- Same scope returns same module pointer for same def/name.

### Update/remove tests that encode broken behavior
There is a traybar test demonstrating shared-singleton multi-monitor overwrites.
After scoped instances, that behavior should no longer occur.

Replace with:
- Two bars (two scopes) do not share pointers.
- MonitorConfig does not cross-clobber.

## Rollout / compatibility notes
- Removing global caching may change behavior for callers relying on implicit singleton semantics across runtimes. That reliance is the bug.
- For in-tree dedupe, use `Scope`.

## Verification
Run:
- `gofmt -s -w .`
- `UNIT_TIMEOUT=2m INTEGRATION_TIMEOUT=2m ./scripts/verify.sh`

Expected:
- Integration visual regression stable
- No cross-bar/module interference due to shared pointers
