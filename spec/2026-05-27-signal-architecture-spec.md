# Specification: Signal-Driven Component Runtime

## Purpose

This specification defines the observable behavior of a signal-driven component runtime for a UI toolkit in Go. The system manages component lifecycle, reactive signal state, renders pure-data render trees, performs headless layout and draw-op generation, dispatches events, and presents frames through injected platform drivers. All behavior is testable through fake adapters without OS dependencies.

The state model uses fine-grained reactive signals (SolidJS-style). Components own `Signal[T]` fields created during initialization. Workers and event handlers write to signals. The framework tracks which signals each component reads during `Render()` and re-renders only dirty components. All rendering is deterministic: same signal state, props, and input always produce identical frames.

---

## Architecture Summary

- **Signals**: Component-owned reactive values. `Get()` tracks reads. `Set()` marks dirty + schedules render.
- **Components**: Single type parameter `[P Props]`. `Render(ctx, Children)` returns `*RenderNode` via DSL. `ComponentBase.InternalRender()` wraps into `*RenderTree`. Optional hooks: `Init`, `DidMount`, `WillUnmount`, `OnEvent`, `RenderError`.
- **Element Tree**: Built by DSL each frame. Builder reads signals for conditional mounting. Instance identity by `InstanceKey`. Children are independent component instances resolved by framework before parent renders.
- **Render Tree**: Pure-data intermediate representation with `ActionID` string event targets. No closures, no component references.
- **Layout & Draw**: Headless layout consuming `RenderTree` + `Measurer`. Closed-set `DrawOp` output.
- **Events**: `PreventDefault()` flag on `Event`. Click/scroll bubble. Input/submit/paste/key are direct. Framework-owned focus, caret blink, event loop.
- **Platform**: Injected `Driver` per window. Single goroutine per window. Fake driver for testing.
- **Automation**: framework-owned snapshots per component: focused target, named signal values, rendered input props, visible text nodes, and DrawOp assertions. Components do not implement `Snapshot()` for routine state exposure.

---

## Locked Architecture Decisions

This section records the selected option-1 decisions and supersedes conflicting older text in this document.

### Boundary Rules

- Core MUST define contracts only: component/model interfaces, event types, layout constraints, render command abstractions, scheduler interfaces, adapter interfaces, plugin APIs, diagnostics, and test hooks.
- Platform implementations MUST be injected. Core packages MUST NOT import platform, OS-window, GPU, terminal, browser, or mobile implementation packages.
- Rendering MUST stay separate. Core emits immutable render command/draw-op data; renderers consume it. Core MUST NOT call renderer backends directly.
- Platform behavior MUST be expressed through adapters: window/input events, timers, clipboard, accessibility bridge, font/image loading, renderer binding, DPI, cursor, IME, dialogs, lifecycle, permissions, and viewport metrics.
- Reusable app/domain logic MUST live in headless packages. Widgets bind to headless models through typed messages/adapters.
- Extensions MUST use typed plugins. Plugins declare capabilities, dependencies, priority/order constraints, lifecycle hooks, supported contract versions, and optional platform feature requirements.

### Package Map

- `toolkit/core`: contracts, lifecycle state, event routing, focus/capture, scheduler interfaces, layout contracts, render command contracts, semantic tree contracts, diagnostics, and capability types.
- `toolkit/component`: component base, lifecycle hooks, props boxing, instance identity, signal ownership, children resolution.
- `toolkit/signal`: reactive signals, dependency tracking, dirty marking, batching.
- `toolkit/layout`: headless measurement/layout implementation over core contracts.
- `toolkit/render`: pure render command/draw-op types and resource handles only.
- `toolkit/renderer/*`: backend command consumers. Examples: `terminal`, `canvas`, `opengl`, `webgl`, `fake`.
- `toolkit/adapter/*`: platform service providers. Examples: `terminal`, `x11`, `wayland`, `web`, `mobile`, `fake`.
- `toolkit/plugin`: typed plugin registry and deterministic plugin graph resolver.
- `toolkit/headless/*`: reusable domain/model/reducer/service packages with no UI or platform imports.
- `toolkit/testkit`: fake clock, scheduler, text metrics, resource loader, clipboard, input source, renderer recorder, accessibility sink, diagnostics sink, and capability profiles.

### Frame Pipeline and Performance

- The UI core MUST target 60 FPS minimum and a 16.67 ms total frame budget.
- Core UI work SHOULD stay under 1-2 ms per frame.
- Per-stage budgets SHOULD be tracked: input/event dispatch <=0.25 ms, state/update <=0.5 ms, dirty-subtree layout <=0.5 ms average, render command generation <=0.75 ms.
- If there is no input, scheduled task, animation tick, resource completion, or external invalidation, the core frame step MUST do zero layout, zero render command regeneration, zero hit-test rebuild, and zero accessibility rebuild.
- Dirty state MUST be tracked separately for state, layout, paint, accessibility, and hit-test data. Paint-only changes MUST NOT force layout.
- Hot frame paths SHOULD avoid per-frame allocations. Benchmarks MUST report allocations with `go test -bench -benchmem`.

### Determinism, Scheduling, and Concurrency

- Core UI state MUST run on a single-threaded event loop per window.
- Background goroutines MAY run in adapters or headless services but MUST communicate with core through typed scheduled messages.
- Core time MUST come from an injected clock/scheduler. Tests MUST use fake clocks and manual ticks, never sleeps.
- Events MUST have deterministic ordering: adapter sequence number, monotonic timestamp, priority class, insertion order.
- Event coalescing MUST preserve semantic events. Only explicitly safe classes may coalesce: pointer move, resize, scroll deltas, and animation ticks.
- Shutdown MUST be explicit: lifecycle cancellation, adapter/plugin stop hooks, deterministic message drain, resource release, and goroutine leak checks.

### Rendering, Layout, Input, and Semantics

- Layout MUST use logical units, constraints, min/preferred/max sizes, measured size, final rect, baseline, and dirty propagation.
- Render output MUST be immutable command lists for dirty layers/subtrees with stable ordering, clipping, z/layer metadata, transforms, opacity/group metadata, resource handles, and deterministic fallback rules.
- Render commands MUST support common primitives: rectangles, rounded rectangles, borders, simple paths/shapes, text, images, clipping, translation, grouped opacity/compositing, semantic elevation/shadow intent, and icons/images by typed resource handle.
- Hit testing MUST be core-owned and derived from layout bounds, transforms, clip stacks, z/layer order, visibility, pointer-events flags, and inverse coordinate mapping.
- Core MUST own focus graph, tab order, pointer capture, keyboard focus, modal scopes, overlays, command routing, keybinding scopes, scroll state, virtualization contracts, and gesture recognizers.
- Input events MUST be normalized by adapters into portable pointer, keyboard, text/IME, wheel, focus, window, drag/drop, lifecycle, and accessibility action events.
- IME/text input MUST be separate from physical key events and include composition start/update/commit/cancel, selection ranges, and candidate-window positioning.
- Text editing contracts MUST be Unicode/grapheme-aware and bidi/RTL-aware. Implementation MAY be delegated to injected text services.
- Core MUST produce a semantic accessibility tree with roles, names, states, bounds, actions, relationships, value metadata, and normalized action dispatch through the command system.

### Theme and Style

- Styling MUST use typed semantic tokens and resolved style values. Stringly CSS-like maps MUST NOT be the primary API.
- Theme plugins provide token sets. Widgets consume resolved styles without knowing theme source.
- Theme resolution MUST be deterministic, cached, and invalidated only when theme inputs change.
- Platform appearance changes such as dark mode, high contrast, reduced motion, and capability limits MUST enter through adapter events/capabilities and trigger bounded style invalidation.

### Resource, Renderer, and Platform Capabilities

- Resources MUST use typed handles. Adapters/plugins provide loaders for fonts, images, icons, and external assets. Results return through scheduled UI messages.
- Renderer/resource failures MUST surface as typed diagnostics plus resource state changes. Widgets render deterministic fallbacks.
- Renderers MUST report typed limits/capabilities. Core/components choose fallbacks or diagnostics without silent backend-specific behavior changes.
- Adapters MUST expose typed capability structs and feature flags at startup and on change.
- Native controls MAY exist only as adapter/plugin-provided components implementing the same core contracts and declaring platform constraints.

### Required Platform Families

- Terminal/TUI support is mandatory. It MUST be implemented as `adapter/terminal` plus `renderer/terminal`, with declared limits: cell grid, limited color, no subpixel layout, text-first rendering, keyboard-focused input, degraded pointer support, escape-sequence input, bracketed paste, resize/focus reports, and cell-buffer diff rendering.
- Web/browser support MUST be modeled as adapter + renderer with async clipboard/resources, browser event loop constraints, canvas/DOM/WebGL options, focus quirks, DPI, and accessibility bridge.
- Mobile support MUST be modeled as adapter + renderer with touch, virtual keyboard/IME, safe areas, gestures, lifecycle pause/resume, DPI, accessibility, async permissions, and viewport insets.
- Platform-specific differences MUST be explicit capabilities, not branches in core.

### Tests, Benchmarks, and Enforcement

- Tests MUST use fake adapters first. Real platform E2E tests are secondary.
- Coverage MUST include unit tests for core contracts/state/layout/render commands, fake-adapter integration tests for event-to-frame behavior, golden command-list tests, semantic tree goldens, benchmarks for hot paths, race tests for adapter/message boundaries, and import-boundary checks.
- Golden tests MUST assert normalized render command lists and semantic trees, not pixels, as the primary strategy.
- Core MUST expose diagnostics/test counters for events processed, dirty nodes, layout passes, render command rebuilds, hit-test rebuilds, accessibility updates, allocations, and per-stage timings.
- Import boundaries MUST be enforced in CI: core may import only standard library plus approved internal/headless packages; adapters/renderers implement core interfaces, never the reverse.
- Every public contract MUST have doc comments and at least one fake-adapter example test.

