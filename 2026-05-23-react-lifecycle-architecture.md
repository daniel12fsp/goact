# Plan: Typed component lifecycle (React-ish), simpler + testable + memory-safe

## Summary (v1)

- Typed component runtime: `Component[T,P]` + `RuntimeComponent[T,P]` (typed state + typed immutable props).
- Deterministic/idempotent: `Render(ctx,state)` is **pure** and returns a pure-data `RenderTree` (no closures).
- Rendering is separated and headless:
  - `RenderTree` -> `layout` (flex + injected `Measurer` + bounded cache) -> positioned nodes + `HitIndex`
  - positioned nodes -> `render` -> closed-set `DrawOps`
  - `Frame{DrawOps,Hits}` -> injected `platform.Driver.Present`
- Platform behavior is injected via adapters (`toolkit/platform/*`), enabling fake adapters in tests.
- Framework owns the loop: window/host lifecycle, backpressure, metrics, focus, automation snapshots.
- Tree rebuild model: rebuild element tree every frame, reuse instances by `InstanceKey`, unmount removed keys via `Scope.Sweep`.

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
- Provide optional key helpers in `toolkit/component` for stable composition (apps/framework use; not part of `toolkit/dsl`):

```go
key := component.Key("counter").Child("row", id).InstanceKey()
```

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

### Composition (component tree vs render tree)

There are two distinct trees:

1) **Element tree** (components): built by `toolkit/dsl` and drives lifecycle/mount/unmount (`InstanceKey`, tokens, props).
2) **Render tree** (IR): produced by each component’s `Render()` and drives layout/draw/hit-test.

Rule (v1): a component’s `Render()` returns its **full render subtree** (it may create `Children` render nodes freely). Render nodes have no identity across frames; only `InstanceKey` does.

Component nesting/composition happens in the **element tree** (DSL). Render output stays pure data and contains no embedded component instances.

### Focus (framework-owned)

- Focus is owned by the framework and exposed via snapshot (`GetFocused`).
- A component declares focusable nodes via a `FocusID` (`ActionID` with `focus/...`) in its render output.
- Click on a focusable node focuses it **before** dispatching click.
- Click on a non-focusable node blurs.
- If the focused target disappears (node removed or becomes non-visible), framework auto-blurs and notifies.

### Events (React-ish, snapshot-friendly)

- Component handlers are **data-driven** (no closures in render tree).
- Author supplies local `ActionID`s; runtime qualifies targets with `InstanceKey`.
- `ActionID`s are author-supplied strings; dev-mode detects collisions within a component instance per frame.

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

## Repo layout + boundaries (revised)

One monorepo, **single root `go.mod`**. Enforce boundaries with `internal/` + (later) an import-lint rule.

Core rule: `toolkit/component` (and other core contracts) must not import `toolkit/platform/*`.

```
ui_toolkit/
├── go.mod
├── toolkit/
│   ├── log/                      ← KEEP: stable import path
│   ├── component/                ← core contracts: typed component runtime + events + Render IR
│   ├── dsl/                      ← element DSL: Component(key, token, props)
│   ├── renderdsl/                ← render builder DSL (JSX-ish feel) -> *component.RenderNode
│   ├── flex/                     ← headless flex engine (standalone)
│   ├── layout/                   ← headless layout: RenderTree + Measurer -> Positioned nodes + HitIndex (uses flex)
│   ├── render/                   ← headless renderer: Positioned nodes -> []DrawOp (closed set)
│   ├── framework/                ← runtime loop: mount/rebuild + layout + render + event dispatch + snapshots
│   ├── platform/                 ← platform contracts + adapters (injected)
│   │   ├── driver.go              ← Driver interface + InputEvent types
│   │   ├── x11/
│   │   ├── png/
│   │   └── headless/
│   ├── automation/
│   └── helper/
├── apps/
│   └── counter/
└── test/
    └── integration/
```

Removed (after migration): `toolkit/flux`, `toolkit/runtime`, `toolkit/ui/components`, `toolkit/monitor`.

"Plugins" in this plan are **static** (compile-time) and extend only adapters/services (platform drivers, metrics, automation hooks). They do **not** extend IR or DrawOps kinds.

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

### OnEvent composition helpers (optional)

Goal: keep render output pure-data, but make `OnEvent` less repetitive.

Provide small helpers in `toolkit/component` (optional; components may still write `switch`):

