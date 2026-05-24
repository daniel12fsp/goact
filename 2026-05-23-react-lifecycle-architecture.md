# Plan: Typed component lifecycle (React-ish), simpler + testable + memory-safe

## Summary (v1)

- Replace current mixed UI/runtime component model with a **typed component runtime**: `Component[T,P]` + `RuntimeComponent[T,P]` (typed state + typed props).
- **Single render authority**: `FrameworkRuntime` owns window/host lifecycle + render loop + backpressure + metrics.
- Remove Flux as the write-path; keep **immutable runtime snapshots** for automation/tests.
- Make lifecycle/concurrency **deterministic + leak-resistant** by construction.
- **Tree rebuild model**: App provides a root builder; runtime **rebuilds the element tree every frame**, reuses instances by `InstanceKey`, and unmounts removed keys via `Scope.Sweep`.

Non-goals (v1):

- No incremental reconciler/diff algorithm. We do **full rebuild + key-based reuse**.
- No “props update” lifecycle; **props are immutable per instance**.
- No tab navigation in v1 (click-to-focus + programmatic focus only).

---

## Locked decisions (acceptance criteria)

### Identity + nesting

- Component instances are keyed by **InstanceKey**, not by “component type name”.
- **Key is framework identity, not component business props.**
- `InstanceKey` resolution:
  1. explicit `key` parameter on the DSL component node (**required** for any repeated/dynamic list)
  2. fallback **static path key** (ok only for fixed trees)
- Nested/repeated components with different keys must be independent.

### Props (typed, immutable)

- **Compile-time typed at the DSL/component boundary; type-erased inside the runtime via interfaces (no `any` in DSL surface).**
  - Call sites pass a concrete props struct `P`.
  - DSL stores component props as `component.PropsBox`.
  - Runtime validates `props.Type() == token.PropsType()`; mismatch returns an error (and dev log), never panics.
- **Props are immutable per InstanceKey.**
  - Same key + different props **fingerprint** => error (all environments).
  - If props must change, the component must be remounted via a new key.
- **Performance rule:** props must be small “config objects”. Large data must not be passed as props (pass an ID; load via state/host).
- **Immutability by construction:** on boxing, props are **frozen** (deep-copied for slices/maps) and **fingerprinted once**; later comparisons are O(1).
  - Dev/tests enforce a props size budget (error); prod logs warn but still freezes.

### State + SetState

- `SetState` is a **pure value transform**:

```go
SetState(func(prev T) T)
```

- Reference fields (`map`, `slice`, pointers to shared data) are allowed only with **explicit copy-on-write** in the updater.
- Update ordering is preserved; render requests are coalesced.

### Concurrency

- Component authors do **not** manage waitgroups.
- Base component provides:

```go
Go(ctx, func(ctx context.Context) { ... })
```

Runtime tracks workers and waits at unmount.

- `SetState` after unmount is rejected (no-op + dev log).

### Lifecycle hooks (exported)

- Hooks are optional (marker interfaces / type assertions):
  - `DidMount(ctx, host) error`
  - `WillUnmount(ctx) error`

### Unmount ordering (deadlock-proof)

1. mark unmounted (reject future `SetState`)
2. cancel ctx
3. `WillUnmount`
4. wait workers

### Mount failure policy

- Mount is transactional depth-first.
- On first mount error: rollback already-mounted nodes in reverse order.

### Host subscriptions

- `Host.Subscribe` must be lifecycle-safe:

```go
Subscribe(ctx context.Context, events ...HostEventType) <-chan HostEvent
```

Unmount cancel must detach listeners (no leaked channels).

### Child structure authority

- Component `Render` returns **only its own root** shell (style/content/events).
- Runtime/framework is the **only author of structural children**.

### Focus (framework-owned)

- Focus is owned by the framework and exposed via snapshot (`GetFocused`).
- A component declares focusable nodes via a `FocusID` in its render output.
- Click on a focusable node focuses it **before** dispatching click.
- Click on a non-focusable node blurs.
- If the focused target disappears (node removed or becomes non-visible), framework auto-blurs and notifies.

### Events (React-ish, snapshot-friendly)

- Component handlers are **data-driven** (no closures in render tree).
- Author supplies local node IDs; runtime qualifies targets with `InstanceKey`.
- Node IDs are author-supplied strings; dev-mode detects collisions within a component instance per frame.

Event parity in v1:

- `Click` (bubbles)
- `Scroll` (bubbles)
- `Change` (focused target only; no bubbling)
- `FocusChange` (direct notification; no bubbling)

### Ownership / responsibilities