### v0 Acceptance Gate

Implementation MUST NOT start until there is a traceability table mapping each locked requirement to a package, test type, and acceptance check. v0 MUST prove: core has no platform imports, all platform services are injected, rendering is command-list based, tests use fake adapters, dirty tracking avoids no-op frame work, terminal support is represented through adapter/renderer capability limits, and benchmarks expose core UI cost.

### v0 Traceability Table

| Requirement area | Owning package(s) | Verification |
| --- | --- | --- |
| Core has contracts only | `core`, `component`, `render` | depguard/import-boundary CI: no adapter/renderer/platform imports |
| Injected platform services | `adapter/*`, `core`, `testkit` | fake-adapter integration tests for input, clock, clipboard, resources, DPI, IME |
| Rendering separation | `render`, `renderer/*`, `testkit` | golden command-list tests; fake renderer recorder tests |
| Dirty/no-op frame behavior | `signal`, `component`, `core` | counters assert zero layout/render/hit/accessibility rebuild on idle frames |
| Deterministic scheduling | `core`, `signal`, `testkit` | fake clock/manual tick tests; event ordering tests; no sleep-based tests |
| Layout/hit/focus ownership | `layout`, `core` | unit tests for constraints, hit-test z/clip/transform order, focus/capture/modal routing |
| Accessibility semantics | `core`, `adapter/*`, `testkit` | semantic tree goldens; accessibility action dispatch through command system |
| Theme/style resolution | `theme`, `styles`, `plugin`, `core` | deterministic resolver tests; dark/high-contrast/reduced-motion invalidation tests |
| Plugins | `plugin`, `core` | deterministic plugin graph tests with dependency/order conflicts |
| Resources/capabilities | `core`, `adapter/*`, `renderer/*` | fake capability profiles; fallback/diagnostic tests for unsupported features |
| Terminal support | `adapter/terminal`, `renderer/terminal` | fake terminal input tests; cell-buffer diff tests; 16/256/truecolor fallback goldens |
| Web/mobile readiness | `adapter/web`, `adapter/mobile`, `core` | capability/lifecycle/async clipboard/resource fake tests even before real adapters |
| Performance budgets | `core`, `layout`, `render`, `signal` | `go test -bench -benchmem`; per-stage timing/counter regression checks |
| Public API docs | all public packages | `go vet`/doc checks plus fake-adapter example tests |

---

## Data Contracts

### Data Contract: Signal[T]

**Purpose:** Reactive value container. Component-owned. Read during `Render()` creates a dependency. Write schedules re-render for all dependent components.

| Method     | Description                                                                                                                                                          |
| ---------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Get() T`  | Returns current value. In tracking context, registers component as dependent.                                                                                        |
| `Set(v T)` | Writes new value. Auto-batches within same synchronous context. If value identical (==), skips invalidation. Marks dependent components dirty, schedules one render. |

**Creation:**

- `component.NewSignal[T](initial T) *Signal[T]` — called during `Init`. Type `T` is inferred from the argument. The owning component is read from context (set by framework before `Init`). Returns initialized signal.
- `.Named(name string) *Signal[T]` — chainable opt-in for automation snapshots. Without it, signal gets an auto-generated name (`"sig0"`, `"sig1"`, ...).
- Calls outside `Init` panic in dev mode (no owning component in context).

**Lifecycle:**

- Created: during `Init` (before `DidMount`, before first `Render`).
- Active: while component is `Mounted`.
- Closed: automatically when component enters `Unmounting` state. `Set` after close is a no-op. `Get` after close returns last known value.

**Invariants:**

- Signal identity is stable after creation. The `*Signal[T]` pointer never changes.
- Signal names are stable, unique within the owning component. Named signals (via `.Named()`) are used by framework automation snapshots. Auto-named signals are accessible by index or auto-name. Duplicate explicit names are dev/test errors.
- `Get()` in a tracking context establishes a dependency for the current component. Outside tracking context (workers, service goroutines), `Get()` is a plain read.
- `Set()` from any goroutine is safe. Writes are serialized by the event loop's apply phase.
- Identical value writes (by `==`) are no-ops: no invalidation, no render. For struct types (e.g., `input.State`), `==` is field-by-field — any field change triggers invalidation. All fields identical → no-op.

### Data Contract: InstanceKey

**Purpose:** Stable identity for a component instance across frame rebuilds.

| Field   | Type   | Required | Constraints             | Description                   |
| ------- | ------ | -------- | ----------------------- | ----------------------------- |
| (value) | string | yes      | Unique within its scope | Component instance identifier |

**Resolution:**

- Explicit key: `Component[P]("my-key", token, props)` — always takes precedence.
- Auto-generated path key: when key is empty, framework derives from static position (`parent-key:type-name:N`).
- Dynamic lists (builder loops) MUST use explicit keys. Dev/test: missing explicit key on a loop emits error.

**Invariants:**

- Each `InstanceKey` identifies at most one runtime component instance per scope.
- Same `InstanceKey` with different `TypeToken` → error.
- Same `(InstanceKey, TypeToken)` with different `PropsBox.Fingerprint()` → error.

### Data Contract: PropsBox

**Purpose:** Frozen, fingerprinted container for component props.

| Field       | Type         | Description                                  |
| ----------- | ------------ | -------------------------------------------- |
| PropsType   | reflect.Type | Props concrete type (derived from P generic) |
| Fingerprint | uint64       | FNV-1a hash of gob-encoded props content     |
| Data        | P            | Deep-frozen copy of original                 |

**Invariants:**

- Props are immutable per `InstanceKey`. Same key with different fingerprint → error.
- Fingerprint computed once at boxing via `gob.Encode` + `hash/fnv` 64-bit.
- Size budget: 1024 bytes (via `gob.Encode` length). Dev/test: error on exceed. Prod: warn + freeze.
- Deep-frozen: slices and maps are copied during `BoxProps[P]()`.

### Data Contract: RenderTree / RenderNode

**Purpose:** Pure-data intermediate representation produced by `Render()`, consumed by layout engine.

| Field     | Type           | Required | Constraints                             | Description                 |
| --------- | -------------- | -------- | --------------------------------------- | --------------------------- |
| Kind      | Kind           | yes      | text, row, column, button, image, input | Node semantic kind          |
| Text      | string         | no       | Meaningful for text, button, input      | Text content                |
| Children  | []\*RenderNode | no       | Container children                      | Child render nodes          |
| OnClick   | ActionID       | no       | Namespace "click"                       | Click action target         |
| OnScroll  | ActionID       | no       | Namespace "scroll"                      | Scroll action target        |
| OnChange  | ActionID       | no       | Namespace "change"                      | Change action target        |
| OnInput   | ActionID       | no       | Namespace "input"                       | Input action target         |
| OnSubmit  | ActionID       | no       | Namespace "submit"                      | Submit action target        |
| OnPaste   | ActionID       | no       | Namespace "paste"                       | Paste action target         |
| OnKeyDown | ActionID       | no       | Namespace "key"                         | Key down target             |
| OnKeyUp   | ActionID       | no       | Namespace "key"                         | Key up target               |
| FocusID   | ActionID       | no       | Namespace "focus"                       | Focusable node identity     |
| Props     | any            | no       | Kind-specific: input.Props / image.Props | Kind-discriminated payload  |
| Style     | Style          | yes      | Always present                          | Layout and visual style     |

**Invariants:**

- No identity across frames. Only `InstanceKey` (on the component) persists.
- Pure data: no closures, no component references, no host references.
- `ActionID` namespace MUST match trigger field.
- Same signal state, props, input → identical `RenderTree` (determinism).
- `nil` return means "no visible output." Component stays mounted. `Render()` is called only on first render, when the component is dirty, or when an explicitly tracked dependency changes.

### Data Contract: Children

**Purpose:** Pre-resolved child component RenderTrees, passed to parent `Render()`.

| Method                            | Description                                                                             |
| --------------------------------- | --------------------------------------------------------------------------------------- |
| `ByName(name string) *RenderTree` | Returns child output by its InstanceKey or Slot name. nil if not found.                 |
| `All() []ChildRender`             | Returns all children in element tree order. Each has `Key` string + `Tree *RenderTree`. |

**Invariants:**

- Children are resolved before parent `Render()` runs (depth-first post-order).
- Framework stitches child output into a `Children` value. Parent may ignore it.
- If a child component returns nil `RenderTree`, its entry in `Children` has nil `Tree`.

### Data Contract: LayoutResult

**Purpose:** Output of headless layout engine per frame.

| Field | Type             | Description                                      |
| ----- | ---------------- | ------------------------------------------------ |
| Tree  | \*RenderTree     | Original render tree                             |
| Nodes | []PositionedNode | Depth-first positioned nodes                     |
| Hits  | []HitRegion      | Z-order sorted (last = topmost) hit-test regions |

**PositionedNode:** (Index, Instance, Rect, Kind, Text, action IDs, FocusID, Props)

**HitRegion:** (Index, Instance, Action, Rect)

**Invariants:**

- Hit regions only for nodes with non-empty action targets or `FocusID`.
- `ActionID` uniqueness per (InstanceKey, frame, trigger field) enforced in dev/test (return error from validation, all collisions reported, frame continues with first-wins).

### Data Contract: Frame

**Purpose:** Headless draw operations and hit regions for one frame.

| Field   | Type        | Description                       |
| ------- | ----------- | --------------------------------- |
| DrawOps | []DrawOp    | Ordered primitive draw operations |
| Hits    | []HitRegion | Hit-test index                    |

**DrawOp:** (Kind: OpDrawText / OpDrawRect / OpClipRect / OpDrawCaret / OpDrawImage, Rect, Text, Color)

**Invariants:** Same input → identical Frame (deterministic).

### Data Contract: AutomationSnapshot

**Purpose:** Framework-generated test/automation view of a frame. It is built after render/layout from runtime-owned metadata, not from component-authored `Snapshot()` methods.

```go
type RuntimeSnapshot struct { /* unexported */ }
func (s RuntimeSnapshot) GetFocused() Target
func (s RuntimeSnapshot) Component(key InstanceKey) ComponentSnapshot