```go
type Handler func(ctx context.Context, ev Event) (handled, stop bool)

func Chain(h ...Handler) Handler

// Exact-match helpers
func OnActionExact(ns ActionNS, action ActionID, fn func()) Handler

// Prefix-match helpers (uses ActionID.Match)
func OnAction(ns ActionNS, head string, fn func(parts []string)) Handler
```

### Event model (ActionID)

All event payloads are pure data. Render output carries **no closures**. Events target `{InstanceKey, ActionID}`.

```go
type EventKind int

const (
    EventClick EventKind = iota
    EventScroll
    EventChange
    EventFocusChange
)

// ActionID is a namespaced, parseable identifier.
// Encoding: "{ns}/{part0}/{part1}/...".
// Namespace `ns` is one of: click|scroll|change|focus.
// Parts are restricted to `[A-Za-z0-9._-]` (no escaping in v1).
// In dev/test, construction validates; prod may skip/cheap-check.

type ActionNS string

const (
    ActionClick  ActionNS = "click"
    ActionScroll ActionNS = "scroll"
    ActionChange ActionNS = "change"
    ActionFocus  ActionNS = "focus"
)

type ActionID string

func Action(ns ActionNS, parts ...string) ActionID

// Match checks namespace and prefix without allocations; returns remaining parts.
func Match(a ActionID, ns ActionNS, head string) (rest []string, ok bool)

type Target struct {
    Instance InstanceKey
    Action   ActionID
}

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

Validation policy:
- dev/test: namespace mismatch (e.g. click event targeting `scroll/...`) is an **error** (test-failing)
- prod: ignore + rate-limited log

Semantics:
- Click/Scroll bubble: deepest target first; bubble up component instance parents until `stop==true`.
- Change routes only to the focused target (no bubbling).
- FocusChange is direct notification to the owning component.
- `ActionID` collisions (per trigger field) inside a single component instance per frame => error (dev/tests).

### Focus

Framework tracks focused target as:

```go
type FocusTarget struct {
    Instance InstanceKey
    FocusID  ActionID // must be "focus/..."
}
```

Snapshot exposes `GetFocused() (FocusTarget, bool)`. (dev/test validates namespace).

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

## Rendering pipeline (separated, testable)

Core constraint: `Render(ctx,state)` is **pure + deterministic** (no host reads, no time/random/global reads). Any host interaction occurs in `DidMount`/`Go`/`OnEvent` and pushes results via `SetState`.

Pipeline per frame:

1) `Render()` produces `RenderTree` (pure data IR)
2) `layout.Compute(tree, measurer)` produces positioned nodes + hit index (headless)
3) `render.BuildDrawOps(layoutResult)` produces `[]DrawOp` (headless, closed set)
4) injected platform `Driver.Present(frame)` displays it

Backpressure: **at most 1 pending render request** (coalesced).

### Render IR contract

- `component.RenderNode` remains an exported struct contract (snapshot-friendly).
- Authors are encouraged to use `toolkit/renderdsl` so they never write `Kind:` manually.

`RenderNode` carries typed style and action targets (all `ActionID`):

```go
type Kind string

const (
    KindText   Kind = "text"
    KindRow    Kind = "row"
    KindColumn Kind = "column"
    KindButton Kind = "button"
    // closed set in v1
)

type RenderNode struct {
    Kind     Kind
    Text     string
    Children []*RenderNode

    // Event/focus targets (pure data):
    OnClick  ActionID // ns=click
    OnScroll ActionID // ns=scroll
    OnChange ActionID // ns=change (used for focused text input)
    FocusID  ActionID // ns=focus

    Style Style
}

type Style struct {
    // v1: minimal subset; extended later.
    Flex FlexStyle
}

