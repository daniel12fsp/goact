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
- Slice 3A adds a controlled `KindInput` IR primitive with pure `toolkit/input` editing, renderer-native caret/selection, framework-owned focus/blink, and direct input events.
- Slice 3B uses the X11 counter app as the first app-level validation: count buttons plus controlled input mirrored to a label.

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

1. **Element tree** (components): built by `toolkit/dsl` and drives lifecycle/mount/unmount (`InstanceKey`, tokens, props).
2. **Render tree** (IR): produced by each component’s `Render()` and drives layout/draw/hit-test.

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

Slice 3A extends events for controlled input:

- `Input` (direct only)
- `Submit` (direct only)
- `Paste` (direct only)
- `KeyDown` / `KeyUp` (direct only; observational, no prevent-default)

Controlled input events are direct to the component instance that rendered the `KindInput` node. They do not bubble. `Click` and `Scroll` remain the only bubbling events in v3.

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
│   ├── input/                    ← pure controlled input editing engine (Slice 3A)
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

    // Slice 3A: controlled input primitive.
    EventInput
    EventSubmit
    EventPaste
    EventKeyDown
    EventKeyUp
)

// ActionID is a namespaced, parseable identifier.
// Encoding: "{ns}/{part0}/{part1}/...".
// Namespace `ns` is one of: click|scroll|change|focus|input|submit|paste|key.
// Parts are restricted to `[A-Za-z0-9._-]` (no escaping in v1/v3).
// In dev/test, construction validates; prod may skip/cheap-check.

type ActionNS string

const (
    ActionClick  ActionNS = "click"
    ActionScroll ActionNS = "scroll"
    ActionChange ActionNS = "change"
    ActionFocus  ActionNS = "focus"

    // Slice 3A: controlled input primitive.
    ActionInput  ActionNS = "input"
    ActionSubmit ActionNS = "submit"
    ActionPaste  ActionNS = "paste"
    ActionKey    ActionNS = "key"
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

    // Bubbled for Click/Scroll; direct for input/focus events.
    Target  Target
    Current InstanceKey

    // Click/Scroll.
    Button int
    DeltaX int
    DeltaY int

    // Legacy/simple text payload; input events should use Input.
    Text string

    // Slice 3A controlled input payloads.
    Input InputEvent
    Key   KeyEvent

    // FocusChange.
    Focused bool
}

type InputEvent struct {
    Name string

    PrevValue string
    Value     string

    PrevCursor int
    Cursor     int

    ViewStart int

    SelectionAnchor int
    Selecting       bool

    SelectionStart int
    SelectionEnd   int

    Dirty bool
}