type ComponentSnapshot struct { /* unexported */ }
func (s ComponentSnapshot) Signal(name string) any
func (s ComponentSnapshot) Input(name string) input.Props
func (s ComponentSnapshot) Texts() []string
func (s ComponentSnapshot) VisibleText(text string) bool
func (s ComponentSnapshot) DrawOps() []DrawOp
```

**Collection rules:**

- `Signal(name)` reads from the component's named signal registry populated by `component.NewSignal(base, name, initial)`.
- `Input(name)` reads rendered `input.Props` from `KindInput` nodes by `input.Props.Name`.
- `Texts()` reads visible `KindText` and button text from the resolved `RenderTree` for that component.
- DrawOps are captured from the frame after layout/draw-op generation.
- Missing keys return zero values and record diagnostics in dev/test.

### Data Contract: Event

**Purpose:** Framework-dispatched event with `PreventDefault()` support.

| Field            | Type        | Description                                                              |
| ---------------- | ----------- | ------------------------------------------------------------------------ |
| Kind             | EventKind   | Click, Scroll, Change, FocusChange, Input, Submit, Paste, KeyDown, KeyUp |
| Target           | Target      | Resolved {InstanceKey, ActionID}                                         |
| Current          | InstanceKey | Current component in bubble path                                         |
| Button           | int         | Mouse button (Click, Scroll)                                             |
| DeltaX           | int         | Scroll horizontal delta                                                  |
| DeltaY           | int         | Scroll vertical delta                                                    |
| Text             | string      | General text payload                                                     |
| Input            | InputEvent  | Controlled input payload (Input events)                                  |
| Key              | KeyEvent    | Key event payload (KeyDown, KeyUp)                                       |
| Focused          | bool        | Focus gained/lost (FocusChange)                                          |
| defaultPrevented | bool        | (unexported) flag set by PreventDefault()                                |

**Methods:**

- `PreventDefault()` — sets flag. Checked by framework before executing built-in shortcuts for KeyDown.

**Pseudo-union accessors:**

- `InputEvent()` returns `InputEvent` — logs error (with component trace) if Kind != EventInput, returns zero value.
- `KeyEvent()` — same pattern for KeyDown/KeyUp.
- Struct fields are exported; accessors are safety wrappers for dev/test.

### Data Contract: input.State

**Purpose:** Controlled input state (still needed — signals hold these values).

| Field           | Type   | Constraints                           | Description               |
| --------------- | ------ | ------------------------------------- | ------------------------- |
| Value           | string | Valid UTF-8                           | Current input text        |
| Cursor          | int    | Rune index, 0 <= cursor <= rune_count | Caret position            |
| ViewStart       | int    | Rune index                            | First visible rune column |
| SelectionAnchor | int    | Rune index                            | Selection pivot           |
| Selecting       | bool   |                                       | Selection active          |
| Dirty           | bool   |                                       | Modified since last blur  |

All indices are rune indices. Grapheme clusters count as one column.

### Data Contract: input.Props

**Purpose:** Static input configuration + dynamic state snapshot. Pure-data payload in `RenderNode.Props` after the framework snapshots the binding.

| Field           | Type   | Description               |
| --------------- | ------ | ------------------------- |
| Name            | string | Input name                |
| Type            | string | Input type (text, number) |
| Value           | string | Current text value        |
| Placeholder     | string | Placeholder text          |
| Cursor          | int    | Caret rune position       |
| ViewStart       | int    | First visible rune column |
| SelectionAnchor | int    | Selection pivot           |
| Selecting       | bool   | Selection active          |
| Dirty           | bool   | Modified since last blur  |
| Disabled        | bool   | Input disabled            |
| ReadOnly        | bool   | Read-only mode            |
| Required        | bool   | Required field            |
| Invalid         | bool   | Validation error          |
| Loading         | bool   | Loading indicator         |

### Data Contract: input.Binding

**Purpose:** Wraps a `Signal[State]` + static `Props`. Created during `Init`. Passed to `dsl.InputField`. The framework calls `Snapshot()` during render (to produce pure `Props`) and `Apply()` on key events (to write the signal). Components no longer handle input events in `OnEvent`.

```go
type Binding struct {
    sig   *Signal[State]
    Props
}

func NewBinding(sig *Signal[State], props Props) Binding
func (b Binding) Snapshot() Props           // fills dynamic fields from sig.Get()
func (b Binding) Apply(ev Event)           // calls ApplyEvent + sig.Set, then listeners
func (b *Binding) OnChange(func(State))    // registers a component-local listener for text changes
```

**Flow:**
1. `Init`: `c.input = input.NewBinding(component.NewSignal(input.State{}), input.Props{Name: "text", Type: "text"})`
2. `Render`: `dsl.InputField(c.input, focusID)` — DSL stores `Binding` in `RenderNode.Props`
3. Render pass: framework calls `binding.Snapshot()` → replaces `Props` with pure `input.Props`
4. Key event: framework calls `binding.Apply(ev)` → signal updates → framework emits `Event{Kind: EventChange, Action: Action("change", "<input-name>")}` → component handles in `OnEvent` → re-render
5. Layout: reads `input.Props` from `RenderNode.Props` (pure data)
6. Automation snapshot: framework records input values by `input.Props.Name` from the rendered tree; components do not mirror input props through custom `Snapshot()` methods.

### Data Contract: image.Props

**Purpose:** Image props stored in `RenderNode.Props` when `Kind == KindImage`. Owned by `toolkit/image` package.

| Field | Type   | Description           |
| ----- | ------ | --------------------- |
| Src   | string | Image source path/URL |
| Alt   | string | Alt text fallback     |

### Data Contract: Monitor, VolumeSnapshot, KeyEvent, InputEvent

Same as original spec. Unchanged.

### Data Contract: Theme

**Purpose:** Typed semantic style tokens and resolved style values. Theme plugins provide token sets. Widgets consume resolved styles without knowing the theme source.

| Field  | Type        | Applies To | Description                      |
| ------ | ----------- | ---------- | -------------------------------- |
| Text   | TextStyle   | KindText   | Default text styling             |
| Button | ButtonStyle | KindButton | Default button appearance        |
| Row    | RowStyle    | KindRow    | Default row layout               |
| Col    | ColStyle    | KindColumn | Default column layout            |
| Input  | InputStyle  | KindInput  | Default input field appearance   |
| Image  | ImageStyle  | KindImage  | Default image sizing             |

**Type definitions:**

```go
type Theme struct {
    Text   TextStyle
    Button ButtonStyle
    Row    RowStyle
    Col    ColStyle
    Input  InputStyle
    Image  ImageStyle
}

type TextStyle struct {
    FontSize   int
    FontFamily string
    Color      Color
    Align      Align
}

type ButtonStyle struct {
    TextStyle
    PaddingX, PaddingY int
    MinWidth           int
    Cursor             Cursor
    Background         Color
    HoverBackground    Color
}

type RowStyle struct {
    Direction Direction
    Align     Align
    Gap       int
    Fill      bool
}

type ColStyle struct {
    Direction Direction
    Align     Align
    Gap       int
    Fill      bool
}

type InputStyle struct {
    TextStyle
    PaddingX, PaddingY int
    Border             int
    Background         Color
    FocusBorderColor   Color
}

type ImageStyle struct {
    Fit ImageFit
}
```

**Resolution:**

- `ThemeResolver` is injected through the runtime/render context; no mutable package-global active theme is allowed.
- DSL constructors attach semantic kind plus explicit `styles.Style` overrides. They MUST NOT read global theme state.
- After `Render()`, core resolves theme tokens into concrete styles in a deterministic style-resolution pass.
- Fake adapters provide deterministic theme/capability profiles for tests.
- Theme plugins may provide token sets and platform/capability fallbacks.
- Appearance changes from adapters (dark mode, high contrast, reduced motion, color depth) invalidate only affected style/paint scopes.

**Invariants:**

- Theme data is immutable during a frame.
- Style resolution is deterministic and cacheable.
- Zero-value `Style` means no explicit override; resolved defaults come from the active theme resolver.
- Widgets do not know whether style values came from app theme, plugin theme, platform preference, or renderer fallback.

### Data Contract: styles.Color

**Purpose:** Opaque color. Constructed via `RGB`, `RGBA`, `Hex`. No public fields.

```go
package styles

type Color struct { _ [4]uint8 }

func RGB(r, g, b uint8) Color       // alpha = 255
func RGBA(r, g, b, a uint8) Color
func Hex(s string) Color             // "#RGB", "#RRGGBB", "#RRGGBBAA" (with or without alpha)
func MustHex(s string) Color         // panics on invalid hex
func (c Color) IsZero() bool
func (c Color) String() string       // "#RRGGBBAA"
```

### Data Contract: styles.Style (Builder)

**Purpose:** `styles.New()` returns a builder. Chained method calls -> `Build()` returns an opaque `Style`. Replaces `render.Style{}` struct literals.

```go
func New() *Builder