- `FrameworkRuntime` owns: window creation, host creation, event loop, render loop, backpressure, metrics, automation snapshot, focus state.
- `App` owns: root builder, mount/unmount orchestration, render traversal, event bubbling, scope eviction sweep.
- `Scope` owns: instance cache (key→instance). No lifecycle logic.

### Constructors + invariants

- Runtime types must not be created via struct literals.
- Use constructors (`NewScope`, `newComponentEntry`, etc.) with unexported fields.

### Compatibility / migration

- No “delete all tests” phase.
- Migrate in slices; remove shims + old tests only after parity gates pass.

---

## Folder restructure (revised)

Keep module paths stable unless there’s a measurable payoff.

```
ui_toolkit/
├── toolkit/
│   ├── log/                      ← KEEP: do NOT move to root (keeps import path stable)
│   ├── component/                ← NEW: typed component runtime
│   ├── widget/                   ← concrete widgets (container/input/dropdown/button/...)
│   ├── framework/                ← render loop + window + display backends + layout
│   ├── helper/
│   │   ├── monitor.go
│   │   └── safecast.go
│   ├── dsl/                      ← DSL updated: explicit key + typed props + TypeToken
│   ├── flex/
│   ├── render/
│   ├── apputil/
│   └── automation/
├── apps/
│   ├── bar/
│   ├── demo/
│   └── search_tower/
└── test/integration/
```

Removed (after full migration): `toolkit/flux`, `toolkit/runtime`, `toolkit/ui/components`, `toolkit/monitor`.

---

## Core APIs (v1)

### Component definition (author-facing): **TypeToken** (no Def object)

Authors should not provide a manual name/type string.

#### Typed component constructor token

We avoid per-component `Def` boilerplate by introducing an author-facing **token**.

```go
// TypeToken is stored in the element tree; it is type-erased.
// It provides stable component identity + props type validation + instance construction.

type TypeToken interface {
    ComponentType() reflect.Type
    PropsType() reflect.Type
    NewBoxed(props PropsBox) (any, error)
}

// Token constructs a stable TypeToken for a component type.
// Recommended usage: package-level `var Token = component.Token(...)`.
func Token[T any, P any](ctor func(P) RuntimeComponent[T, P]) TypeToken
```

- Tokens live in `apps/*` packages (app layer). Toolkit only depends on the `TypeToken` interface.
- Component type id is derived internally from `reflect.TypeOf(ctor result)` / generic binding.

#### Props boxing: freeze + fingerprint

```go
type PropsBox interface {
    Type() reflect.Type
    Fingerprint() uint64
    // unexported: unbox method used by Token.NewBoxed
}

func BoxProps[P any](p P) PropsBox
```

`BoxProps`:
- deep-freezes props (copy slices/maps)
- computes a fingerprint once (O(size(props)))
- enforces a dev/test size budget

At mount: `(key, token)` must match the existing instance; `props.Type` and `props.Fingerprint` must match.

### Typed component interface

```go
type RuntimeComponent[T any, P any] interface {
    Render(ctx context.Context, state T) (*RenderTree, error)
}

// Optional hooks

type HasDidMount interface {
    DidMount(ctx context.Context, host Host) error
}

type HasWillUnmount interface {
    WillUnmount(ctx context.Context) error
}

type HasOnEvent interface {
    OnEvent(ctx context.Context, ev Event) (handled bool, stop bool)
}

type HasRenderError[T any] interface {
    RenderError(ctx context.Context, state T, err error) *RenderTree
}
```

### Event model

All event payloads are pure data.

```go
type NodeID string

type ClickID NodeID

type ScrollID NodeID

type FocusID NodeID

type Target struct {
    Instance InstanceKey
    Node     NodeID
}

type EventKind int

const (
    EventClick EventKind = iota
    EventScroll
    EventChange
    EventFocusChange
)

type Event struct {
    Kind EventKind

    // Bubbled events:
    Target  Target
    Current InstanceKey

    // Click/Scroll
    Button int
    DeltaX int // scroll
    DeltaY int // scroll

    // Change (focused target only)
    Text string

    // FocusChange
    Focused bool
}
```

Semantics:
- Click/Scroll bubble: deepest target first; bubble up component instance parents until `stop==true`.
- Change routes only to the focused target (no bubbling).
- FocusChange is direct notification to the owning component.
- NodeID collisions inside a single component instance per frame => error (dev/tests).

### Focus

Framework tracks focused target as:

```go
type FocusTarget struct {
    Instance InstanceKey
    FocusID  FocusID
}
```

Snapshot exposes `GetFocused() (FocusTarget, bool)`.

### Base component helper