type KeyEvent struct {
    KeySym uint32
    Code   uint32
    Name   string

    Text string

    Ctrl  bool
    Shift bool
    Alt   bool
    Meta  bool
}
```

Validation policy:

- dev/test: namespace mismatch (e.g. click event targeting `scroll/...`) is an **error** (test-failing)
- prod: ignore + rate-limited log

Semantics:

- Click/Scroll bubble: deepest target first; bubble up component instance parents until `stop==true`.
- Change routes only to the focused target (no bubbling).
- FocusChange is direct notification to the owning component.
- Slice 3A input events (`Input`, `Submit`, `Paste`, `KeyDown`, `KeyUp`) are direct only and never bubble.
- `KeyDown` is observational only in v3; no `PreventDefault`.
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

1. `Render()` produces `RenderTree` (pure data IR)
2. `layout.Compute(tree, measurer)` produces positioned nodes + hit index (headless)
3. `render.BuildDrawOps(layoutResult)` produces `[]DrawOp` (headless, closed set)
4. injected platform `Driver.Present(frame)` displays it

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

    // Slice 3A: controlled input primitive.
    KindInput Kind = "input"
)

type RenderNode struct {
    Kind     Kind
    Text     string
    Children []*RenderNode

    // Event/focus targets (pure data):
    OnClick   ActionID // ns=click
    OnScroll  ActionID // ns=scroll
    OnChange  ActionID // ns=change
    OnInput   ActionID // ns=input (Slice 3A)
    OnSubmit  ActionID // ns=submit (Slice 3A)
    OnPaste   ActionID // ns=paste (Slice 3A)
    OnKeyDown ActionID // ns=key (Slice 3A)
    OnKeyUp   ActionID // ns=key (Slice 3A)
    FocusID   ActionID // ns=focus

    // Meaningful only when Kind == KindInput.
    Input InputMeta

    Style Style
}

type InputType string

const (
    InputText   InputType = "text"
    InputNumber InputType = "number"
)

type InputMeta struct {
    Name string
    Type InputType

    Value       string
    Placeholder string

    Cursor          int // rune index
    ViewStart       int // rune index
    SelectionAnchor int // rune index
    Selecting       bool
    Dirty           bool

    Disabled bool
    ReadOnly bool
    Required bool
    Invalid  bool
    Loading  bool
}

type Style struct {
    Flex FlexStyle

    // Slice 3A: minimal leaf/input styling. WidthPx is intrinsic width;
    // final layout rect still determines input viewport columns.
    WidthPx  int
    HeightPx int

    PaddingLeftPx   int
    PaddingRightPx  int
    PaddingTopPx    int
    PaddingBottomPx int

    BorderPx int

    Bg               Color
    Fg               Color
    BorderColor      Color
    PlaceholderColor Color
    SelectionBg      Color
    SelectionFg      Color
    CaretColor       Color
}

type Color struct {
    R, G, B, A uint8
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

Slice 3A adds a typed controlled input builder. It uses no maps and no callbacks:

```go
type InputProps struct {
    Name string
    Type component.InputType

    Value       string
    Placeholder string

    Cursor          int
    ViewStart       int
    SelectionAnchor int
    Selecting       bool
    Dirty           bool

    Disabled bool
    ReadOnly bool
    Required bool
    Invalid  bool
    Loading  bool

    FocusID   component.ActionID
    OnInput   component.ActionID
    OnChange  component.ActionID
    OnSubmit  component.ActionID
    OnPaste   component.ActionID
    OnKeyDown component.ActionID
    OnKeyUp   component.ActionID
}

func Input(p InputProps, opts ...Opt) *component.RenderNode
```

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

    OnClick   component.ActionID
    OnScroll  component.ActionID
    OnChange  component.ActionID
    OnInput   component.ActionID
    OnSubmit  component.ActionID
    OnPaste   component.ActionID
    OnKeyDown component.ActionID
    OnKeyUp   component.ActionID
    FocusID   component.ActionID

    Input component.InputMeta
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
- ActionID namespace must match trigger field (`OnClick` => `click/...`, `OnChange` => `change/...`, `OnInput` => `input/...`, `OnSubmit` => `submit/...`, `OnPaste` => `paste/...`, `OnKeyDown`/`OnKeyUp` => `key/...`, etc.)

### Headless render (DrawOps)

Renderer (`toolkit/render`) turns `LayoutResult` into a closed set of backend-agnostic draw primitives.

```go
type DrawOpKind int

const (
    OpDrawText DrawOpKind = iota
    OpDrawRect
    OpClipRect
    OpDrawCaret // Slice 3A: renderer-owned input caret
    // OpDrawImage (v2)
)