type Builder struct { /* unexported */ }
func (b *Builder) Background(c Color) *Builder
func (b *Builder) Color(c Color) *Builder
func (b *Builder) FontSize(n int) *Builder
func (b *Builder) Padding(x, y int) *Builder
func (b *Builder) Border(w int) *Builder
func (b *Builder) BorderColor(c Color) *Builder
func (b *Builder) Align(a Align) *Builder
func (b *Builder) Gap(n int) *Builder
func (b *Builder) Fill(v bool) *Builder
func (b *Builder) Direction(d Direction) *Builder
func (b *Builder) Build() Style
```

`Style` is opaque. DSL functions accept `styles.Style` as explicit overrides; resolved defaults are applied after `Render()`.

```go
type Align int
const (
    AlignStart Align = iota
    AlignCenter
    AlignEnd
    AlignStretch
)

type Direction int
const (
    DirectionHorizontal Direction = iota
    DirectionVertical
)

type Cursor int
const (
    CursorDefault Cursor = iota
    CursorHand
    CursorText
)

type ImageFit int
const (
    ImageFitFill ImageFit = iota
    ImageFitContain
    ImageFitCover
)
```

### Data Contract: DSL Option

**Purpose:** Functional option pattern for overriding per-node style and behavior. Two options only: `WithStyle` replaces the entire `Style` struct; `OnClick` sets the click action. No single-field convenience wrappers — those are API bloat.

```go
type Option func(*RenderNode)

func WithStyle(s Style) Option         // replaces all style fields (theme defaults are NOT merged)
func OnClick(a ActionID) Option        // sets OnClick (for Image nodes)
```

**Invariants:**

- Options are applied left-to-right; later options override earlier ones for the same field.
- `WithStyle` replaces the entire `Style` struct. Fields not set go to zero. Caller must include desired theme fields explicitly if partial override is needed.
- Inapplicable options (e.g., `OnClick` on `dsl.Text`) are logged as warnings in dev mode, silently skipped in prod.
- Options do not allocate — they are static function pointers. The `...Option` variadic is a slice allocation only when args > 0.

---

## Interface Contracts

### Interface Contract: Component

**Type:** API (required)

**Purpose:** Every component MUST implement this interface. `Render()` returns a slice of leaf `*RenderNode` values using the DSL. The framework's `ComponentBase.InternalRender()` wraps them into `*RenderTree`. Layout structure (Row/Col) is owned by the element tree (`dsl.MountCol`, `dsl.MountRow`). Components return only leaf nodes: text, button, input, image, rect.

```go
type Component[P any] interface {
    Render(ctx context.Context, children Children) ([]*RenderNode, error)
}
```

**Behavior Rules:**

- `Render` MUST be pure: no OS reads, no time reads, no random, no global state. Only reads from signals, props, and children.
- `Render` MUST be deterministic: same (signal state, props, children) → identical `[]*RenderNode` slice.
- Return `nil` slice to produce no visible output. Component stays mounted. Return empty slice for explicit "nothing to show".
- On error: `ComponentBase.InternalRender()` checks for `RenderError()` fallback. If present, fallback renders. Otherwise component enters error state.
- Component MUST NOT return `*RenderTree` or Row/Col nodes — the framework owns the wrapping and layout structure.

### Interface Contract: ComponentBase.InternalRender (framework)

**Type:** Framework-provided (do not override)

```go
func (b *ComponentBase[P]) InternalRender(ctx context.Context, ch Children) (*RenderTree, error) {
    // 1. Attach injected ThemeResolver to render context
    // 2. Call b.self.Render(ctx, ch)
    // 3. On error: call RenderError fallback if available
    // 4. Wrap *RenderNode in &RenderTree{Root: node}
    // 5. Run deterministic style-resolution pass after Render()
}
```

**Behavior:**

- Theme resolution is injected through render context; no package-global mutable active theme is allowed.
- `RenderError` fallback returns `*RenderNode` (not `*RenderTree`).
- Error from `Render()` with no `RenderError` fallback → component enters error state.
- Panic in `Render()` is recovered, logged, and treated as error (triggers `RenderError` if available).

### Interface Contract: HasInit

**Type:** API (optional marker interface)

```go
type HasInit interface {
    Init(ctx context.Context, host Host) error
}
```

**Purpose:** Called once after instance allocation, before `DidMount` and first `Render`. Signal creation goes here.

**Behavior:**

- Called during `Scope.GetOrCreate` for new instances.
- Returning error prevents mount (component not added to tree).
- `component.NewSignal[T](base, name, initial)` is valid only during `Init`. Calls outside `Init` panic in dev mode.

### Interface Contract: HasDidMount

```go
type HasDidMount interface {
    DidMount(ctx context.Context, host Host) error
}
```

**Behavior:**

- Called once, after `Init` (if present), before first `Render`.
- Returning error triggers transactional rollback of already-mounted siblings.

### Interface Contract: HasWillUnmount

```go
type HasWillUnmount interface {
    WillUnmount(ctx context.Context) error
}
```

**Behavior:**

- Called after context is cancelled, before waiting for workers.
- `Set` on signals after this is a no-op (signal is closed).
- Returning error is logged, not fatal.

### Interface Contract: HasOnEvent

```go
type HasOnEvent interface {
    OnEvent(ctx context.Context, ev Event) error
}
```

**Behavior:**

- Default: event continues bubbling, default behavior runs. No action needed from component.
- To stop bubbling: `ev.StopPropagation()`.
- To prevent default behavior (e.g., built-in key shortcuts): `ev.PreventDefault()`.
- Both are explicit opt-in methods on `Event`. Return `nil` on success, `error` on failure.
- Framework tracks whether any signal was written during `OnEvent` — if so, marks component dirty for re-render.

### Interface Contract: HasRenderError

```go
type HasRenderError interface {
    RenderError(ctx context.Context, err error) ([]*RenderNode, error)
}
```

**Behavior:**

- Called by `ComponentBase.InternalRender()` when `Render()` returns an error or panics.
- Returns `[]*RenderNode` fallback output (framework wraps into `*RenderTree`).
- Return `nil` slice for "no fallback visible output."

### Interface Contract: ComponentBase[P]

**Type:** API (embed)

```go
type ComponentBase[P any] struct { /* unexported fields */ }
func (b *ComponentBase[P]) Props() P
func (b *ComponentBase[P]) Go(ctx context.Context, fn func(context.Context))
// Generic signal creation — owning component read from context, set by framework before Init.
func NewSignal[T any](initial T) *Signal[T]
```

**Behavior:**

- `Props()` returns frozen props from construction.
- `Go(ctx, fn)` launches a tracked worker goroutine. Framework waits for all workers at unmount.
- `component.NewSignal[T](initial)` creates a signal bound to the component in context. Valid only during `Init`. Use `.Named("name")` for automation snapshot access. The framework includes named signal values in automation snapshots.
- Worker goroutine panics are recovered, logged, and the worker is marked done.

### Interface Contract: Scope

**Purpose:** Instance cache. Maps `InstanceKey` to component instances.

**Methods:**

- `GetOrCreate(key, token, props) (inst, created bool, err error)`
- `Sweep(activeKeys set, unmountFn)`

**Behavior:**

- New key → allocate instance → call `Init` (if implements) → call `DidMount` (if implements) → return `(inst, true, nil)`.
- Existing key + same token + same fingerprint → return `(inst, false, nil)`.
- Existing key + different token or fingerprint → error.
- `Sweep`: concurrent unmount of all instances not in `activeKeys`. Each instance: mark unmounted → cancel ctx → `WillUnmount` (if implements) → wait workers → close signals.
- `Sweep` completes all unmounts before returning. Individual unmount panics are recovered; remaining unmounts continue.

### Interface Contract: TypeToken

**Type:** API

**Purpose:** Stable component identity + props type validation + instance construction.

**Behavior:**

- `PropsType() reflect.Type` — props struct type.
- `NewBoxed(propsBox)` — validates props type, constructs instance (calls `Init` if present).
- Token identity derived from generic binding at package init.

### Interface Contract: component.Define

**Type:** API

**Purpose:** One-line component registration. Eliminates manual TypeToken + constructor boilerplate.

```go
func Define[P any]() func(...string) render.Element
```

**Behavior:**

- Creates a TypeToken for `P` at call time (once, at package init).
- Default key is derived from `P`'s type name: strip `Props` suffix, lowercase first letter (`SampleCountProps` → `"sampleCount"`).
- Returns a constructor function. Call with zero args → default key. Call with one arg → custom key.
- Props are zero-valued (`*new(P)`). For non-zero props, use a separate props-taking variant or assign after mount.

**Usage:**

```go
var SampleCount = component.Define[SampleCountProps]()
var SampleInput = component.Define[SampleInputProps]()
// SampleCount()     → key "sampleCount"
// SampleInput()     → key "sampleInput"
// SampleCount("x") → key "x"
```

### Interface Contract: ActionID

**Type:** API

**Format:** `"{ns}/{part0}/{part1}/..."` where `ns` ∈ {click, scroll, change, focus, input, submit, paste, key}. Parts match `[A-Za-z0-9._-]`.

**Behavior:**

- `Action(ns, parts...)` constructs valid `ActionID`.
- `a.Is(ns, head)` checks if action matches a namespace+prefix. Used in `OnEvent`:
  ```go
  if ev.Action.Is("click", "inc") { ... }
  ```
- Dev/test: namespace mismatch vs trigger field → error.
- Dev/test: collision per (InstanceKey, frame, trigger field) → error (layout validation).

### Interface Contract: Host

**Purpose:** Component-facing platform services access.

**Methods:**

- `Window() WindowHandle`
- `Monitor() Monitor`
- `Volume() *VolumeService` (bar host only, via type assertion)
- `Clock() *ClockService` (bar host only, via type assertion)

**Note:** `Host.Subscribe` is removed. Component workers poll services directly.

### Interface Contract: Children (type)

**Purpose:** Passed to `Render()`. Provides access to child component render output.

```go
type Children struct { ... }
func (c Children) ByName(key string) *RenderTree
func (c Children) All() []ChildRender
type ChildRender struct { Key string; Tree *RenderTree }
```

### Interface Contract: DSL Component / Element

**Purpose:** Author-facing element tree construction. Element constructors live in `toolkit/dsl` alongside render node constructors, but names MUST be distinct because Go does not support function overloading. `Element` itself is defined in `toolkit/render` (the leaf package) to avoid circular imports between `dsl` and `component`.

```go
// New returns an Element for a component instance. Key defaults to type name if empty.
func New[P any](key InstanceKey, token TypeToken, props P) render.Element