type FlexStyle struct {
    Direction Direction      // for containers
    Justify   JustifyContent // for containers
    Align     AlignItems     // for containers
    GapPx     int            // for containers

    Grow   float32 // for items
    Shrink float32 // for items
    BasisPx int    // for items (0 = intrinsic)

    MinWpx, MinHpx int
    MaxWpx, MaxHpx int
    AlignSelf AlignItems // item override; zero => inherit
}
```

### `toolkit/renderdsl` (JSX-ish feel, no closures)

`renderdsl` is optional sugar over the IR:

```go
return ui.Tree(
  ui.Column(
    ui.Gap(8),
    ui.Textf("Count: %d", state),
    ui.Button("+1", ui.OnClick(component.Action(component.ActionClick, "inc"))),
  ),
), nil
```

Implementation note: `renderdsl` uses **struct-based opts** (`type Opt interface{ apply(*RenderNode) }`) to avoid closure allocations.

Composition helpers (pure):
- `ui.Children(nodes...)` (variadic convenience)
- `ui.If(cond, node)` (returns `nil` if false)
- `ui.For(slice, fn)` (maps to `[]*RenderNode`)

### Headless layout + hit-testing

Layout is a headless package (`toolkit/layout`) that consumes `RenderTree` + a platform `Measurer` and produces deterministic positioning + a pure-data hit index.

#### Flex engine scope

- `toolkit/flex` is a standalone engine (`Container` + `[]Item` + parent size -> `[]Rect`).
- v1 flex scope:
  - container: direction (row/col), justify-content, align-items (no baseline), gap
  - item: grow/shrink/basis(px), min/max clamps, align-self
  - no wrap, no align-content, no margin/padding in the engine (planned v2)

#### Measurer contract (injected)

Layout never hardcodes text metrics.

```go
type Measurer interface {
    MeasurerID() uint64 // stable per driver/font config
    TextSize(text string, style component.Style) (w, h int)
}
```

Layout owns a **bounded, per-runtime measurement cache** (no globals) keyed by `(measurerID, kind, content, styleFingerprint)`.

#### Layout outputs (stable, testable)

No pointer-keyed maps; use per-frame indices:

```go
type PositionedNode struct {
    Index    int
    Instance component.InstanceKey
    Rect     flex.Rect

    Kind     component.Kind
    Text     string

    OnClick  component.ActionID
    OnScroll component.ActionID
    OnChange component.ActionID
    FocusID  component.ActionID
}

type HitRegion struct {
    Index    int
    Instance component.InstanceKey
    Action   component.ActionID
    Rect     flex.Rect
}

type LayoutResult struct {
    Tree  *component.RenderTree
    Nodes []PositionedNode
    Hits  []HitRegion
}
```

Validation:
- ActionID uniqueness per `(InstanceKey, frame, trigger field)` (dev/test error)
- ActionID namespace must match trigger field (`OnClick` => `click/...`, `OnChange` => `change/...`, etc.)


### Headless render (DrawOps)

Renderer (`toolkit/render`) turns `LayoutResult` into a closed set of backend-agnostic draw primitives.

```go
type DrawOpKind int

const (
    OpDrawText DrawOpKind = iota
    OpDrawRect
    OpClipRect
    // OpDrawImage (v2)
)

type DrawOp struct {
    Kind DrawOpKind
    Rect flex.Rect
    Text string // for text
    // color/font later
}

type Frame struct {
    DrawOps []DrawOp
    Hits    []layout.HitRegion
    // optional debug/metrics
}
```

Determinism rule: same `(state, props, input)` must produce identical `Frame` ordering/values (dev/test asserts).

### Platform driver (injected adapter)

Platform backends live under `toolkit/platform/*` and are injected into `framework` (static plugins).

`framework` depends only on the `platform.Driver` interface:

```go
type Driver interface {
    Measurer() layout.Measurer

    // Poll yields raw input (coords/buttons/keys). Framework maps coords -> HitRegion -> Event.
    Poll(ctx context.Context) (InputEvent, error)

    // Present draws a fully-built headless frame.
    Present(ctx context.Context, f Frame) error

    Close() error
}
```

Testing strategy: use a fake `Driver` + fake `Measurer`, drive `Poll()` events, and assert on produced `Frame{DrawOps,Hits}` (no OS deps).

---

## Automation/testing: immutable runtime snapshot

Flux is removed as a write-path, but we keep deterministic reads.

- After each render, runtime builds an immutable snapshot:
  - `GetState(id)` / `GetAllState()` (typed snapshot design TBD per slice)
  - `GetFocused()`

Automation must support both:
- semantic targeting (resolve `{InstanceKey, ActionID}` to a region then click via real click path)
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
- Implement pipeline wiring:
  - `layout.Engine` (owns bounded measurement cache)
  - `render` to build `[]DrawOp`
  - injected `platform.Driver` for `Measurer/Poll/Present`
- Add metrics counters:
  - `setStateCalls`, `renderRequestsDropped`, `framesRendered`, `layoutDuration`, `renderDuration`, `presentDuration`.
- Add stress test: high-frequency updates + slow `Present`; assert coalescing + no leak + cache bounded.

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