type DrawOp struct {
    Kind  DrawOpKind
    Rect  flex.Rect
    Text  string // for text
    Color component.Color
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

#### Platform input event shape (Slice 3A)

Drivers provide key identity and composed text. Printable insertion prefers `Text`; navigation uses `Key`.

```go
type InputEventKind int

const (
    InputMouseDown InputEventKind = iota
    InputMouseUp
    InputMouseMove
    InputScroll
    InputKeyDown
    InputKeyUp
    InputPaste
    InputClose
)

type InputEvent struct {
    Kind InputEventKind

    X int
    Y int

    Button int
    DeltaX int
    DeltaY int

    Key Key
    Text string

    Modifiers Modifiers
}

type Key struct {
    Sym  uint32
    Code uint32
    Name string
}

type Modifiers struct {
    Ctrl  bool
    Shift bool
    Alt   bool
    Meta  bool
}
```

#### Clipboard service (Slice 3A)

Clipboard is injected into framework. Pure input logic receives strings, not providers.

```go
type Clipboard interface {
    Set(ctx context.Context, text string) error
    Get(ctx context.Context) (string, error)
}

type Config struct {
    Driver    platform.Driver
    Clipboard input.Clipboard
}
```

Default policy:

- X11 uses system clipboard if available.
- Fallback is in-memory clipboard.
- Tests use memory clipboard.

---

## Controlled input primitive (Slice 3A)

Input is a controlled render primitive, not a `toolkit/ui/components/InputComponent` port.

Rules:

- app/component owns input state
- `Render(ctx,state)` stays pure
- no `props map[string]any`
- no callback props
- no Flux state patches
- no renderer reads of component state
- no mutable component props

Canonical app state:

```go
type State struct {
    Count int
    Input input.State
}
```

### `toolkit/input`

Pure editing engine:

```go
package input

type State struct {
    Value           string
    Cursor          int // rune index
    ViewStart       int // rune index
    SelectionAnchor int // rune index
    Selecting       bool
    Dirty           bool
}

func StateFromValue(v string) State
func ApplyEvent(prev State, ev component.InputEvent) State
func SelectionRange(cursor, anchor int, selecting bool) (start, end int, ok bool)
```

Input props used by the edit engine:

```go
type Type string

const (
    TypeText   Type = "text"
    TypeNumber Type = "number"
)

type Props struct {
    Name string
    Type Type

    Disabled bool
    ReadOnly bool
    Required bool
    Invalid  bool
    Loading  bool
}
```

Editing helpers:

```go
func ApplyKey(s State, p Props, key component.KeyEvent, columns int) (State, Command)
func ApplyText(s State, p Props, text string, columns int) (State, Command)
func ApplyPaste(s State, p Props, text string, columns int) (State, Command)
func MoveCursorFromClick(s State, xColumn int, columns int) State
func SelectedText(s State) string
```

`Command` represents edit result intent: no-op, input changed, submit, change/blur, copy requested, paste applied. Exact Go shape may be implementation-driven, but tests must lock behavior.

Viewport helpers are pure and never mutate render state:

```go
type Window struct {
    Text string

    Start int
    Caret int

    SelStart int
    SelEnd   int
    HasSelection bool
}

func EnsureCursorVisible(s State, columns int) State
func VisibleWindow(s State, columns int) Window
```

Rules:

- all cursor/selection/view indices are rune indices
- fixed-width rune columns for v3
- keyboard/paste/click emits normalized `ViewStart`
- resize-only viewport clamp does not emit `EventInput`
- if `VisibleWindow` clamps for drawing, framework caches that effective state for next key/click

### Editing semantics

- `Disabled`: cannot focus and cannot mutate
- `ReadOnly`: can focus and move caret; cannot mutate value
- value mutation sets `Dirty=true`
- caret-only movement preserves dirty
- `EventChange` on blur should make app set `Dirty=false`
- submit does not clear dirty unless app chooses
- input type `number` is permissive filtering only: inserted/pasted runes are limited to `0-9`, `-`, `.`; no numeric grammar validation
- dead-key/IME composition is deferred; platform-composed `Text` is accepted

Keyboard order for focused `KindInput`:

```text
KeyDown event
builtin edit/command
Input/Submit/Paste/Change event(s)
KeyUp event on release
```

Built-ins:

- `Enter`: emit `EventSubmit`; single-line only
- `Escape`: emit `EventChange` if dirty, then blur
- `Backspace`: delete previous rune or selection
- `Delete`: delete next rune or selection
- `Left` / `Right`: move by one rune; clears selection unless Shift
- `Home` / `End`: move start/end
- `Shift+Left` / `Shift+Right`: extend selection
- `Ctrl+A`: select all
- `Ctrl+C`: copy selection; no `EventInput`
- `Ctrl+V`: paste/filter/replace selection; emit `EventPaste`, then `EventInput`
- printable text: insert/filter; emit `EventInput`

### Focus, blur, and commit

Focus remains framework-owned. `InputMeta` has no `Focused` field.

Click inside input:

1. focus input if needed
2. emit `EventFocusChange(true)` if focus changed
3. set caret from x column, clear selection
4. emit `EventInput` if caret/selection changed

Click outside focused dirty input:

1. emit `EventChange`
2. emit `EventFocusChange(false)`
3. clear focus

Focused input disappears after a frame:

- after `build -> layout -> render -> present`, dispatch post-frame focus-loss events
- if owner still exists and input was dirty, emit `EventChange`
- emit `EventFocusChange(false)`
- clear focus
- no re-entrant render; state changes affect the next frame

Framework keeps a transient commit guard so the same focused target does not emit duplicate `EventChange` until a new render supplies `Dirty=true` after mutation.

### Input rendering

`KindInput` is renderer-native:

- background rect
- border rect
- placeholder/value text
- selection highlight rect
- selected text
- caret via `OpDrawCaret`

Selection is not encoded as child text nodes.

Placeholder behavior:

- if value is empty and unfocused: draw placeholder
- if value is empty and focused: draw placeholder faintly and draw caret at `0`
- placeholder is never copied, selected, submitted, or emitted as value

Width/viewport:

- `Style.WidthPx` is intrinsic/default width
- `Flex.BasisPx` can override intrinsic width
- final laid-out rect determines viewport columns

```go
contentWidth := rect.W - style.BorderPx*2 - style.PaddingLeftPx - style.PaddingRightPx
columns := max(1, contentWidth / charWidth)
```

Framework caches effective input frame state:

```go
type InputFrameSnapshot struct {
    Target component.Target

    State input.State
    Props input.Props

    Rect flex.Rect

    Columns int

    EffectiveViewStart int
    Window input.Window
}
```

On key/click, framework uses the cached focused input snapshot. If absent, fallback to default columns (for example `12`).

### Caret blink

Caret blink is framework-owned visual state, not component state and not time read in `Render()`.

```go
type CaretBlinkConfig struct {
    Enabled       bool
    Interval      time.Duration
    ForcedVisible *bool
}
```

Rules:

- focused input + visible phase => draw caret
- focused input + hidden phase => no caret
- unfocused input => no caret
- tests freeze blink with `ForcedVisible`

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

### Slice 3A: controlled input primitive

Implement infrastructure before the demo app:

- add `KindInput`
- add `InputMeta`
- add input action namespaces (`input`, `submit`, `paste`, `key`)
- add input event kinds and payloads
- add `toolkit/input` pure edit engine
- add injected clipboard service + memory fallback
- add platform key event shape with key identity + composed text
- add framework input frame snapshot cache
- add click-to-caret logic
- add blur/change commit guard
- add renderer-native input selection/caret
- add framework-owned caret blink with deterministic test override

3A minimum tests:

`toolkit/input`:

- insert ASCII at caret
- insert Unicode rune at caret
- backspace deletes previous rune, not byte
- delete deletes next rune
- selected range replacement
- left/right movement by rune
- shift-left/shift-right selection
- home/end
- ctrl+a select all
- ctrl+c selected text
- ctrl+v paste replacement
- number filtering typed
- number filtering pasted
- readOnly blocks value mutation
- disabled blocks focus/mutation
- viewport keeps cursor visible
- dirty set only on value mutation
- escape/change command behavior

layout/render:

- focused input produces caret op when blink visible
- focused input omits caret when blink hidden
- unfocused input omits caret
- selection emits highlight rect
- placeholder renders when value empty
- viewport text clips by columns

framework:

- click input focuses before dispatch
- click input sets caret by x column
- click outside blurs and emits change if dirty
- key routes only to focused input
- paste uses injected clipboard
- wrong action namespace is rejected
- removed focused dirty input emits change/focus loss post-frame when owner still exists

### Slice 3B: X11 counter demo app

Port/add `apps/counter` as the first app-level validation of the architecture.

Behavior:

- X11 app
- counter state starts at `0`
- `+1` button triggers `SetState`; count shows incremented value
- `-1` button triggers `SetState`; count shows decremented value
- input is controlled by root component state (`input.State`)
- label mirrors input value
- layout has two rows:
  - count row: `+1`, count label, `-1`
  - input row: input, label

Demo component state:

```go
type State struct {
    Count int
    Input input.State
}
```

Demo event handling:

- click `inc`: `Count++`
- click `dec`: `Count--`
- `EventInput`: `Input = input.ApplyEvent(prev.Input, ev.Input)`
- `EventChange`: clear `Input.Dirty=false`
- optional `EventSubmit`: log or no-op

3B integration tests:

- click `+1`: count text becomes `1`
- click `-1`: count text becomes `0`
- focus input, type `abc`: label becomes `abc`
- move caret left, type `X`: label becomes `abXc`
- select all, paste `hi`: label becomes `hi`

### Slice 4: migrate search_tower

### Slice 5+: migrate bar incrementally (one component group at a time)

#### Slice 5A: bar app skeleton + service-injected leaf components

Add a new bar implementation that demonstrates the architecture with two leaf components:

- `Volume`: interactive leaf component
- `DateTime`: display-only leaf component
- root `bar.BuildRoot`: stateless element-tree builder that composes both components

Architecture rules:

- Root bar composition uses the element tree (`dsl.Row`, `dsl.Component`, spacer/flex), not render-tree children.
- `Volume` and `DateTime` are leaf lifecycle components.
- Props are immutable config only:
  - `volume.Props{Device string, Step float64}`
  - `datetime.Props{Format string, TickInterval time.Duration}`
- App/domain services live under `apps/bar/services`, not `toolkit/component`.
- Components access services with typed host assertion:
  - `services.Host` extends `component.Host`
  - `services.Host.Volume() services.Volume`
  - `services.Host.Clock() services.Clock`
- Missing `services.Host`, missing `Volume`, or missing `Clock` is a mount failure.
- Runtime adapter errors from `Volume` render `VOL ERR`.
- `DateTime.Render` must not call `time.Now()`; time comes from injected `Clock` and state.
- `Volume.Render` must not read OS state; volume state comes from injected `Volume` service and state.
- `Volume` interaction uses pure `ActionID`s:
  - click whole segment => toggle mute
  - scroll whole segment => normalized percent delta
- `Volume` write path runs through a component-owned worker (`c.Go`), not directly in `OnEvent`.
- Volume updates are confirmed-only: UI changes after service snapshot/event confirms state.
- Adapter clamps volume to backend limits; component does not clamp stale state.

Bar service contracts:

- `services.Volume`:
  - `Snapshot(ctx, device) (VolumeSnapshot, error)`
  - `Events(ctx, device) <-chan VolumeEvent`
  - `ToggleMute(ctx, device) error`
  - `Change(ctx, device, deltaPercent float64) error`
- `services.VolumeSnapshot{Percent int, Muted bool}`
- `services.VolumeEvent{Snapshot VolumeSnapshot, Err error}`
- `services.Clock`:
  - `Now() time.Time`
  - `Every(ctx, d) <-chan time.Time`

Slice 5A implementation tasks:

- Add `apps/bar/services` interfaces for host, volume, and clock.
- Add root `apps/bar.BuildRoot(props)` with fixed keys:
  - `bar/volume`
  - `bar/datetime`
- Add `apps/bar/components/volume`:
  - state: `Percent`, `Muted`, `Ready`, `Err`
  - initial snapshot load in `DidMount`
  - event subscription worker in `DidMount`
  - command worker for toggle/scroll writes
  - scroll deltas accumulated/coalesced before service write
  - render states: `VOL --`, `VOL ERR`, `VOL N%`, `MUTE N%`
- Add `apps/bar/components/datetime`:
  - state: formatted `Text`
  - initial update from injected clock in `DidMount`
  - `1s` default update interval when prop interval is zero
  - display-only render with no action IDs
- Add app wiring that injects real platform services through a concrete `services.Host` implementation.

Slice 5A tests:

- mount fails when host does not implement `services.Host`
- mount fails when `services.Host.Volume()` is nil
- mount fails when `services.Host.Clock()` is nil
- root builder creates independent keyed instances for `bar/volume` and `bar/datetime`
- initial volume snapshot renders `VOL 50%`
- initial muted volume snapshot renders `MUTE 50%`
- pending volume before snapshot renders `VOL --`
- volume event updates rendered percent
- volume event error renders `VOL ERR`
- click on the volume segment enqueues one toggle command
- scroll on the volume segment sends normalized delta: `-DeltaY * Step`
- multiple scroll events are accumulated before one `Change` call
- volume write errors render `VOL ERR`
- adapter, not component, clamps volume values
- datetime initial render uses fake clock `Now()`
- datetime fake tick updates text after `Every` emits
- datetime defaults to `1s` interval when `TickInterval <= 0`
- datetime render emits no click/scroll/action targets
- unmount cancels volume event worker, command worker, and datetime clock worker
- no OS volume backend or real time is required in tests

Slice 5A integration tests:

- start headless bar with fake `Volume` and fake `Clock`
- assert first frame contains volume and datetime text
- click volume segment and confirm fake service received `ToggleMute`
- scroll volume segment and confirm fake service received expected `Change` delta
- emit fake volume event and assert next frame updates label
- emit fake clock tick and assert next frame updates datetime label
- force fake volume error and assert `VOL ERR`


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