// MountCol stacks children vertically in the element tree.
func MountCol(children ...render.Element) render.Element

// MountRow arranges children horizontally in the element tree.
func MountRow(children ...render.Element) render.Element
```

Component packages export constructor functions via `component.Define[P]()` — key is auto-derived from the type name:

```go
var SampleCount = component.Define[SampleCountProps]()
// SampleCount()     → key "sampleCount"
// SampleCount("x") → key "x"
```

Auto-generated keys for static trees when key is empty. Explicit keys mandatory for builder loops.

### Interface Contract: Services (bar)

**Volume:**

```go
type VolumeService struct { ... }
func (v *VolumeService) Snapshot() VolumeSnapshot
func (v *VolumeService) ToggleMute() error
func (v *VolumeService) Change(delta float64) error
```

**Clock:**

```go
type ClockService struct { ... }
func (c *ClockService) Now() time.Time
func (c *ClockService) UntilNextTick(interval time.Duration) <-chan time.Time  // or a ticker helper
```

Components poll services in worker goroutines launched via `Go()` in `DidMount`.

### Interface Contract: Platform Driver

Same as original spec. `CreateWindow`, `CloseWindow`, `Poll`, `Present`, `Measurer`, `Monitors`, `Close`. One driver per window. Driver methods called from single goroutine per window.

### Interface Contract: Fake Driver

Same as original spec. `Inject`, `Poll`, `Present`, `Frames()`, `Reset`, strict mode.

### Interface Contract: Measurer, Clipboard, ImageProvider, FontManager

Same as original spec. Measurement cache key is `(measurerID, content, styleFingerprint)`. Map-based bounded cache (1000 entries). Full clear on overflow. No LRU bookkeeping.

---

## State Machines

### State Machine: Component Instance Lifecycle

#### States

| State        | Meaning                               |
| ------------ | ------------------------------------- |
| Unmounted    | Not in tree, no resources             |
| Initializing | `Init` running, signals being created |
| Mounting     | `DidMount` running                    |
| Mounted      | Active, receiving renders             |
| Unmounting   | Cleaning up                           |

#### Events

| Event       | Source                | Meaning                      |
| ----------- | --------------------- | ---------------------------- |
| Create      | Scope.GetOrCreate     | Key appeared in element tree |
| InitDone    | Init returned nil     | Signals ready                |
| MountDone   | DidMount returned nil | Fully mounted                |
| RenderFrame | Framework loop        | Re-render (if dirty)         |
| SignalWrite | Signal.Set            | Mark dirty, schedule render  |
| Unmount     | Sweep or shutdown     | Remove from tree             |
| Error       | Any operation         | Mount/render/init failure    |

#### Transitions

| Current      | Event        | Guard                | Next         | Actions                                                              |
| ------------ | ------------ | -------------------- | ------------ | -------------------------------------------------------------------- |
| Unmounted    | Create       | —                    | Initializing | Allocate instance, call Init                                         |
| Initializing | InitDone     | Init returns nil     | Mounting     | Signals created, call DidMount                                       |
| Initializing | Error        | Init returns error   | Unmounted    | Error returned to GetOrCreate                                        |
| Mounting     | MountDone    | DidMount returns nil | Mounted      | First render scheduled                                               |
| Mounting     | Error        | DidMount error       | Unmounting   | Rollback already-mounted siblings                                    |
| Mounted      | SignalWrite  | Signal value changed | Mounted      | Mark dirty, schedule render                                          |
| Mounted      | RenderFrame  | Component is dirty   | Mounted      | Call Render()                                                        |
| Mounted      | RenderFrame  | Component not dirty  | Mounted      | Skip Render                                                          |
| Mounted      | Unmount      | —                    | Unmounting   | Mark unmounted, cancel ctx, WillUnmount, wait workers, close signals |
| Unmounting   | Workers done | —                    | Unmounted    | Remove from scope                                                    |

**Invalid:**

- Signal write in `Unmounting`/`Unmounted` → no-op (signal closed).
- `RenderFrame` for `Unmounting`/`Unmounted` → not called.

### State Machine: Input Focus

Same as original spec. Unchanged.

### State Machine: Caret Blink

Same as original spec except: blink toggling controlled by a framework-internal virtual clock. Tests use `AdvanceTime(d Duration)` to toggle deterministically. `ForcedVisible` and `ForcedHidden` overrides available.

### State Machine: Volume Component

Same as original spec. Signals (`pct`, `muted`, `ready`, `err`) replace state fields. Worker polls service, writes signals, triggers re-render.

---

## Algorithms

### Algorithm: Frame Rebuild Loop

**Steps:**

1. If builder's tracked signals changed (or first frame), call `rootBuilder()` to produce element tree.
2. Traverse element tree depth-first; for each element with `InstanceKey`:
   a. `scope.GetOrCreate(key, token, props)`
   b. New instances: `Init` → `DidMount`. On mount error, rollback siblings.
3. Collect active keys. `scope.Sweep(activeKeys, unmountFn)` (concurrent).
4. Render pass (depth-first post-order):
   a. For each dirty mounted component, enter tracking context.
   b. Resolve children's RenderTrees into `Children`.
   c. Call `ComponentBase.InternalRender()` → pushes theme → calls `Render(ctx, children)` → wraps → pops theme. Track signal reads.
   d. On error/panic in `Render()`: call `RenderError` if available; else nil RenderTree.
   e. Stitch children's output into parent's `Children` map.
5. Assemble root `RenderTree`.
6. `layout.Compute(renderTree, measurer)` → `LayoutResult`.
7. Validate `ActionID` collisions. Return error (dev/test); log + continue.
8. `render.BuildDrawOps(layoutResult)` → `Frame`.
9. Update focus (handle disappeared targets).
10. `driver.Present(ctx, window, frame)`.
11. Build automation snapshot from framework-owned data: focus state, named signal registry, rendered input props, visible text nodes, semantic tree, and DrawOps.
12. Record metrics.

**Dirty tracking:**

- A component is dirty after any of its signals were `Set` since last render.
- After render, dirty flag is cleared for that component.
- Components with zero signal writes since last render are skipped (no `Render()` call).

### Algorithm: Signal Write Batching

**Purpose:** Multiple `Set` calls within the same synchronous context produce one render.

**Steps:**

1. `Set(v)` marks the signal's owning component dirty.
2. If no render is scheduled, schedule a deferred render (microtask: runs after current event handler / worker callback returns).
3. Subsequent `Set` calls from same context: already scheduled, no new render.
4. Cross-goroutine `Set` calls (worker goroutine → signal write) are batched per worker callback return.

### Algorithm: Builder Execution

**Purpose:** Rebuild element tree with signal-driven conditional mounting.

**Steps:**

1. Enter tracking context for builder.
2. Call `rootBuilder()`. During execution, signal `Get()` calls are tracked.
3. Exit tracking context. The builder is now subscribed to the signals it read.
4. If any tracked signal changed since last builder run (or first frame), use new element tree. Otherwise, reuse previous element tree.
5. Mount/sweep phase operates on the current element tree.

**Note:** The builder is just another tracked scope. It subscribes to signals. When a signal it read changes, the builder re-executes next frame.

### Algorithm: Event Dispatch (Bubbling — Click/Scroll)

Same as original spec. Unchanged.

### Algorithm: Event Dispatch (Direct — Input/Submit/Paste/Key)

Same as original spec. Unchanged.

### Algorithm: Input Keyboard Processing

**Steps:**

1. Emit `KeyDown` to focused component via `OnEvent`.
2. Check `ev.PreventDefault()`:
   - If false: run built-in shortcuts (Enter → Submit, Escape → blur, Backspace/Delete, arrows, Ctrl+A/C/V, text insertion).
   - If true: skip built-in processing.
3. Emit `EventInput`, `EventSubmit`, or `EventPaste` as appropriate.
4. On key release: emit `KeyUp`.

Same built-in shortcut table as original spec. Unchanged.

### Algorithm: Bar Monitor Selection

Same as original spec. Unchanged.

### Algorithm: Volume Scroll Accumulation

Same as original spec. Unchanged.

---

## Requirements

### REQ-SIG-001: Signal Creation During Init

**Level:** MUST

**Statement:** `Signal[T]` MUST be created during `Init` via `component.NewSignal[T](base, name, initial)`. The name MUST be unique within the component and is used for automation snapshots. Signals created outside `Init` MUST panic in dev mode.

**Rationale:** All signals must exist before `DidMount` and first `Render`. Late creation causes untracked signal reads for the current frame.

**Acceptance Criteria:**

- `component.NewSignal` called in `Init` succeeds.
- `component.NewSignal` called in `Render` panics (dev mode).
- `component.NewSignal` called in `DidMount` panics (dev mode).

### REQ-SIG-002: Signal Get Creates Dependency

**Level:** MUST

**Statement:** `Get()` called inside a tracking context (during `Render` or builder execution) MUST register the calling component as dependent on that signal. Subsequent `Set()` on that signal MUST mark the component dirty.

**Rationale:** Fine-grained reactivity requires automatic dependency tracking.

**Acceptance Criteria:**

- Component reads signal A in `Render`. Signal A is `Set` → component is dirty → re-renders.
- Component does NOT read signal B. Signal B is `Set` → component is NOT dirty → skipped.
- Dependency list resets each frame (clean tracking state before render pass).

### REQ-SIG-003: Signal Set Auto-Batching

**Level:** MUST

**Statement:** Multiple `Set()` calls within the same synchronous execution context MUST produce at most one render. Batching is automatic and transparent to component authors.

**Rationale:** Prevents flicker from intermediate renders and reduces frame budget waste.

**Acceptance Criteria:**

- 3 `Set()` calls in one event handler → 1 render.
- `Set()` from worker goroutine + `Set()` from another worker goroutine before next frame → 1 render.
- At most 1 pending render request exists (backpressure, REQ-APP-003 still applies).

### REQ-SIG-004: Signal Close on Unmount

**Level:** MUST

**Statement:** Signal MUST be closed when its owning component enters `Unmounting` state. `Set()` after close is a no-op. `Get()` returns last value.

**Rationale:** Prevents stale signal writes after component cleanup.

**Acceptance Criteria:**

- `Set` after `WillUnmount` → no-op, no state change.
- Signal write from still-running worker after unmount started → no-op.
- No panic, no goroutine leak from signal close.

### REQ-COMP-001: Typed Component Instance Identity

Same as original. Component instances identified by `InstanceKey`, not type name.

### REQ-COMP-002: Instance Key Resolution

Same as original. Explicit keys take precedence; auto-generated path keys for static trees; dynamic lists MUST use explicit keys.

### REQ-COMP-003: Typed Props at DSL Boundary

Same as original. Single type parameter `[P]`. Props stored as `PropsBox`. Compile-time type safety.

### REQ-COMP-004: Props Immutability

Same as original. Same key + different fingerprint → error. Remount via new key for changed props.

### REQ-COMP-005: Props Size Budget

Same as original. 1024 bytes via `gob.Encode` length. Dev/test error; prod warn.

### REQ-COMP-008: Worker Tracking

**Level:** MUST

**Statement:** `Go(ctx, fn)` launches a tracked worker goroutine. Runtime awaits all workers at unmount. Component authors MUST NOT manage waitgroups directly.

Modified from original: `Go()` stays. `SetState`/`State()` removed.

### REQ-COMP-009: Mount Failure Rollback

Same as original. Transactional depth-first mount. On error, rollback siblings in reverse order.

### REQ-COMP-010: Unmount Ordering

**Level:** MUST

**Statement:** Unmount order: (1) mark unmounted, (2) cancel ctx, (3) close signals, (4) call `WillUnmount`, (5) wait workers. Must not deadlock.

Modified from original: signal close added between ctx cancel and `WillUnmount`.

### REQ-COMP-011: Lifecycle Hook Optionality

Same as original. Marker interfaces via type assertions. Missing hooks silently skipped.

### REQ-COMP-013: Element Tree vs Render Tree Separation

Same as original. Two distinct trees. Component nesting in element tree. Render tree is pure-data output.

### REQ-RENDER-001 through REQ-RENDER-006

Same as original. Pure render, no closures, headless layout, headless draw ops, draw op kinds, measurement cache (modified: map+cap, full clear overflow).

### REQ-EVENT-001 through REQ-EVENT-005

Same as original. ActionID namespace validation, collision detection, bubbling click/scroll, direct routing, controlled input direct-only.

### REQ-FOCUS-001 through REQ-FOCUS-004

Same as original. Framework owns focus, click-to-focus, auto-blur on target disappearance, input focus commit guard.

### REQ-INPUT-001 through REQ-INPUT-011

Same as original. Controlled input ownership, rune index semantics, disabled/readonly input, number filtering, keyboard processing order, caret blink (modified: virtual clock for tests), input rendering, placeholder, viewport, blur commit.

### REQ-SCOPE-001, REQ-SCOPE-002

Same as original. Instance cache, sweep full cleanup (concurrent unmounts).

### REQ-APP-001: Root Builder

Modified: builder reads signals for conditional component mounting. If builder signals unchanged, element tree reused without re-execution. Builder returns error → keep last good tree.

### REQ-APP-002: Render Pipeline Order

Modified. Pipeline: (1) rebuild element tree (if builder signals changed), (2) mount/sweep, (3) render dirty components depth-first, (4) layout, (5) draw ops, (6) present.

### REQ-APP-003: Backpressure

Same as original. At most 1 pending render. Coalesced via signal batching.

### REQ-METRICS-001: Frame Metrics

Same as original. Plus: `signalsChanged` counter, `componentsRendered` counter, `componentsSkipped` counter.

### REQ-LOG-001: Logging Levels

Same as original.

### REQ-BACKEND-001, REQ-BACKEND-002

Same as original. Fake driver, no X11 types in core.

### REQ-BAR-001 through REQ-BAR-008

Same as original. Volume render states, confirmed-only updates, icons, scroll delta, DateTime (modified: worker polls Clock service, writes signal), bar services host (modified: services are value sources, not event emitters), bar monitor placement, window roles.

### REQ-COUNTER-001

Same as original. Counter app behavior (signals instead of state struct).

### REQ-AUTO-001: Automation Snapshot

Modified. After each render, runtime builds snapshots without component-authored `Snapshot()` methods. Each component snapshot includes named signal values registered through `component.NewSignal(base, name, initial)`, rendered input values by `input.Props.Name`, visible text nodes from its `RenderTree`, semantic nodes, and captured DrawOps. `GetFocused()` remains framework-owned. Components MAY expose custom debug data through an explicit debug hook, but routine tests MUST use the framework snapshot.

### REQ-AUTO-002: Automation Click

Same as original. Semantic targeting + coordinate escape hatch.

---

## Component Patterns

### Pattern: Volume Component with Signal State

```go
type VolumeComponent struct {
    ComponentBase[VolumeProps]
    pct   *Signal[int]
    muted *Signal[bool]
    ready *Signal[bool]
    err   *Signal[string]
    svc   *VolumeService
}