```go
type Component[T any, P any] struct {
    // unexported wiring
}

func (c *Component[T, P]) State() T
func (c *Component[T, P]) Props() P
func (c *Component[T, P]) SetState(fn func(prev T) T)
func (c *Component[T, P]) Go(ctx context.Context, fn func(ctx context.Context))

// Ergonomic construction helper
func New[T any, P any](initial T, props P, impl RuntimeComponent[T, P]) RuntimeComponent[T, P]
```

### Scope (instance cache)

```go
type InstanceKey string

type Scope struct {
    // unexported
}

func NewScope() *Scope

func (s *Scope) GetOrCreate(key InstanceKey, token TypeToken, props PropsBox) (inst any, created bool, err error)

// Sweep evicts instances that are no longer reachable from the rebuilt root.
func (s *Scope) Sweep(active map[InstanceKey]struct{}, unmount func(InstanceKey, any))
```

### DSL (author-facing): explicit key + token + typed props

```go
func Component[P any](key component.InstanceKey, token component.TypeToken, props P) Element
```

- DSL stores `(key, token, boxedProps)`.
- `key` is required for any repeated/dynamic list.

### Root setup + rebuild

`App` provides one safe entrypoint:

```go
func (a *App) SetRootBuilder(fn func() dsl.Element) error
```

Runtime behavior:
- each frame: `root := builder()`
- traverse root, mount/reuse instances by `InstanceKey`
- call `Scope.Sweep` to unmount removed keys

On rebuild error: keep last good tree/frame and return error to the caller (framework logs + halts updates).

---

## Host (revised)

Minimal and lifecycle-safe:

```go
type Host interface {
    Window() WindowHandle
    Monitor() MonitorInfo
    Subscribe(ctx context.Context, events ...HostEventType) <-chan HostEvent
    Config(path string) (io.ReadCloser, error)
}
```

Monitor discovery/parsing lives in `toolkit/helper/monitor`.

---

## Rendering + backend selection

- Render output stays `RenderTree/RenderNode` (single IR).
- No additional render DSL/builder in v1; component authors construct `RenderTree/RenderNode` directly.
- Single render loop in `FrameworkRuntime`.
- Backpressure: **at most 1 pending render request** (coalesced).
- Display backend selection (X11/PNG/headless) is configured via framework/runtime config (not DSL props).

`RenderNode` must carry event node IDs:

```go
type RenderNode struct {
    // ... content/style ...
    ClickID  ClickID
    ScrollID ScrollID
    FocusID  FocusID
}
```

Invisible nodes must not generate hit-test regions.

---

## Automation/testing: immutable runtime snapshot

Flux is removed as a write-path, but we keep deterministic reads.

- After each render, runtime builds an immutable snapshot:
  - `GetState(id)` / `GetAllState()` (typed snapshot design TBD per slice)
  - `GetFocused()`

Automation must support both:
- semantic targeting (resolve `{InstanceKey, NodeID}` to a region then click via real click path)
- coordinate targeting (`ClickAt(x,y)`) as an escape hatch

---

## Memory + leak prevention

- `Scope.Sweep` must evict instances for removed keys.
- `Subscribe(ctx, ...)` must detach listeners on ctx cancel.
- Unmount ordering must not deadlock blocking I/O loops (tray, etc).

---

## Implementation order (slice-based)

Goal: each slice keeps `./scripts/verify.sh` green.

### Slice 1: toolkit/component (new) + smallest demo path

- Implement core types: `Component[T,P]`, entries, Scope, mount/unmount, SetState(value-transform), worker tracking.
- Implement `TypeToken` + `Token(...)` and `PropsBox` (`BoxProps` freeze+fingerprint).
- Update DSL to accept `(key, token, typed props)`.
- Add contract-test harness (table tests) for lifecycle + props mismatch + sweep/unmount + worker tracking.

### Slice 2: toolkit/framework integration (minimal)

- FrameworkRuntime consumes new App/trees.
- Add metrics counters:
  - `setStateCalls`, `renderRequestsDropped`, `framesRendered`, `renderDuration`.
- Add stress test: high-frequency updates + slow render; assert no leak.

### Slice 3: migrate demo app

- Port demo components to typed runtime.
- Run harness + integration tests.

### Slice 4: migrate search_tower

### Slice 5+: migrate bar incrementally (one component group at a time)

---

## Parity gates (before removing a shim)

All must pass:

1. `./scripts/verify.sh` PASS
2. Old + new tests for the slice both pass (temporarily)
3. Integration tests for affected app path PASS
4. Automation APIs behave the same
5. Mount/unmount leak test PASS

---

## Verification

```bash
gofmt -s -w .
UNIT_TIMEOUT=2m INTEGRATION_TIMEOUT=2m ./scripts/verify.sh
```