func (c *VolumeComponent) Init(ctx context.Context, host Host) error {
    c.pct = component.NewSignal(0).Named("pct")
    c.muted = component.NewSignal(false).Named("muted")
    c.ready = component.NewSignal(false).Named("ready")
    c.err = component.NewSignal("").Named("err")
    return nil
}

func (c *VolumeComponent) DidMount(ctx context.Context, host Host) error {
    c.svc = host.(services.Host).Volume()
    c.Go(ctx, func(ctx context.Context) {
        ticker := time.NewTicker(500 * time.Millisecond)
        defer ticker.Stop()
        for {
            select {
            case <-ctx.Done():
                return
            case <-ticker.C:
                snap := c.svc.Snapshot()
                c.pct.Set(snap.Percent)
                c.muted.Set(snap.Muted)
                c.ready.Set(snap.Ready)
                c.err.Set(snap.Err)
            }
        }
    })
    return nil
}

func (c *VolumeComponent) Render(ctx context.Context, ch Children) ([]*RenderNode, error) {
    pct := c.pct.Get()
    muted := c.muted.Get()
    ready := c.ready.Get()
    errStr := c.err.Get()

    if !ready {
        if errStr != "" {
            return []*RenderNode{dsl.Text("ERR", dsl.WithStyle(styles.New().Color(styles.RGB(255, 0, 0)).Build()))}, nil
        }
        return []*RenderNode{dsl.Text("--")}, nil
    }

    icon := iconForPercent(pct, muted)
    return []*RenderNode{
        dsl.Text(icon),
        dsl.Text(fmt.Sprintf("%d%%", pct)),
        dsl.Button(muteLabel(muted), Action("click", "toggle")),
    }, nil
}

func (c *VolumeComponent) OnEvent(ctx context.Context, ev Event) error {
    if ev.Action.Is("click", "toggle") {
        c.Go(ctx, func(ctx context.Context) {
            c.svc.ToggleMute()   // fire and forget
        })
    }
    // scroll accumulation via worker
    return nil
}

```

### Pattern: DateTime Component

```go
type DateTimeComponent struct {
    ComponentBase[DateTimeProps]
    time *Signal[string]
    svc  *ClockService
}

func (c *DateTimeComponent) Init(ctx context.Context, host Host) error {
    c.time = component.NewSignal("").Named("time")
    return nil
}

func (c *DateTimeComponent) DidMount(ctx context.Context, host Host) error {
    c.svc = host.(services.Host).Clock()
    // Initial load (avoid blank first frame)
    c.time.Set(c.svc.Now().Format(c.Props().Format))
    // Polling worker
    c.Go(ctx, func(ctx context.Context) {
        ticker := time.NewTicker(c.Props().TickInterval)
        defer ticker.Stop()
        for {
            select {
            case <-ctx.Done():
                return
            case <-ticker.C:
                c.time.Set(c.svc.Now().Format(c.Props().Format))
            }
        }
    })
    return nil
}

func (c *DateTimeComponent) Render(ctx context.Context, ch Children) ([]*RenderNode, error) {
    return []*RenderNode{dsl.Text(c.time.Get())}, nil
}
```

### Pattern: Counter Component (with input.Binding)

```go
type CounterComponent struct {
    ComponentBase[CounterProps]
    count *Signal[int]
    input input.Binding
}

func (c *CounterComponent) Init(ctx context.Context, host Host) error {
    c.count = component.NewSignal(0).Named("count")
    c.input = input.NewBinding(component.NewSignal(input.State{}), input.Props{Name: "text", Type: "text"})
    return nil
}

func (c *CounterComponent) Render(ctx context.Context, ch Children) ([]*RenderNode, error) {
    count := c.count.Get()
    // c.input.Snapshot() calls sig.Get() — creates signal dependency.
    inputVal := c.input.Snapshot().Value

    return []*RenderNode{
        dsl.Button("+1", Action("click", "inc")),
        dsl.Text(fmt.Sprintf("%d", count)),
        dsl.Button("-1", Action("click", "dec")),
        dsl.InputField(c.input, Action("focus", "input")),
        dsl.Text(inputVal),
    }, nil
}

// OnEvent: default is bubble + allow default. Opt-in: ev.StopPropagation(), ev.PreventDefault().
func (c *CounterComponent) OnEvent(ctx context.Context, ev Event) error {
    if ev.Action.Is("click", "inc") {
        c.count.Set(c.count.Get() + 1)
    } else if ev.Action.Is("click", "dec") {
        c.count.Set(c.count.Get() - 1)
    } else if ev.Action.Is("change", "text") {
        // React to input value changes.
    }
    return nil
}
```

**Conditional leaf nodes via inline func + append:**

```go
func (c *CounterComponent) Render(ctx context.Context, ch Children) ([]*RenderNode, error) {
    count := c.count.Get()
    nodes := []*RenderNode{
        dsl.Button("+1", Action("click", "inc")),
        dsl.Text(fmt.Sprintf("%d", count)),
        dsl.Button("-1", Action("click", "dec")),
    }
    if count != 0 {
        nodes = append(nodes, dsl.Button("Reset", Action("click", "reset")))
    }
    return nodes, nil
}
```

### Pattern: Nested Components (Card with Header and Body)

```go
// Builder — element tree owns layout structure
func rootBuilder() *render.RenderNode {
    return dsl.MountCol(
        Card("main-card"),
    )
}

// Card component — receives children resolved by framework
type CardComponent struct {
    ComponentBase[CardProps]
}

func (c *CardComponent) Render(ctx context.Context, ch Children) ([]*RenderNode, error) {
    header := ch.ByName("hdr")  // InstanceKey of HeaderComponent
    body := ch.ByName("bdy")

    return []*RenderNode{
        header.Root,        // framework will unwrap child's RenderTree
        dsl.Separator(),
        body.Root,
    }, nil
}

// Header and Body are independent components with their own signals and lifecycle.
```

---

## DSL Syntax Sugar

**Purpose:** Terse, type-safe constructor functions for building `*RenderNode` trees inside `Render()`. Separated from `render.RenderNode` (pure data) via `toolkit/dsl` package.

### Package: `toolkit/dsl`

```
toolkit/dsl/
    node.go          // Text, Button, Image, InputField, Rect (render leaf nodes)
    element.go       // New, MountCol, MountRow (element tree — layout lives here)
    options.go       // Option type, WithStyle, OnClick, etc.
    helpers.go       // Separator, Spacer
```

### Leaf Node Constructors

Required args are positional. Optional extras via `...Option`. All constructors produce `*RenderNode` values.

```go
// Text returns a KindText node with content.
func Text(content string, opts ...Option) *RenderNode

// Button returns a KindButton node with label and click action.
func Button(label string, action render.ActionID, opts ...Option) *RenderNode

// Image returns a KindImage node. Props stored in RenderNode.Props as image.Props.
// Use OnClick option for clickable images.
func Image(props image.Props, opts ...Option) *RenderNode

// InputField returns a KindInput node. The binding wraps signal + static props.
// OnInput ActionID is derived from binding.Props.Name by the framework.
func InputField(binding input.Binding, focusID render.ActionID, opts ...Option) *RenderNode

// Rect returns a KindRect node (backgrounds, separators).
func Rect(opts ...Option) *RenderNode
```

**Usage:**

```go
dsl.Text("hello")
dsl.Text("hello", dsl.WithStyle(styles.New().Color(styles.RGB(255, 0, 0)).FontSize(14).Build()))
dsl.Button("+1", render.Action("click", "inc"))
dsl.Button("+1", render.Action("click", "inc"), dsl.WithStyle(styles.New().Padding(8, 4).FontSize(14).Align(render.AlignCenter).Build()))
dsl.Image(image.Props{Src: "icon.png", Alt: "alt text"})
dsl.Image(image.Props{Src: "icon.png", Alt: "alt text"}, dsl.OnClick(render.Action("click", "open")))
dsl.InputField(myBinding, render.Action("focus", "f1"))
dsl.Rect(dsl.WithStyle(styles.New().Background(styles.Hex("#888888")).Build()))
```

### Element Tree Constructors (Layout)

Layout structure (Row/Col) lives exclusively in the element tree, not in `Render()`. Components return only leaf `[]*RenderNode`.

```go
// MountRow arranges children horizontally in the element tree.
func MountRow(children ...*RenderNode) *RenderNode

// MountCol stacks children vertically in the element tree.
func MountCol(children ...*RenderNode) *RenderNode

// Separator returns a 1px full-width horizontal line.
func Separator(opts ...Option) *RenderNode

// Spacer returns an empty rect node with given width and height.
func Spacer(w, h int) *RenderNode
```

### Options

```go
type Option func(*render.RenderNode)

func WithStyle(s styles.Style) Option
func OnClick(a render.ActionID) Option
```

**Application order:** Theme default → `WithStyle` (if present, fully replaces) → final `RenderNode`.

**Nonsense options:** `OnClick` on `Text`/`InputField`/`Rect` is logged as warning (dev), silently ignored (prod). Layout validation confirms `ActionID` namespace vs trigger field match.

### DSL Return vs Element Tree

The DSL constructs `*RenderNode` values for `Render()`. `Render()` returns a `[]*RenderNode` slice of leaf nodes. The element tree (component mounting + layout) uses `MountCol`/`MountRow`. These are distinct concerns — DSL is pure data construction; element tree carries component lifecycle and layout structure.

```go
// In Render(): DSL constructs leaf RenderNodes, returns slice
func (c *Counter) Render(ctx context.Context, ch Children) ([]*RenderNode, error) {
    count := c.count.Get()
    return []*RenderNode{
        dsl.Button("+1", render.Action("click", "inc")),
        dsl.Text(fmt.Sprintf("%d", count)),
        dsl.Button("-1", render.Action("click", "dec")),
    }, nil
}

// In rootBuilder(): Element tree for component mounting + layout
func rootBuilder() *render.RenderNode {
    return dsl.MountCol(
        Counter(),
        Input(),
    )
}
```

### Component Interface (Render)

The `Component` interface uses `Render()` returning `[]*RenderNode`. `ComponentBase.InternalRender()` wraps into `*RenderTree`:

```go
type Component[P any] interface {
    Render(ctx context.Context, children Children) ([]*RenderNode, error)
}

// ComponentBase provides InternalRender() as the framework-facing method:
func (b *ComponentBase[P]) InternalRender(ctx context.Context, ch Children) (*render.RenderTree, error) {
    ctx = theme.WithResolver(ctx, b.runtime.ThemeResolver())
    ctx = component.WithIdentity(ctx, b)   // sets owning component for NewSignal calls
    nodes, err := b.self.Render(ctx, ch)
    if err != nil {
        if re, ok := b.self.(HasRenderError); ok {
            fallback, fbErr := re.RenderError(ctx, err)
            if fbErr != nil { return nil, fbErr }
            if fallback == nil { return nil, nil }
            return &render.RenderTree{Children: fallback}, nil
        }
        return nil, err
    }
    if nodes == nil { return nil, nil }
    return &render.RenderTree{Children: nodes}, nil
}
```

**Enforcement:** Components implement `Render()`, not `InternalRender()`. `ComponentBase.InternalRender()` is unexported logic. Components produce only leaf `[]*RenderNode` — no Row/Col in render output.

### Import Convention

A typical component `Render()` file imports:

```go
import (
    "toolkit/dsl"
    "toolkit/render"    // ActionID
    "toolkit/styles"    // Color, Style
    "toolkit/component" // Children (passed to Render)
)
```

Additional imports per component needs: `toolkit/input` (for `State`, `Binding`, `NewBinding`, `Props`), `toolkit/hooks` (for lifecycle marker interfaces).

### Lint Enforcement

- Custom `golangci-lint` rule: forbid `&render.RenderNode{` in component directories.
- CI gate ensures all component render output goes through DSL.
- Lint rule: forbid implementing `InternalRender()` — components must implement `Render()`.

### Package Dependency Graph

```
toolkit/dsl → render, styles, input, component
toolkit/theme → core, render, styles
toolkit/component → core, render, signal, hooks, children
toolkit/hooks → core, render (for Event, RenderNode)
toolkit/children → render

No circular dependencies. render remains pure data and does not import adapters/renderers/platform packages.
```

### Requirements

#### REQ-DSL-001: Component Interface Returns Slice

**Level:** MUST

**Statement:** The `Component[P]` interface MUST define `Render(ctx, children) ([]*RenderNode, error)`, returning a slice of leaf render nodes. `ComponentBase.InternalRender()` wraps the result into `*RenderTree`. Components MUST NOT return Row/Col nodes — layout structure is owned by the element tree.

**Acceptance Criteria:**

- Component implements `Render()` — compiles as `Component[P]`.
- Component returns `[]*RenderNode` containing only leaf node kinds (Text, Button, Image, InputField, Rect).
- `ComponentBase.InternalRender()` is not overridable.
- Returning Row/Col from Render() is a dev/test error.

#### REQ-DSL-002: DSL Constructors Produce Valid RenderNodes

**Level:** MUST

**Statement:** `dsl.Text`, `dsl.Button`, `dsl.Image`, `dsl.InputField`, `dsl.Rect` MUST produce `*RenderNode` leaf values with correct `Kind` and fields set. `dsl.MountCol` and `dsl.MountRow` MUST produce `*RenderNode` values with `Kind == KindColumn`/`KindRow` suitable for element tree layout. Output MUST be deterministic. The functions `Row`, `Col`, `RowStyled`, `ColStyled` do NOT exist in the DSL — layout is element-tree-only.

**Acceptance Criteria:**

- `dsl.Text("hello")` produces `RenderNode{Kind: KindText, Text: "hello"}`.
- `dsl.Button("+1", action)` produces `RenderNode{Kind: KindButton, Text: "+1", OnClick: action}`.
- `dsl.MountCol(elm1, elm2)` produces `RenderNode{Kind: KindComponent or KindColumn}` valid for element tree.
- Same inputs → identical output (deterministic).
- `dsl.Row(...)` and `dsl.Col(...)` do not compile.

#### REQ-DSL-003: Injected Theme Resolver

**Level:** MUST

**Statement:** Theme MUST be resolved through an injected `ThemeResolver` and deterministic style-resolution pass. DSL functions MUST NOT read or mutate package-global theme state.

**Acceptance Criteria:**

- Concurrent tests with different theme resolvers do not interfere.
- Same render tree + same resolver + same capabilities -> identical resolved styles.
- Default theme produces visible output (zero-width nodes not silently invisible).
- Appearance changes invalidate only affected style/paint scopes.

#### REQ-DSL-004: Element Tree Nil Child Filtering

**Level:** MUST

**Statement:** `MountRow`, `MountCol` MUST filter nil children. Conditional children expressed via inline func returning nil are skipped.

**Acceptance Criteria:**

- `dsl.MountCol(comp1, nil, comp2)` → 2 children.
- Inline func returning nil → child excluded, no panic.

#### REQ-DSL-005: Inapplicable Options Logged

**Level:** MUST

**Statement:** Options inapplicable to a node kind (e.g., `OnClick` on `Text`) MUST log a warning in dev mode and be silently skipped in prod. Must not panic, must not corrupt RenderNode.

**Acceptance Criteria:**

- `dsl.Text("hello", dsl.OnClick(action))` → warning logged (dev), node renders normally with no OnClick.
- Layout pass catches namespace mismatch independently.

#### REQ-DSL-006: Layout Exclusively in Element Tree

**Level:** MUST

**Statement:** Layout containers (Row/Col) MUST only be expressed in the element tree via `MountRow`/`MountCol`. Components' `Render()` MUST return only leaf nodes. No `Row`/`Col` constructors exist for render output. `Separator` and `Spacer` are available as leaf helpers.

**Acceptance Criteria:**

- `MountRow`/`MountCol` are the only layout constructors.
- Components cannot call `Row`/`Col` (they do not compile).
- `Separator()` and `Spacer(w,h)` return leaf RenderNodes usable in element tree and Render().
- Render tree traversal preserves element-tree-determined layout structure.
- No circular dependency.

#### REQ-DSL-007: Lint Gate Against Raw RenderNode Construction

**Level:** SHOULD

**Statement:** A `golangci-lint` custom rule SHOULD forbid `&render.RenderNode{` in component package directories. Enforcement is at CI level, not compile-time.

**Acceptance Criteria:**

- Lint rule catches `&render.RenderNode{Kind: ...}`.
- `//nolint:dsl-raw` escape hatch for test helpers and layout engine internals.

---

## Edge Cases

| Case                                                                                | Expected Behavior                                                              |
| ----------------------------------------------------------------------------------- | ------------------------------------------------------------------------------ |
| Empty element tree (no components)                                                  | Render empty frame, no errors                                                  |
| Component with no children in element tree                                          | `Children` is empty; component renders normally                                |
| Same component type, different keys                                                 | Independent instances, independent signals                                     |
| Same key, different TypeToken                                                       | Error from `Scope.GetOrCreate`                                                 |
| Same key, same token, different props fingerprint                                   | Error from `Scope.GetOrCreate`                                                 |
| Component unmounted between frames                                                  | Signal closed, workers awaited, `WillUnmount` called                           |
| Component mounts, errors in `Init` or `DidMount`, remounts next frame with same key | New mount attempt after sweep clears error instance                            |
| Worker goroutine panics                                                             | Recovered, logged, worker marked done                                          |
| Signal write after component unmount                                                | No-op (signal closed)                                                          |
| Set signal to identical value (==)                                                  | No-op, no invalidation                                                         |
| Render() panics                                                                    | Recovered, logged. `RenderError` called if available. Component stays mounted. |
| Panic on consecutive frames without recovery                                        | Log suppressed after first. Error fallback rendered.                           |
| Click on disabled input                                                             | No focus change, no caret, no event                                            |
| Click at coordinates with no hit region                                             | Blur if dirty input focused; otherwise no-op                                   |
| Multiple rapid signal writes                                                        | Coalesced into single render (auto-batching)                                   |
| Builder reads signal, signal changes                                                | Builder re-executes next frame. Conditional mount/unmount occurs.              |
| Two signal writes from different worker goroutines                                  | Both mark dirty. One render after both complete (microtask boundary).          |
| DateTime first frame                                                                | Worker sets time synchronously in `DidMount` before first render               |
| Volume service unavailable                                                          | Signal stays at initial zero/pending state. Component renders "--"             |

---

## Acceptance Criteria Summary

- [ ] Signals are created in `Init`, tracked during `Render`
- [ ] `Set` on signal marks component dirty; `Get` in `Render` subscribes
- [ ] Auto-batching: multiple `Set` → one render
- [ ] Signal close on unmount; `Set` after close is no-op
- [ ] Component instances reused by `InstanceKey` across frame rebuilds
- [ ] Props immutable and fingerprinted; mismatch with same key is error
- [ ] `Go()` launches tracked workers, awaited at unmount
- [ ] Mount failure rolls back already-mounted siblings
- [ ] Unmount order: mark → cancel ctx → close signals → `WillUnmount` → wait workers
- [ ] Builder reads signals for conditional mounting; memoized when static
- [ ] `Render(ctx, Children)` is pure and deterministic; returns `[]*RenderNode` leaf nodes; framework wraps into `*RenderTree`
- [ ] Layout structure (Row/Col) is element-tree-only via `MountRow`/`MountCol`
- [ ] Render tree contains no closures; all actions are `ActionID` strings
- [ ] DSL package (`toolkit/dsl`) provides type-safe constructors for leaf render nodes AND element tree (`MountCol`, `MountRow`)
- [ ] Theme resolution uses injected resolver; no global mutable active theme; DSL constructors do not read theme
- [ ] Nil children filtered automatically in element tree constructors
- [ ] Inapplicable options logged (dev) / silently skipped (prod)
- [ ] Lint rule forbids raw `&render.RenderNode{` in component directories
- [ ] Layout headless with injected `Measurer`; produces deterministic `LayoutResult`
- [ ] Render produces closed-set `DrawOp`s; same input → identical `Frame`
- [ ] `ActionID` namespace matches trigger field
- [ ] Click events bubble; Input/Submit/Paste/Key events direct only
- [ ] Framework owns focus; click-to-focus before click dispatch
- [ ] Auto-blur when focused target disappears
- [ ] Input controlled via signals; mutations through `toolkit/input` pure functions
- [ ] Disabled input: no focus, no mutation. ReadOnly: caret ok, mutation blocked.
- [ ] Number input filters to 0-9, -, .
- [ ] `Event.PreventDefault()` blocks built-in shortcuts for KeyDown
- [ ] Caret blink framework-owned with virtual clock for deterministic testing
- [ ] Input rendering is renderer-native with selection highlight
- [ ] Blur on dirty input emits `EventChange` before `FocusChange(false)`
- [ ] Fake driver enables all tests without OS deps
- [ ] No X11 types in core toolkit packages
- [ ] Volume component: four render states, confirmed-only updates, scroll accumulation via worker
- [ ] DateTime component: time from injected `ClockService`, worker polls
- [ ] Bar uses `WindowRoleDock`; counter uses `WindowRoleNormal`
- [ ] Bar monitor selection with fallback: selected → primary → first → error
- [ ] Counter app: +1/-1 buttons, controlled input via Binding, mirrored label from input listener/state
- [ ] Automation: framework-owned component snapshots + `GetFocused()` + DrawOp assertions
- [ ] Backpressure: at most 1 pending render (auto-batching)
- [ ] `Scope.Sweep` unmounts stale instances concurrently with full cleanup
- [ ] Measurement cache bounded (1000), per-runtime, full clear on overflow
- [ ] Props size budget via `gob.Encode` length; 1024 byte limit
- [ ] Fingerprint via FNV-1a of gob-encoded props
- [ ] Children resolved depth-first post-order before parent render
- [ ] All tests run with standard `testing` library; no `testify`
- [ ] Import boundaries enforced by `golangci-lint` depguard
- [ ] Render panics recovered; error fallback rendered

---

## Shutdown Sequence

1. Receive shutdown signal (SIGTERM, window close).
2. Cancel root context (parent of all component contexts).
3. `Poll` returns error (ctx cancelled); event loop breaks.
4. Iterate all scopes; `Sweep` all instances (concurrent unmounts).
5. `CloseWindow` on each window.
6. `driver.Close()`.

Hard timeout (2 seconds) on sweep. After timeout, force-close windows and driver.
