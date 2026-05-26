# Specification: Typed Component Lifecycle Runtime

## Purpose

This specification defines the observable behavior of a typed component runtime (React-ish architecture) for a UI toolkit. The system manages component lifecycle, renders pure-data render trees, performs headless layout and draw-op generation, dispatches events, and presents frames through injected platform drivers. All behavior is testable through fake adapters without OS dependencies.

---

## Finished Application Behavior Summary

The finished system builds a component tree from typed DSL elements. Each frame, the tree is rebuilt. Component instances are reused by instance key. Components produce pure render trees. The system computes layout, generates draw operations, dispatches events, and presents frames through an injected platform driver. Focus, input, and event bubbling are framework-owned. All rendering is deterministic: same state, props, and input always produce identical frames.

---

## Boundaries

### In Scope

- Typed component lifecycle: mount, render, unmount, SetState, worker tracking
- Instance identity by InstanceKey with scope-based reuse and sweep
- Immutable typed props with freeze-on-box and fingerprint
- Pure render tree production (no closures in render output)
- Headless layout engine consuming render trees and measurer
- Headless draw-op generation (closed set of primitive draw operations)
- Framework-owned event loop: event dispatch, bubbling, focus management
- Snapshot-based automation reads
- Controlled text input with pure editing engine
- Click-to-focus, blur, and input focus commit behavior
- Component-level worker goroutines with lifecycle-bound contexts
- Host subscriptions with automatic detach on unmount
- Platform driver injection for measurer, window creation, input polling, presentation
- Fake driver for deterministic headless testing
- Bar application: Volume and DateTime leaf components
- Counter application: buttons, controlled input, mirrored label
- Configurable caret blink with deterministic test override
- Injected clipboard service with memory fallback
- Injected font manager and image provider
- Multi-monitor bar placement with monitor fallback rules

### Out of Scope

- Incremental reconciler / diff algorithm (system uses full rebuild + key-based reuse)
- Props update lifecycle (props are immutable per instance)
- Tab navigation (click-to-focus + programmatic focus only)
- Wayland backend (architecture must not block it, but it is not implemented)
- System tray / traybar
- Full bar parity beyond Volume + DateTime
- Workspace, CPU, RAM, Disk, Battery, Microphone modules
- Real audio backend execution
- Real clock assertions
- X11 strut / reserved-space
- PNG backend for anything beyond tests
- Old Flux compatibility beyond automation reads
- Old DSL compatibility shims
- `toolkit/apputil`
- Pixel-level visual assertions in X11 smoke tests
- `testify` or third-party assertion libraries
- Dead-key / IME composition
- Non-fixed-width rune rendering in input

### System Responsibilities

- Window creation and lifecycle
- Host creation and injection
- Event loop: poll, map coords to hit regions, dispatch, bubble
- Render loop: rebuild element tree, layout, draw-op generation, present
- Backpressure: coalesce pending render requests (at most 1 pending)
- Focus state: track focused target, auto-blur on target removal
- Caret blink: own visual phase state, toggle on interval
- Metrics: frame counters, durations, drops
- Automation snapshots after each render
- Scope: instance cache, key-based lookup, sweep of unreachable instances
- Mount/unmount orchestration: depth-first mount, reverse-order rollback on failure
- Event bubbling: deepest target first, up parent chain

### External Responsibilities

- App authors: define component types, provide root builder, implement Render()
- Platform drivers: provide measurer, window creation, input polling, frame presentation
- Clipboard providers: get/set clipboard text
- Font managers: provide font faces and text measurement
- Image providers: resolve image sources to image data
- Service adapters: volume control, clock, workspace queries (bar app)

### Assumptions

- Rendering happens on a single-threaded event loop
- Props are small config objects (size budget enforced in dev/test)
- InstanceKey is framework identity, not component business props
- Platform drivers are injected at construction time and do not change per frame
- Text measurement is deterministic for the same font config
- Clipboard is available or falls back to in-memory

### Constraints

- `toolkit/component` and core contracts MUST NOT import `toolkit/platform/*`
- X11 types stay under `toolkit/platform/x11`
- Monitor data uses generic `platform.Monitor`
- Render tree contains no closures, no component instances, no host references
- `Render(ctx, state)` is pure: no OS reads, no time reads, no random, no global state
- Author-facing DSL uses typed props structs, not `any` or `map[string]any`
- Dev/tests use only standard `testing`; no `testify` or third-party assertion libraries
- Monorepo with single `go.mod`

---

## Data Contracts

### Data Contract: InstanceKey

**Purpose:** Stable identity for a component instance across frame rebuilds.

| Field | Type | Required | Constraints | Description |
|---|---|---|---|---|
| (value) | string | yes | Unique within its scope; resolved from explicit key or static path | Component instance identifier |

**Invariants:**
- Each InstanceKey MUST identify at most one runtime component instance per scope
- Same InstanceKey with different TypeToken => error
- Same (InstanceKey, TypeToken) with different PropsBox.Fingerprint() => error

**Lifecycle:**
- Created when: DSL element tree node declares key
- Deleted when: Scope.Sweep determines key is not present in rebuilt root

### Data Contract: PropsBox

**Purpose:** Frozen, fingerprinted container for component props passed through DSL boundary.

| Field | Type | Required | Constraints | Description |
|---|---|---|---|---|
| (type) | reflect.Type | yes | Derives from P generic parameter | Props concrete type |
| (fingerprint) | uint64 | yes | Computed once at boxing; O(1) comparison | Stable identity of props content |
| (data) | P | yes | Deep-frozen copy of original | Immutable props data |

**Invariants:**
- Props are immutable after boxing
- Fingerprint MUST NOT change for the same props content
- Props SHALL NOT exceed the size budget (dev/test error; prod warn + still freeze)

**Lifecycle:**
- Created when: DSL `Component[P](key, token, props)` is called, boxing props
- Never updated once created
- Deleted when: instance is unmounted and garbage collected

### Data Contract: RenderTree / RenderNode

**Purpose:** Pure-data intermediate representation produced by component Render(), consumed by layout engine.

| Field | Type | Required | Constraints | Description |
|---|---|---|---|---|
| Kind | Kind | yes | One of: text, row, column, button, image, input | Node semantic kind |
| Text | string | no | Meaningful for text, button, input nodes | Text content |
| Children | []*RenderNode | no | Meaningful for row, column, button containers | Child render nodes |
| ImageSrc | string | no | Only when Kind == KindImage | Image source identifier |
| ImageAlt | string | no | Only when Kind == KindImage | Alt text for missing/error images |
| OnClick | ActionID | no | Namespace MUST be "click" | Click action target |
| OnScroll | ActionID | no | Namespace MUST be "scroll" | Scroll action target |
| OnChange | ActionID | no | Namespace MUST be "change" | Change action target |
| OnInput | ActionID | no | Namespace MUST be "input" | Input action target |
| OnSubmit | ActionID | no | Namespace MUST be "submit" | Submit action target |
| OnPaste | ActionID | no | Namespace MUST be "paste" | Paste action target |
| OnKeyDown | ActionID | no | Namespace MUST be "key" | Key down observation target |
| OnKeyUp | ActionID | no | Namespace MUST be "key" | Key up observation target |
| FocusID | ActionID | no | Namespace MUST be "focus" | Focusable node identity |
| Input | InputMeta | no | Only when Kind == KindInput | Controlled input metadata |
| Style | Style | yes | Always present | Layout and visual style |

**Invariants:**
- RenderNodes have no identity across frames; only InstanceKey persists
- Render output is pure data: no closures, no component references, no host references
- ActionID namespace MUST match its trigger field (e.g. OnClick requires "click/...")
- State, props, and input in => identical RenderTree out (determinism)

**Lifecycle:**
- Created when: Component.Render() returns
- Consumed by: layout.Compute() in same frame
- Discarded after: frame is complete

### Data Contract: LayoutResult

**Purpose:** Output of the headless layout engine: positioned nodes and hit-test index for a frame.

| Field | Type | Required | Constraints | Description |
|---|---|---|---|---|
| Tree | *RenderTree | yes | Original render tree | Input tree for reference |
| Nodes | []PositionedNode | yes | Ordered by depth-first traversal | Positioned nodes with rects |
| Hits | []HitRegion | yes | Sorted by z-order (last = topmost) | Clickable/targetable regions |

**PositionedNode fields:**

| Field | Type | Description |
|---|---|---|
| Index | int | Sequential node index |
| Instance | InstanceKey | Owning component instance |
| Rect | flex.Rect | Positioned rectangle |
| Kind | Kind | Node kind |
| Text | string | Node text content |
| OnClick / OnScroll / OnChange / OnInput / OnSubmit / OnPaste / OnKeyDown / OnKeyUp | ActionID | Action targets |
| FocusID | ActionID | Focus target |
| Input | InputMeta | Input metadata if Kind == KindInput |

**HitRegion fields:**

| Field | Type | Description |
|---|---|---|
| Index | int | Index into Nodes |
| Instance | InstanceKey | Owning component instance |
| Action | ActionID | Action to dispatch (derived from trigger field) |
| Rect | flex.Rect | Hit-test rectangle |

**Invariants:**
- Hit regions are produced only for nodes with non-empty action targets or FocusID
- ActionID uniqueness per (InstanceKey, frame, trigger field) MUST be enforced (dev/test error)

**Lifecycle:**
- Created when: layout.Compute() runs
- Consumed by: render.BuildDrawOps() and event dispatch in same frame
- Discarded after: frame is complete

### Data Contract: Frame

**Purpose:** Headless draw operations and hit regions for one frame, consumed by platform driver.

| Field | Type | Description |
|---|---|---|
| DrawOps | []DrawOp | Ordered draw operations |
| Hits | []HitRegion | Hit-test index for this frame |

**DrawOp fields:**

| Field | Type | Description |
|---|---|---|
| Kind | DrawOpKind | One of: OpDrawText, OpDrawRect, OpClipRect, OpDrawCaret, OpDrawImage |
| Rect | flex.Rect | Draw target rectangle |
| Text | string | Text content (for text operations) |
| Color | Color | Draw color |

**Invariants:**
- Same (state, props, input) MUST produce identical Frame (ordering and values)

**Lifecycle:**
- Created when: render.BuildDrawOps() runs
- Consumed by: platform.Driver.Present() in same frame
- Discarded after: present completes

### Data Contract: State (input.State)

**Purpose:** Pure-data controlled input state, owned by component.

| Field | Type | Required | Constraints | Description |
|---|---|---|---|---|
| Value | string | yes | Valid UTF-8 | Current input text |
| Cursor | int | yes | Rune index, 0 <= cursor <= len(runes) | Caret position |
| ViewStart | int | yes | Rune index | First visible rune column |
| SelectionAnchor | int | yes | Rune index | Selection pivot position |
| Selecting | bool | yes | | Whether selection is active |
| Dirty | bool | yes | | Whether value has been modified since last blur |

**Invariants:**
- All cursor/selection/view indices are rune indices, not byte offsets
- 0 <= Cursor <= rune_count(Value)
- 0 <= ViewStart <= Cursor (unless viewport constraints force clamp)

**Lifecycle:**
- Created when: component initializes state or input.StateFromValue() is called
- Updated when: input events are applied via toolkit/input pure functions
- Read by: component.Render() to populate InputMeta in render tree

### Data Contract: InputMeta

**Purpose:** Input node rendering metadata carried in RenderNode.

| Field | Type | Required | Constraints | Description |
|---|---|---|---|---|
| Name | string | yes | | Input field identifier |
| Type | InputType | yes | "text" or "number" | Input type |
| Value | string | yes | | Current value text |
| Placeholder | string | no | | Placeholder text when value empty |
| Cursor | int | yes | Rune index | Caret position |
| ViewStart | int | yes | Rune index | First visible rune |
| SelectionAnchor | int | yes | Rune index | Selection pivot |
| Selecting | bool | yes | | Selection active flag |
| Dirty | bool | yes | | Modified since last blur |
| Disabled | bool | yes | Default false | Cannot focus or mutate |
| ReadOnly | bool | yes | Default false | Can focus but cannot mutate |
| Required | bool | yes | Default false | Required field marker |
| Invalid | bool | yes | Default false | Validation failure marker |
| Loading | bool | yes | Default false | Loading state marker |

### Data Contract: Event

**Purpose:** Framework-dispatched event carrying action targets and payloads.

| Field | Type | Description |
|---|---|---|
| Kind | EventKind | Event type: Click, Scroll, Change, FocusChange, Input, Submit, Paste, KeyDown, KeyUp |
| Target | Target | Resolved {InstanceKey, ActionID} that was hit or owns focus |
| Current | InstanceKey | Current component in bubble path |
| Button | int | Mouse button number (Click, Scroll) |
| DeltaX | int | Scroll horizontal delta |
| DeltaY | int | Scroll vertical delta |
| Text | string | General text payload |
| Input | InputEvent | Controlled input payload (Input events) |
| Key | KeyEvent | Key event payload (KeyDown, KeyUp) |
| Focused | bool | Focus gained/lost (FocusChange) |

**InputEvent fields:**

| Field | Type | Description |
|---|---|---|
| Name | string | Input field name |
| PrevValue | string | Value before this event |
| Value | string | Value after this event |
| PrevCursor | int | Cursor before this event |
| Cursor | int | Cursor after this event |
| ViewStart | int | Current viewport start |
| SelectionAnchor | int | Selection anchor |
| Selecting | bool | Selection active |
| SelectionStart | int | Computed selection start |
| SelectionEnd | int | Computed selection end |
| Dirty | bool | Dirty flag |

**KeyEvent fields:**

| Field | Type | Description |
|---|---|---|
| KeySym | uint32 | X11 keysym |
| Code | uint32 | Key code |
| Name | string | Key name |
| Text | string | Composed text from platform |
| Ctrl | bool | Ctrl modifier |
| Shift | bool | Shift modifier |
| Alt | bool | Alt modifier |
| Meta | bool | Meta modifier |

### Data Contract: VolumeSnapshot

**Purpose:** Volume service state snapshot.

| Field | Type | Required | Constraints | Description |
|---|---|---|---|---|
| Percent | int | yes | 0-100 or backend-clamped | Volume level |
| Muted | bool | yes | | Mute state |
| Ready | bool | yes | | Service is ready |
| Err | string | no | | Error message if not ready with error |

**Invariants:**
- Ready=false without Err means pending (not yet loaded)
- Ready=false with Err means service error
- Percent and Muted retain last known values even when Ready=false

### Data Contract: Monitor

**Purpose:** Generic monitor geometry, platform-independent.

| Field | Type | Required | Constraints | Description |
|---|---|---|---|---|
| ID | string | yes | | Unique monitor identifier |
| Name | string | no | | Human-readable name |
| X | int | yes | | Left edge |
| Y | int | yes | | Top edge |
| Width | int | yes | > 0 | Width in pixels |
| Height | int | yes | > 0 | Height in pixels |
| Primary | bool | yes | | Whether this is the primary monitor |
| Scale | float64 | yes | > 0 | Device scale factor |

---

## Interface Contracts

### Interface Contract: RuntimeComponent

**Type:** API

**Purpose:** Component author contract. Defines what a component MUST implement to participate in the runtime.

**Inputs:**

| Name | Type | Required | Description |
|---|---|---|---|
| ctx | context.Context | yes | Component-scoped context, cancelled at unmount |
| state | T | yes | Current typed immutable state |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| renderTree | *RenderTree | Pure-data render output for this frame |
| err | error | Render failure (renders fallback via HasRenderError if available) |

**Behavior Rules:**
- `Render(ctx, state)` MUST be pure: no OS reads, no time reads, no random, no global state
- `Render(ctx, state)` MUST be deterministic: same (state, ctx-contextual-input) => same RenderTree
- `Render(ctx, state)` returns the component's full render subtree (it MAY create Children nodes freely)
- On error, if component implements HasRenderError, that fallback render is used; otherwise the component is errored
- Component authors MUST NOT manage waitgroups directly

### Interface Contract: HasDidMount

**Type:** API (optional marker interface)

**Purpose:** Called once after instance is mounted into the tree.

**Inputs:**

| Name | Type | Required | Description |
|---|---|---|---|
| ctx | context.Context | yes | Component-scoped context |
| host | Host | yes | Host interface for subscriptions and services |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| err | error | Mount failure (triggers rollback) |

**Behavior Rules:**
- Called once, after instance creation and state initialization
- Called before the first Render
- Returning error triggers transactional rollback of already-mounted siblings

### Interface Contract: HasWillUnmount

**Type:** API (optional marker interface)

**Purpose:** Called when instance is about to be removed from the tree.

**Inputs:**

| Name | Type | Required | Description |
|---|---|---|---|
| ctx | context.Context | yes | Already-cancelled context |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| err | error | Unmount error (logged, not fatal) |

**Behavior Rules:**
- Called AFTER ctx is cancelled and instance is marked unmounted
- Called BEFORE waiting for workers
- SetState calls after this point are rejected

### Interface Contract: HasOnEvent

**Type:** API (optional marker interface)

**Purpose:** Receives framework-dispatched events for this component instance.

**Inputs:**

| Name | Type | Required | Description |
|---|---|---|---|
| ctx | context.Context | yes | Component-scoped context |
| ev | Event | yes | Framework event with resolved target |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| handled | bool | True if component consumed the event |
| stop | bool | True to stop bubbling (only relevant for bubbling events) |
| err | error | Event handling error |

### Interface Contract: HasRenderError

**Type:** API (optional marker interface)

**Purpose:** Provides fallback render output when Render() returns an error.

**Inputs:**

| Name | Type | Required | Description |
|---|---|---|---|
| ctx | context.Context | yes | Component-scoped context |
| state | T | yes | Current state at time of error |
| err | error | yes | The error from Render() |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| renderTree | *RenderTree | Fallback render output |

### Interface Contract: Host

**Type:** API

**Purpose:** Component-facing interface for platform services and subscriptions.

**Inputs:**

| Name | Type | Required | Validation | Description |
|---|---|---|---|---|
| ctx | context.Context | yes | Must be component-scoped | For Subscribe, events are detached on cancel |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| Window | WindowHandle | Platform window handle |
| Monitor | MonitorInfo | Current monitor information |
| eventChan | <-chan HostEvent | Events for subscribed types |
| reader | io.ReadCloser | Config file reader |

**Behavior Rules:**
- `Subscribe(ctx, events...)` MUST detach listeners when ctx is cancelled
- Subscribe MUST NOT leak channels after unmount
- Multiple Subscribe calls with the same event types produce independent channels
- Host MAY be type-asserted to service-specific interfaces (e.g., services.Host)

**Errors:**

| Error | Cause | Expected Behavior |
|---|---|---|
| Context cancelled | Unmount or external cancel | Channel closed, listeners detached |
| Config path not found | Missing file | Return os.ErrNotExist |

### Interface Contract: Scope

**Type:** API

**Purpose:** Instance cache. Maintains mapping from InstanceKey to runtime instances.

**Inputs:**

| Name | Type | Required | Validation | Description |
|---|---|---|---|---|
| key | InstanceKey | yes | Non-empty | Component identity |
| token | TypeToken | yes | Non-nil | Component type token |
| props | PropsBox | yes | Non-nil | Frozen props |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| inst | any | Runtime component instance (created or reused) |
| created | bool | True if a new instance was created |
| err | error | Type or props mismatch error |

**Behavior Rules:**
- `GetOrCreate(key, token, props)` with new key: creates instance, returns (inst, true, nil)
- `GetOrCreate(key, token, props)` with existing key + same token + same props fingerprint: returns existing (inst, false, nil)
- `GetOrCreate(key, token, props)` with existing key + different token: returns error
- `GetOrCreate(key, token, props)` with existing key + same token + different props fingerprint: returns error
- `Sweep(activeKeys, unmountFn)` MUST call unmountFn for every key not in activeKeys
- Sweep unmount order is unspecified but MUST complete all unmounts

**Errors:**

| Error | Cause | Expected Behavior |
|---|---|---|
| Type mismatch | Different TypeToken for same key | Error returned, existing instance preserved |
| Props mismatch | Different props fingerprint for same (key, token) | Error returned, existing instance preserved |

### Interface Contract: Component Helper

**Type:** API

**Purpose:** Base component struct providing SetState, Go, State(), Props().

**Inputs/Outputs:**

| Method | Input | Output | Description |
|---|---|---|---|
| State() | — | T | Returns current typed state |
| Props() | — | P | Returns frozen typed props |
| SetState(fn) | fn: func(prev T) T | error | Applies pure state transform |
| Go(ctx, fn) | ctx, fn: func(context.Context) | — | Launches tracked worker |

**Behavior Rules:**
- `SetState(fn)` applies fn to current state; multiple SetState calls preserve ordering
- `SetState` coalesces render requests; at most 1 pending render
- `SetState` after unmount returns error
- `Go(ctx, fn)` registers the goroutine; runtime waits for all workers at unmount
- State with reference fields (map, slice, shared pointer) MUST use copy-on-write in the updater function

**Errors:**

| Error | Cause | Expected Behavior |
|---|---|---|
| "unmounted" | SetState after WillUnmount | Error returned, state not updated |

### Interface Contract: TypeToken

**Type:** API

**Purpose:** Stable component identity + props type validation + instance construction.

**Behavior Rules:**
- `ComponentType()` returns the reflect.Type of the runtime component
- `PropsType()` returns the reflect.Type of the props struct
- `NewBoxed(propsBox)` validates props type matches PropsType(), constructs a new instance
- Token identity is derived from generic binding at package init time
- Tokens live in app packages; toolkit only depends on the TypeToken interface

### Interface Contract: ActionID

**Type:** API

**Purpose:** Namespaced, parseable action identifier carried in render output.

**Format:** `"{ns}/{part0}/{part1}/..."` where ns is one of: click, scroll, change, focus, input, submit, paste, key. Parts restricted to `[A-Za-z0-9._-]`.

**Behavior Rules:**
- `Action(ns, parts...)` constructs a valid ActionID
- `Match(id, ns, head)` checks namespace and prefix; returns remaining parts and ok
- Match MUST be allocation-free
- Dev/test: namespace mismatch (e.g. click event targeting scroll/...) is an error
- Prod: namespace mismatch is ignored + rate-limited log
- Collisions per (trigger field) within a single instance per frame => dev/test error

### Interface Contract: PropsBox (BoxProps)

**Type:** API

**Purpose:** Freezes and fingerprints component props at DSL boundary.

**Behavior Rules:**
- `BoxProps[P](p)` deep-copies slices and maps (freeze)
- Computes fingerprint once in O(size(props))
- Fingerprint is stable for same content
- Dev/test enforces size budget; prod logs warning but still freezes

### Interface Contract: DSL Component

**Type:** API

**Purpose:** Author-facing element tree node for component instantiation.

**Signature:** `Component[P any](key InstanceKey, token TypeToken, props P) Element`

**Behavior Rules:**
- Stores (key, token, boxedProps) in element tree
- key is required for any repeated or dynamic list
- Static fixed trees MAY use fallback path-based keys

### Interface Contract: App.SetRootBuilder

**Type:** API

**Purpose:** Registers the root element tree builder with the application.

**Signature:** `SetRootBuilder(fn func() dsl.Element) error`

**Behavior Rules:**
- Each frame: root = builder(); traverse entire tree; mount/reuse by InstanceKey; sweep removed keys
- On builder error: keep last good tree/frame; return error to caller (framework logs + halts updates)

### Interface Contract: Platform Driver

**Type:** Integration

**Purpose:** Injected platform backend for window management, input, measurement, and presentation.

**Inputs/Outputs:**

| Method | Input | Output | Description |
|---|---|---|---|
| Measurer() | — | layout.Measurer | Returns platform measurer |
| Monitors(ctx) | ctx | ([]Monitor, error) | Returns all available monitors |
| CreateWindow(ctx, cfg) | ctx, WindowConfig | (Window, error) | Creates a platform window |
| QueryWindow(ctx, w) | ctx, Window | (WindowInfo, error) | Queries window properties |
| CloseWindow(ctx, w) | ctx, Window | error | Closes and destroys window |
| Poll(ctx, w) | ctx, Window | (InputEvent, error) | Blocks until next input event |
| Present(ctx, w, frame) | ctx, Window, Frame | error | Draws frame to window |
| Close() | — | error | Shuts down driver |

**WindowConfig fields:** Title (string), Role (WindowRole), X, Y, W, H (int)

**WindowRole values:** "normal", "dock"

**WindowInfo fields:** ID, Title, Role, X, Y, W, H

**Behavior Rules:**
- Poll blocks until an event is available or context is cancelled
- Present draws the headless frame to the target window
- Close shuts down the entire driver
- Monitors returns generic Monitor structs independent of platform

**Errors:**

| Error | Cause | Expected Behavior |
|---|---|---|
| Window creation failure | Platform error | Error returned, nil window |
| Present on closed window | Window already closed | Error returned |
| Poll on closed window | Window already closed | Error returned |

### Interface Contract: Fake Driver

**Type:** Integration (test)

**Purpose:** Deterministic driver for headless tests. No OS dependencies.

**Behavior Rules:**
- `Inject(w, event)` enqueues input events into per-window queues
- `Poll(ctx, w)` pops from queue in order, blocks like real driver
- `Present(ctx, w, frame)` stores last frame; appends to per-window `Frames()` history
- `Frames() []Frame` returns all frames presented for a window
- `QueryWindow` returns role/geometry/title
- `SetMonitors(monitors)` configures available monitor list
- Strict mode: rejects operations on closed/uncreated windows
- `Reset()` clears all per-window state (frames, events, windows, monitors)

### Interface Contract: Measurer

**Type:** Integration

**Purpose:** Provides text measurement for layout engine.

**Behavior Rules:**
- `MeasurerID() uint64` returns a fingerprint that is stable for the same font config
- `TextSize(text, style) (w, h int)` returns pixel width and height
- Measurement cache key is (measurerID, kind, content, styleFingerprint)

### Interface Contract: Clipboard

**Type:** Integration

**Purpose:** System or in-memory clipboard for cut/copy/paste.

**Behavior Rules:**
- `Set(ctx, text)` stores text
- `Get(ctx)` retrieves text
- X11 driver uses system clipboard if available
- Fallback is in-memory clipboard
- Tests use memory clipboard

### Interface Contract: ImageProvider

**Type:** Integration

**Purpose:** Resolves image sources to image data.

**Behavior Rules:**
- `GetImage(ctx, src, size)` returns image for given source and pixel size
- Missing source or error: returns error; renderer shows alt text in red
- SVG required for Volume icons
- Images loaded from disk path
- Format-agnostic at interface level

### Interface Contract: FontManager

**Type:** Integration

**Purpose:** Provides font faces and text measurement.

**Behavior Rules:**
- `Face(size)` returns font.Face at specified pixel size
- `TextSize(text, size)` returns (width, height)

### Interface Contract: Bar Services Host

**Type:** API (apps/bar)

**Purpose:** Extended Host for bar components to access domain services.

**Behavior Rules:**
- MUST embed component.Host
- `Volume()` returns services.Volume (MAY be nil; nil = mount failure)
- `Clock()` returns services.Clock (MAY be nil; nil = mount failure)
- Type-asserted in DidMount; missing interface = mount error

### Interface Contract: services.Volume

**Type:** API (apps/bar)

**Purpose:** Volume control service for Volume component.

| Method | Input | Output | Description |
|---|---|---|---|
| Snapshot(ctx, device) | ctx, device string | (VolumeSnapshot, error) | Current volume state |
| Events(ctx, device) | ctx, device string | <-chan VolumeEvent | Event stream |
| ToggleMute(ctx, device) | ctx, device string | error | Toggle mute |
| Change(ctx, device, delta) | ctx, device string, delta float64 | error | Change volume by delta percent |

### Interface Contract: services.Clock

**Type:** API (apps/bar)

**Purpose:** Injected time source for DateTime component.

| Method | Input | Output | Description |
|---|---|---|---|
| Now() | — | time.Time | Current time |
| Every(ctx, d) | ctx, interval time.Duration | <-chan time.Time | Ticker channel |

---

## State Machines

### State Machine: Component Instance Lifecycle

#### States

| State | Meaning | Entry Conditions | Exit Conditions |
|---|---|---|---|
| Unmounted | Not in tree, no resources | Initial state; or after sweep unmount | GetOrCreate called |
| Mounting | Being mounted depth-first | GetOrCreate created new instance | Mount complete or mount fails |
| Mounted | Active in tree, receiving renders | Mount succeeded (DidMount returned nil) | Unmount triggered or sweep removes |
| Unmounting | Cleaning up before removal | Key removed from tree; or app shutdown | All workers done; WillUnmount called |

#### Events

| Event | Source | Meaning |
|---|---|---|
| Create | Scope.GetOrCreate | Key appeared in element tree |
| Reuse | Scope.GetOrCreate | Key already exists, token+fingerprint match |
| Mounted | DidMount returned nil | Instance fully mounted |
| RenderFrame | Framework loop | Rebuild and render |
| SetState | Component code | State change requested |
| Unmount | Scope.Sweep or shutdown | Key removed or app stopping |
| Error | Any operation | Mount or render or setState failure |

#### Transitions

| Current State | Event | Guard | Next State | Actions |
|---|---|---|---|---|
| Unmounted | Create | — | Mounting | Allocate instance, init state, call DidMount |
| Mounting | Mounted | DidMount returns nil | Mounted | First render scheduled |
| Mounting | Error | DidMount returns error | Mounting → Unmounting | Rollback already-mounted siblings in reverse order |
| Mounted | Reuse | Same token+fingerprint | Mounted | No-op, keep instance |
| Mounted | RenderFrame | — | Mounted | Call Render(), produce render tree |
| Mounted | SetState | Not unmounted | Mounted | Apply transform, coalesce render request |
| Mounted | SetState | Instance is unmounting/ed | Unmounting | Return error, no state change |
| Mounted | Unmount | — | Unmounting | Mark unmounted, cancel ctx, call WillUnmount, wait workers |
| Unmounting | (workers done) | — | Unmounted | Remove from scope |

#### Invalid Transitions

| Current State | Event | Expected Behavior |
|---|---|---|
| Unmounted | SetState | Error returned |
| Unmounted | RenderFrame | Not called (not in tree) |
| Unmounting | SetState | Error returned |
| Unmounting | RenderFrame | Not called (marked unmounted) |

### State Machine: Input Focus

#### States

| State | Meaning | Entry Conditions | Exit Conditions |
|---|---|---|---|
| NoFocus | Nothing focused | Initial state; or blur occurred | A focusable node is clicked |
| Focused | A component has focus | Click on focusable node; or programmatic focus | Click on non-focusable, or focused target disappears |
| FocusedInput | A KindInput node has focus | Focused state + target is KindInput | Blur or target changes to non-input |

#### Events

| Event | Source | Meaning |
|---|---|---|
| ClickFocusable | Hit-test on node with FocusID | User clicked a focusable node |
| ClickNonFocusable | Hit-test on node without FocusID | User clicked outside any focusable node |
| TargetDisappeared | Sweep or render output changed | Focused node removed or non-visible |
| ProgrammaticFocus | Component code | Component requests focus |

#### Transitions

| Current State | Event | Guard | Next State | Actions |
|---|---|---|---|---|
| NoFocus | ClickFocusable | — | Focused (or FocusedInput if KindInput) | Focus target, dispatch FocusChange(true) |
| Focused | ClickFocusable | Same target | Focused (or FocusedInput) | No FocusChange |
| Focused | ClickFocusable | Different target | Focused (or FocusedInput) | Blur previous: if dirty input, emit EventChange + FocusChange(false); FocusChange(true) on new |
| Focused | ClickNonFocusable | Current target is KindInput + dirty | NoFocus | Emit EventChange + FocusChange(false) |
| Focused | ClickNonFocusable | Current target not dirty input | NoFocus | Emit FocusChange(false) |
| Focused | TargetDisappeared | — | NoFocus | If dirty input: emit EventChange + FocusChange(false); clear focus |
| NoFocus | ProgrammaticFocus | Valid target exists | Focused | Focus target, dispatch FocusChange(true) |

#### Invalid Transitions

| Current State | Event | Expected Behavior |
|---|---|---|
| NoFocus | ClickNonFocusable | No-op (already unfocused) |
| NoFocus | TargetDisappeared | No-op |

### State Machine: Caret Blink

#### States

| State | Meaning | Entry Conditions | Exit Conditions |
|---|---|---|---|
| Hidden | Caret not visible | Initial state; or blink interval toggle | Blink interval toggles to visible |
| Visible | Caret visible | Blink interval toggle | Blink interval toggles to hidden; or input loses focus |
| ForcedVisible | Caret always visible (test) | ForcedVisible flag set | Test reset |

#### Events

| Event | Source | Meaning |
|---|---|---|
| BlinkTick | Timer (interval elapsed) | Toggle visibility |
| FocusGained | Focus transitions to FocusedInput | Start blink cycle |
| FocusLost | Focus transitions away from input | Stop blink, hide caret |
| TestForceVisible | Test code | Freeze blink to visible |
| TestForceHidden | Test code | Freeze blink to hidden |

#### Transitions

| Current State | Event | Guard | Next State | Actions |
|---|---|---|---|---|
| Hidden | BlinkTick | FocusedInput + blink enabled | Visible | Draw caret |
| Visible | BlinkTick | FocusedInput + blink enabled | Hidden | Hide caret |
| Hidden or Visible | FocusGained | — | Visible | Reset timer, draw caret |
| Hidden or Visible | FocusLost | — | Hidden | Stop timer, hide caret |
| Any | TestForceVisible | — | ForcedVisible | Override: always draw caret |
| Any | TestForceHidden | — | Hidden | Override: never draw caret |

### State Machine: Volume Component

#### States

| State | Meaning | Entry Conditions | Exit Conditions |
|---|---|---|---|
| Pending | Awaiting first snapshot | DidMount, no snapshot yet | Snapshot received or error |
| Success | Normal display | Snapshot with Ready=true, Err="" | Error or service event with Err |
| Muted | Muted display | Snapshot with Muted=true | Unmuted or error |
| Error | Service error | Error on snapshot or event with Err!="" | Successful snapshot received |

#### Events

| Event | Source | Meaning |
|---|---|---|
| SnapshotLoaded | Volume service | Initial or event snapshot received |
| SnapshotError | Volume service | Service returned error |
| Click | User interaction | Toggle mute requested |
| Scroll | User interaction | Volume change requested |
| ToggleResult | Volume adapter | Toggle command result |
| ChangeResult | Volume adapter | Change command result |

#### Transitions

| Current State | Event | Guard | Next State | Actions |
|---|---|---|---|---|
| Pending | SnapshotLoaded | Ready=true, Err="" | Success or Muted | Render N% with appropriate icon |
| Pending | SnapshotError | Err!="" | Error | Render "ERR", no icon, red text |
| Pending | Click | — | Pending | Enqueue mute toggle |
| Success | SnapshotLoaded | Muted=true | Muted | Render with muted icon, red text |
| Success | SnapshotLoaded | Muted=false | Success | Render N% with unmuted icon |
| Success | SnapshotError | — | Error | Render "ERR", no icon, red text |
| Success | Click | — | Success | Enqueue toggle; UI does not change until confirmed |
| Success | Scroll | — | Success | Enqueue change; UI does not change until confirmed |
| Muted | SnapshotLoaded | Muted=false | Success | Render N% with unmuted icon |
| Muted | SnapshotError | — | Error | Render "ERR" |
| Muted | Click | — | Muted | Enqueue toggle |
| Error | SnapshotLoaded | Ready=true | Success or Muted | Render N% with appropriate icon |
| Error | SnapshotError | — | Error | Stay errored |

---

## Algorithms

### Algorithm: Frame Rebuild Loop

**Purpose:** Rebuild element tree, mount/reuse instances, sweep, render, present.

**Inputs:**
- rootBuilder: func() dsl.Element — element tree builder
- scope: *Scope — instance cache
- driver: platform.Driver — for measurer, present
- measurerCache: bounded measurement cache

**Outputs:**
- frame: Frame — draw ops + hit regions
- snapshot: automation snapshot
- metrics: frame timing counters

**Steps:**
1. Call `rootBuilder()` to produce element tree
2. Traverse element tree depth-first; for each element with InstanceKey:
   a. Call `scope.GetOrCreate(key, token, props)`
   b. If new instance created, call DidMount
   c. If mount error, rollback already-mounted siblings in reverse order, halt
3. Collect active keys from traversal
4. Call `scope.Sweep(activeKeys, unmountFn)` to remove stale instances
5. For each active mounted instance, call `Render(ctx, state)` to produce RenderTree
6. Assemble root RenderTree from component render outputs
7. Call `layout.Compute(renderTree, driver.Measurer())` producing LayoutResult
8. Call `render.BuildDrawOps(layoutResult)` producing Frame
9. If frame count changed from last: update focus (handle disappeared targets)
10. Call `driver.Present(ctx, window, frame)`
11. Build automation snapshot
12. Record metrics (framesRendered, layoutDuration, renderDuration, presentDuration)

**Failure Cases:**
- rootBuilder error: keep last good tree, return error, halt updates
- Render() error with HasRenderError: use fallback render for that component
- Render() error without HasRenderError: keep last good frame, component in error state
- layout.Compute error: keep last good frame, log error
- driver.Present error: log error, continue

### Algorithm: Event Dispatch (Click/Scroll — Bubbling)

**Purpose:** Map input coordinates to hit region, dispatch event with bubbling.

**Inputs:**
- x, y: int — input coordinates
- kind: EventKind — Click or Scroll
- layoutResult: LayoutResult — current frame hit regions

**Outputs:**
- handled: bool

**Steps:**
1. Iterate hit regions in reverse z-order (topmost first)
2. Find first hit region containing (x, y)
3. Extract InstanceKey and ActionID from hit region
4. Resolve component instance from scope by InstanceKey
5. If target node has FocusID and kind is Click: focus target before dispatch
6. Resolve action namespace from ActionID; validate against EventKind
7. Build Event{Kind, Target:{InstanceKey, ActionID}, Current:{InstanceKey}}
8. Dispatch to target component's OnEvent
9. If stop==true or parent is nil: return
10. Walk up to parent instance; set Event.Current to parent
11. Dispatch to parent's OnEvent
12. Repeat from step 9

**Failure Cases:**
- No hit region at (x, y) and click: if focused dirty input, emit EventChange + blur; else no-op
- ActionID namespace mismatch: dev/test error; prod ignore + log
- No OnEvent handler: skip, continue bubble

### Algorithm: Event Dispatch (Direct — Input/Submit/Paste/Key)

**Purpose:** Route direct events to focused component only.

**Inputs:**
- event: platform InputEvent — key, paste, or submit event
- focusedTarget: FocusTarget — current framework focus state

**Outputs:**
- handled: bool

**Steps:**
1. If focusedTarget is empty: no-op, return false
2. Resolve focused component instance from scope
3. Build Event with Target matching focused target
4. Dispatch to focused component's OnEvent
5. Do NOT bubble

**Failure Cases:**
- Focused component not found (stale focus): clear focus, no-op
- Focused component has no OnEvent: no-op

### Algorithm: Input Keyboard Processing

**Purpose:** Process keyboard events for focused KindInput, emit appropriate framework events.

**Inputs:**
- inputSnapshot: InputFrameSnapshot — cached focused input state
- keyEvent: KeyEvent — platform key event
- clipboard: Clipboard — clipboard service

**Outputs:**
- state: input.State — updated input state
- events emitted: list of framework events

**Steps:**
1. Emit KeyDown event to focused component
2. Apply built-in shortcuts:
   - Enter: emit EventSubmit (single-line only)
   - Escape: if dirty, emit EventChange; then blur
   - Backspace: delete previous rune or selection; emit EventInput
   - Delete: delete next rune or selection; emit EventInput
   - Left: move cursor -1 rune; if Shift, extend selection; emit EventInput if no Shift
   - Right: move cursor +1 rune; if Shift, extend selection; emit EventInput if no Shift
   - Home: move cursor to 0; if not Shift, clear selection
   - End: move cursor to end; if not Shift, clear selection
   - Shift+Left/Right: extend selection; emit EventInput
   - Ctrl+A: select all; emit EventInput
   - Ctrl+C: copy selection to clipboard; no EventInput
   - Ctrl+V: paste from clipboard, filter, replace selection; emit EventPaste, then EventInput
   - Printable text: insert at cursor, filter by type; emit EventInput
3. On release: emit KeyUp event

**Failure Cases:**
- Disabled input: all input events ignored
- ReadOnly: caret movement and selection allowed; value mutation ignored
- Number type filter: only allow 0-9, -, .

### Algorithm: Bar Monitor Selection

**Purpose:** Select monitor for bar placement with fallback rules.

**Inputs:**
- monitors: []Monitor — all available monitors
- selectedMonitorID: string — requested monitor (empty = auto)

**Outputs:**
- monitor: Monitor — selected monitor
- err: error — if no monitors available

**Steps:**
1. If monitors list is empty: return error "no monitors available"
2. If selectedMonitorID is not empty:
   a. Find monitor with matching ID
   b. If found: return that monitor
   c. If not found: log warning, fall through to default
3. Find monitor with Primary == true
4. If found: return primary monitor
5. If no primary: return first monitor in list

**Failure Cases:**
- Empty monitors list: error, startup fails
- Selected monitor ID not found: warn, fall back to primary/first

### Algorithm: Volume Scroll Accumulation

**Purpose:** Coalesce multiple scroll events before issuing a single Change call.

**Inputs:**
- deltas: []float64 — accumulated scroll deltas
- step: float64 — percent per scroll unit (default 5)

**Outputs:**
- delta: float64 — single delta to send to service

**Steps:**
1. Initialize accumulated = 0
2. On each scroll event: accumulated -= DeltaY * step // negative DeltaY is scroll up
3. Debounce/batch: after 150ms quiet period (no new scroll events) OR when accumulated absolute value reaches ±10 threshold, send accumulated to service
4. Reset accumulated to 0

**Failure Cases:**
- Step <= 0: use default 5

**Acceptance Criteria:**
- Single scroll event with DeltaY=-1, Step=5: accumulated = +5; after 150ms with no further events, one Change(+5) call
- Three rapid scroll events totaling +15: one Change(+15) call after 150ms quiet
- Multiple scroll events reach ±10 threshold before 150ms: Change call fires immediately, timer resets

---

## Requirements

### REQ-COMP-001: Typed Component Instance Identity

**Level:** MUST

**Statement:** Component instances MUST be identified by InstanceKey, not by component type name. InstanceKey is framework identity and MUST NOT be derived from component business props.

**Rationale:** Separates identity from type allows multiple instances of the same component type to coexist independently.

**Acceptance Criteria:**
- Two DSL elements with different keys but same TypeToken produce independent component instances
- Changing a component's props without changing its key reuses the same instance

**Dependencies:**
- Data Contract: InstanceKey
- Interface Contract: Scope

### REQ-COMP-002: Instance Key Resolution

**Level:** MUST

**Statement:** InstanceKey resolution MUST use an explicit key parameter on the DSL node when available. For static fixed trees, a fallback static path key is acceptable. Repeated or dynamic list components MUST use explicit keys.

**Rationale:** Explicit keys prevent identity confusion in dynamic lists. Path keys are acceptable for static trees where order never changes.

**Acceptance Criteria:**
- Explicit key parameter always takes precedence
- Static path fallback key is deterministic and unique within the tree
- Missing explicit key on a dynamic list component produces a dev/test error

**Dependencies:**
- Interface Contract: DSL Component

### REQ-COMP-003: Typed Props at DSL Boundary

**Level:** MUST

**Statement:** Component props at the DSL boundary MUST be compile-time typed using concrete P structs. DSL MUST store props as PropsBox (type-erased internally). Call sites MUST pass a concrete props struct, never `any` or `map[string]any`.

**Rationale:** Compile-time type safety catches prop errors at build time. Type-erasure inside the runtime isolates the complexity.

**Acceptance Criteria:**
- Calling `Component[P](key, token, props)` with wrong P type is a compile error
- Runtime validates `props.Type() == token.PropsType()` and returns error on mismatch

**Dependencies:**
- Data Contract: PropsBox
- Interface Contract: TypeToken

### REQ-COMP-004: Props Immutability

**Level:** MUST

**Statement:** Props MUST be immutable per InstanceKey. Same key with different props fingerprint MUST produce an error in all environments. If props must change, the component MUST be remounted via a new key.

**Rationale:** Immutable props eliminate an entire class of reconciliation bugs. Forcing remount on props change makes the behavior explicit.

**Acceptance Criteria:**
- BoxProps deep-freezes props (copies slices/maps)
- Fingerprint is computed once and reused
- GetOrCreate with different fingerprint returns error

**Dependencies:**
- Data Contract: PropsBox
- Interface Contract: Scope

### REQ-COMP-005: Props Size Budget

**Level:** MUST

**Statement:** Props MUST be small "config objects". Large data MUST be passed via ID and loaded through state/host. The props size budget is 1024 bytes. Dev/test environments MUST enforce this budget (error on exceed). Prod MUST log a warning and still freeze.

**Rationale:** Large props bloat the element tree, slow fingerprinting, and violate the "small config" intent. 1024 bytes covers typical config struct sizes without allowing bulk data in props.

**Acceptance Criteria:**
- Dev/test: BoxProps with serialized props exceeding 1024 bytes returns error
- Prod: BoxProps with serialized props exceeding 1024 bytes logs warning, succeeds
- Config structs within 1024 bytes (e.g., VolumeIcons with 4 paths, DateTime props) pass budget check

**Dependencies:**
- Data Contract: PropsBox

### REQ-COMP-006: SetState Pure Value Transform

**Level:** MUST

**Statement:** SetState MUST accept a pure value transform function `func(prev T) T`. Reference fields (map, slice, shared pointer) MUST use copy-on-write in the updater. Update ordering MUST be preserved; render requests MUST be coalesced.

**Rationale:** Pure transforms make state changes predictable and testable. Copy-on-write prevents shared mutable state bugs. Coalescing prevents render storms.

**Acceptance Criteria:**
- Multiple SetState calls in sequence produce correct final state
- At most one pending render request exists at any time
- SetState with copy-on-write map operations does not mutate shared state

**Dependencies:**
- Interface Contract: Component Helper

### REQ-COMP-007: SetState After Unmount

**Level:** MUST

**Statement:** SetState called after instance is marked unmounted MUST return an error and MUST NOT mutate state.

**Rationale:** State changes after unmount indicate a lifecycle bug. Rejecting them prevents stale state and goroutine leaks.

**Acceptance Criteria:**
- SetState call after WillUnmount returns non-nil error
- State value remains unchanged

**Dependencies:**
- State Machine: Component Instance Lifecycle

### REQ-COMP-008: Worker Tracking

**Level:** MUST

**Statement:** Component authors MUST NOT manage waitgroups directly. The base component MUST provide `Go(ctx, fn)` which registers a worker goroutine. The runtime MUST track all workers and wait for completion at unmount.

**Rationale:** Centralized worker tracking prevents goroutine leaks and simplifies component code.

**Acceptance Criteria:**
- Workers launched via Go are tracked
- Unmount waits for all workers to complete (context cancelled first)
- Unmount does not deadlock if workers are blocked on cancelled context

**Dependencies:**
- Interface Contract: Component Helper
- State Machine: Component Instance Lifecycle

### REQ-COMP-009: Mount Failure Rollback

**Level:** MUST

**Statement:** Mount MUST be transactional depth-first. On first mount error, the runtime MUST rollback already-mounted sibling nodes in reverse order.

**Rationale:** Partial mount states create inconsistent trees and leak resources. Transactional mount ensures the tree is either fully mounted or rolled back.

**Acceptance Criteria:**
- If sibling C fails mount after A and B succeeded, A and B are unmounted in reverse order (B, then A)
- DidMount returning error triggers rollback

**Dependencies:**
- State Machine: Component Instance Lifecycle
- Interface Contract: HasDidMount

### REQ-COMP-010: Unmount Ordering

**Level:** MUST

**Statement:** Unmount MUST execute in this order: (1) mark instance unmounted, (2) cancel context, (3) call WillUnmount, (4) wait for workers. This order MUST NOT deadlock.

**Rationale:** This ordering ensures SetState is rejected (step 1), workers see cancellation (step 2), cleanup runs (step 3), and workers drain (step 4).

**Acceptance Criteria:**
- SetState after step 1 returns error
- Blocking I/O in workers is unblocked by context cancellation in step 2
- WillUnmount in step 3 runs before workers are waited
- No goroutine leak after step 4 completes

**Dependencies:**
- State Machine: Component Instance Lifecycle

### REQ-COMP-011: Lifecycle Hook Optionality

**Level:** MUST

**Statement:** Lifecycle hooks (DidMount, WillUnmount, OnEvent, HasRenderError) MUST be optional. Components implement them via marker interfaces (type assertions). Missing hooks MUST be silently skipped.

**Rationale:** Optional hooks reduce boilerplate for simple components while allowing complex components to opt in.

**Acceptance Criteria:**
- Component without DidMount mounts successfully
- Component without WillUnmount unmounts successfully
- Component without OnEvent ignores events

**Dependencies:**
- Interface Contracts: HasDidMount, HasWillUnmount, HasOnEvent, HasRenderError

### REQ-COMP-012: Host Subscribe Lifecycle Safety

**Level:** MUST

**Statement:** Host.Subscribe MUST detach listeners when the provided context is cancelled. Unmount cancel MUST trigger detach. There MUST be no leaked channels.

**Rationale:** Subscription leaks cause goroutine leaks and memory growth. Context-driven detach is the standard Go pattern.

**Acceptance Criteria:**
- Subscribe channel closes when ctx is cancelled
- Repeated Subscribe calls produce independent channels
- Unmount of a subscribing component does not leave orphaned channels

**Dependencies:**
- Interface Contract: Host

### REQ-COMP-013: Element Tree vs Render Tree Separation

**Level:** MUST

**Statement:** There MUST be two distinct trees: (1) Element tree built by DSL, driving lifecycle/mount/unmount with InstanceKey, tokens, and props; (2) Render tree (IR) produced by each component's Render(), driving layout/draw/hit-test. Render nodes MUST have no identity across frames. Component nesting MUST happen in the element tree only.

**Rationale:** Separation allows the render tree to remain pure data while the element tree handles identity and lifecycle. This keeps rendering deterministic and testable.

**Acceptance Criteria:**
- Render node structs have no component instance references
- A component's Render() may produce Children render nodes; those are NOT component instances
- Rebuilding the element tree with different component composition produces a different render tree, not patching individual render nodes

**Dependencies:**
- Data Contracts: RenderTree, InstanceKey

### REQ-RENDER-001: Pure Render Function

**Level:** MUST

**Statement:** Render(ctx, state) MUST be pure and deterministic. It MUST NOT read OS state, time, random, or global variables. Same (state, props, input) MUST produce identical RenderTree.

**Rationale:** Purity enables deterministic testing, snapshot comparison, and headless rendering without platform dependencies.

**Acceptance Criteria:**
- Calling Render() with same state twice produces identical RenderTree
- Calling Render() in headless test without OS produces same output as with OS
- Dev/test: assertion that Render() is deterministic (byte-for-byte RenderTree comparison)

**Dependencies:**
- Data Contract: RenderTree

### REQ-RENDER-002: Render Tree No Closures

**Level:** MUST

**Statement:** Render output MUST contain no closures. All event targets MUST use ActionID strings. Render tree nodes MUST be pure data structs.

**Rationale:** Closures prevent snapshot comparison, serialization, and deterministic testing.

**Acceptance Criteria:**
- ActionID fields on RenderNode contain only strings, no function values
- Deep-equal comparison of two RenderTrees is possible

**Dependencies:**
- Data Contract: RenderTree
- Interface Contract: ActionID

### REQ-RENDER-003: Headless Layout

**Level:** MUST

**Statement:** Layout MUST be computed by a headless package consuming RenderTree and an injected Measurer. It MUST produce deterministic positioning and a pure-data HitIndex. It MUST NOT hardcode text metrics.

**Rationale:** Headless layout is testable without a display server. Injected Measurer allows faking text metrics.

**Acceptance Criteria:**
- layout.Compute(tree, fakeMeasurer) produces deterministic LayoutResult
- Changing Measurer produces different but still deterministic results
- HitIndex contains hit regions for all clickable/scrollable/focusable nodes

**Dependencies:**
- Data Contract: LayoutResult
- Interface Contract: Measurer

### REQ-RENDER-004: Headless Draw Operations

**Level:** MUST

**Statement:** Rendering MUST produce a closed set of draw operations (DrawOp). The renderer MUST be headless and backend-agnostic. Same LayoutResult MUST produce identical Frame.

**Rationale:** Closed-set draw ops can be verified by test assertions. Backend-agnostic renderer can target any platform.

**Acceptance Criteria:**
- render.BuildDrawOps(layoutResult) produces deterministic []DrawOp
- DrawOp set is closed (no dynamic op types)
- Frame output is identical for same input

**Dependencies:**
- Data Contract: Frame

### REQ-RENDER-005: Draw Operation Kinds

**Level:** MUST

**Statement:** The draw operation set MUST include at minimum: OpDrawText, OpDrawRect, OpClipRect, OpDrawCaret, OpDrawImage.

**Rationale:** This covers text rendering, rectangles (backgrounds/borders), clipping, input caret, and image rendering for Phase 1 apps.

**Acceptance Criteria:**
- OpDrawText produces visible text from RenderNode.Text
- OpDrawRect produces a filled rectangle from RenderNode.Style.Bg or BorderColor
- OpDrawCaret produces a blinking cursor at the caret position for focused input
- OpDrawImage produces an image from ImageSrc at the render node rect

**Dependencies:**
- Data Contract: Frame

### REQ-RENDER-006: Measurement Cache

**Level:** MUST

**Statement:** Layout MUST own a bounded, per-runtime measurement cache using LRU eviction with a maximum of 1000 entries. Cache key MUST include (measurerID, kind, content, styleFingerprint). The cache MUST NOT be global.

**Rationale:** Text measurement is expensive. LRU eviction is predictable and standard. Per-runtime avoids cross-test contamination. 1000 entries covers typical UI trees without excessive memory.

**Acceptance Criteria:**
- Repeated measurement of same text returns cached result
- Changing MeasurerID invalidates cache entries
- When cache exceeds 1000 entries, least-recently-used entry is evicted first
- Cache hit and miss counters are observable for debugging
- Two separate layout engines do not share cache

**Dependencies:**
- Interface Contract: Measurer

### REQ-EVENT-001: ActionID Namespace Validation

**Level:** MUST

**Statement:** ActionID namespace MUST match the trigger field it is assigned to. OnClick requires "click/...", OnScroll requires "scroll/...", OnChange requires "change/...", OnInput requires "input/...", OnSubmit requires "submit/...", OnPaste requires "paste/...", OnKeyDown/OnKeyUp require "key/...", FocusID requires "focus/...".

**Rationale:** Mismatched namespaces produce silent bugs where events never reach their target.

**Acceptance Criteria:**
- Dev/test: assigning "scroll/..." to OnClick produces error
- Dev/test: assigning "click/..." to FocusID produces error

**Dependencies:**
- Interface Contract: ActionID
- Data Contract: RenderNode

### REQ-EVENT-002: ActionID Collision Detection

**Level:** MUST

**Statement:** Within a single component instance per frame, ActionID collisions on the same trigger field MUST be detected as errors in dev/test environments. The detection MUST return an error from layout validation; test MUST fail with a clear message identifying the colliding ActionID and trigger field.

**Rationale:** Duplicate action IDs produce ambiguous event routing. Catching at dev time prevents runtime confusion. Returning an error from layout validation (not panic) allows the test harness to report all validation failures rather than aborting on the first one.

**Acceptance Criteria:**
- Two child nodes with same OnClick ActionID => layout validation returns error; test fails with message containing the ActionID string
- Two different trigger fields (OnClick vs OnScroll) with same ActionID are NOT collisions (different triggers)
- Prod: collision detection is skipped; no error, no log

**Dependencies:**
- Interface Contract: ActionID

### REQ-EVENT-003: Event Bubbling (Click/Scroll)

**Level:** MUST

**Statement:** Click and Scroll events MUST bubble from deepest target up through component instance parents. Bubbling stops when a handler returns stop==true. Other event kinds MUST NOT bubble.

**Rationale:** Bubbling allows parent components to handle events from children. Limiting bubbling to Click/Scroll keeps other events direct and predictable.

**Acceptance Criteria:**
- Click on deepest nested node dispatches to deepest first, then parent, then root
- Handler returning stop==true prevents parent from receiving event
- Input, Submit, Paste, KeyDown, KeyUp, Change events do not bubble

**Dependencies:**
- Algorithm: Event Dispatch (Bubbling)
- Interface Contract: HasOnEvent

### REQ-EVENT-004: Direct Event Routing (Change/FocusChange)

**Level:** MUST

**Statement:** Change events MUST route only to the focused target (no bubbling). FocusChange events MUST be direct notification to the owning component instance.

**Rationale:** Change and FocusChange are semantically about the specific focused component, not about parent components in the tree.

**Acceptance Criteria:**
- Change event dispatched only to the focused InstanceKey
- FocusChange dispatched only to the instance whose focus state changed

**Dependencies:**
- State Machine: Input Focus

### REQ-EVENT-005: Controlled Input Events Direct Only

**Level:** MUST

**Statement:** Input, Submit, Paste, KeyDown, and KeyUp events MUST be direct only (no bubbling). They MUST route to the component instance that rendered the KindInput node.

**Rationale:** Controlled input is semantically owned by one component. Bubbling would create ambiguous ownership.

**Acceptance Criteria:**
- Input event routes only to focused KindInput owner
- KeyDown event never reaches parent of input owner

**Dependencies:**
- Algorithm: Event Dispatch (Direct)
- Data Contract: InputMeta

### REQ-FOCUS-001: Framework Owns Focus

**Level:** MUST

**Statement:** Focus state MUST be owned by the framework and exposed via snapshot (GetFocused). Components declare focusable nodes via FocusID in render output.

**Rationale:** Centralized focus prevents components from fighting over focus state and enables framework-level focus restoration/loss handling.

**Acceptance Criteria:**
- GetFocused() returns the currently focused (InstanceKey, FocusID) or empty
- Two components cannot simultaneously hold focus
- Click on a node with FocusID sets framework focus to that target

**Dependencies:**
- State Machine: Input Focus

### REQ-FOCUS-002: Click-to-Focus

**Level:** MUST

**Statement:** Click on a focusable node (with FocusID) MUST focus it before dispatching the click event. Click on a non-focusable node MUST blur.

**Rationale:** Focus-before-click ensures event handlers see the correct focus state. Blur on non-focusable click follows standard UI behavior.

**Acceptance Criteria:**
- Click on focusable node: FocusChange(true) dispatched before Click event
- Click on non-focusable node when something was focused: FocusChange(false) dispatched

**Dependencies:**
- State Machine: Input Focus

### REQ-FOCUS-003: Auto-Blur on Target Disappearance

**Level:** MUST

**Statement:** If the focused target disappears (node removed from render tree, or becomes non-visible), the framework MUST auto-blur and notify via FocusChange(false).

**Rationale:** Stale focus targets cause crashes and incorrect event routing.

**Acceptance Criteria:**
- After frame rebuild where focused node is removed: focus cleared, FocusChange(false) dispatched
- If the disappeared target was a dirty input: EventChange dispatched before FocusChange(false)

**Dependencies:**
- State Machine: Input Focus

### REQ-FOCUS-004: Input Focus Commit Guard

**Level:** MUST

**Statement:** The framework MUST maintain a transient commit guard so the same focused target does not emit duplicate EventChange until a new render supplies Dirty=true after mutation.

**Rationale:** Prevents spurious change events from repeated blur checks.

**Acceptance Criteria:**
- Blur on non-dirty input: no EventChange
- Mutation sets Dirty=true; blur emits EventChange once
- After EventChange emitted, no duplicate until next Dirty=true

**Dependencies:**
- State Machine: Input Focus
- Data Contract: State (input.State)

### REQ-INPUT-001: Controlled Input Ownership

**Level:** MUST

**Statement:** The app/component MUST own input state. Render(ctx, state) MUST stay pure. Input state MUST NOT be mutated by the renderer or framework; it is only mutated through toolkit/input pure functions.

**Rationale:** Controlled input lets the component author maintain a single source of truth. Purity keeps rendering deterministic.

**Acceptance Criteria:**
- Input state lives in component State struct
- Render() reads input state to populate InputMeta; does not write
- Mutations go through ApplyEvent, ApplyKey, ApplyText, ApplyPaste

**Dependencies:**
- Data Contract: State (input.State)
- Algorithm: Input Keyboard Processing

### REQ-INPUT-002: Rune Index Semantics

**Level:** MUST

**Statement:** All cursor, selection anchor, view start, and selection range indices MUST be rune indices, not byte offsets. Combining Unicode character sequences (grapheme clusters) MUST each count as one column. Cursor movement MUST step by grapheme cluster, not by individual combining rune.

**Rationale:** Rune indices are display-column-stable regardless of multi-byte UTF-8 encoding. Byte offsets require constant recalculation. Grapheme cluster semantics prevent cursor landing mid-character between a base and its combining marks.

**Acceptance Criteria:**
- Insert at cursor works correctly for multi-byte Unicode runes
- Left/Right moves by one rune not one byte
- Selection range is [startRune, endRune]
- Emoji with combining sequence (e.g., family emoji ZWJ sequence): single column, cursor skips entire cluster
- Letter + combining accent (e.g., 'é' as 'e' + combining acute): single column, cursor treats as one unit

**Dependencies:**
- Data Contract: State (input.State)

### REQ-INPUT-003: Disabled Input

**Level:** MUST

**Statement:** Disabled inputs MUST NOT be focusable and MUST NOT accept value mutations. Click on disabled input MUST NOT set focus or place caret.

**Rationale:** Disabled state must prevent all interaction, not just mutation.

**Acceptance Criteria:**
- Click on disabled input: no focus change
- Key events on disabled input: ignored
- Disabled input: caret not drawn

**Dependencies:**
- Data Contract: InputMeta

### REQ-INPUT-004: ReadOnly Input

**Level:** MUST

**Statement:** ReadOnly inputs MUST be focusable and MUST allow caret movement and selection, but MUST NOT allow value mutation.

**Rationale:** ReadOnly allows text viewing and selection (for copy) without modification.

**Acceptance Criteria:**
- Click on ReadOnly input: focus set, caret visible
- Left/Right keys move caret
- Typing printable characters: ignored, no EventInput
- Ctrl+C on selection: copies to clipboard

**Dependencies:**
- Data Contract: InputMeta
- Algorithm: Input Keyboard Processing

### REQ-INPUT-005: Number Type Filtering

**Level:** MUST

**Statement:** Input type "number" MUST filter inserted and pasted runes to only allow '0'-'9', '-', '.'. No numeric grammar validation is performed. Filtering is permissive.

**Rationale:** Input-level filtering prevents obviously wrong characters. Full grammar validation is the component's responsibility.

**Acceptance Criteria:**
- Typing 'a' into number input: no character inserted, no EventInput
- Typing '5' into number input: character inserted
- Pasting "abc123" into number input: only "123" inserted

**Dependencies:**
- Algorithm: Input Keyboard Processing

### REQ-INPUT-006: Keyboard Processing Order

**Level:** MUST

**Statement:** For focused KindInput, keyboard processing MUST follow this order: KeyDown event, built-in edit/command, Input/Submit/Paste/Change event(s), KeyUp event on release.

**Rationale:** KeyDown before edit allows components to observe raw key presses. Edit before Input allows framework to apply built-in transformations. KeyUp after Input reflects the standard UI event sequence.

**Acceptance Criteria:**
- KeyDown handler sees the event before value is modified
- Built-in backspace runs before EventInput is emitted with updated value
- KeyUp fires on key release regardless of whether Input was emitted

**Dependencies:**
- Algorithm: Input Keyboard Processing

### REQ-INPUT-007: Caret Blink

**Level:** MUST

**Statement:** Caret blink MUST be framework-owned visual state, not component state and not time read in Render(). Blink MUST toggle on a configurable interval, defaulting to 530ms. Tests MUST be able to freeze blink with a ForcedVisible override.

**Rationale:** Time-based visual behavior must not leak into pure component render functions. Framework ownership enables deterministic testing. 530ms matches common terminal and text-editor defaults.

**Acceptance Criteria:**
- Default blink interval is 530ms (caret visible for 530ms, hidden for 530ms)
- Custom CaretBlinkConfig.Interval overrides the default
- Focused input with blink enabled: caret draws in visible phase, hides in hidden phase
- Unfocused input: caret never drawn
- Test with ForcedVisible=true: caret always drawn regardless of blink phase
- Test with ForcedVisible=false: caret never drawn regardless of blink phase

**Dependencies:**
- State Machine: Caret Blink

### REQ-INPUT-008: Input Rendering

**Level:** MUST

**Statement:** KindInput rendering MUST be renderer-native. It MUST produce: background rect, border rect, placeholder/value text, selection highlight rect, selected text, and caret via OpDrawCaret. Selection MUST NOT be encoded as child text nodes.

**Rationale:** Renderer-native input rendering uses the graphic primitives directly for correct z-ordering, clipping, and selection rendering. Child text nodes cannot handle overlapping selection highlights.

**Acceptance Criteria:**
- Focused input with value: background, border, value text, caret drawn
- Focused input with selection: background, border, value text, selection highlight rect, selected text, caret drawn
- Unfocused input with empty value and placeholder: background, border, placeholder text drawn (faint)
- Selection highlight rect appears behind selected text characters

**Dependencies:**
- Data Contract: InputMeta
- Data Contract: Frame (DrawOp)

### REQ-INPUT-009: Input Placeholder

**Level:** MUST

**Statement:** If value is empty and input is unfocused, placeholder text MUST be drawn. If value is empty and input is focused, placeholder MUST be drawn faintly and caret MUST be drawn at position 0. Placeholder MUST never be copied, selected, submitted, or emitted as value.

**Rationale:** Placeholder hints help users understand input purpose. Faint placeholder while focused helps user know what they're typing into. Placeholder is not data.

**Acceptance Criteria:**
- Empty+unfocused: placeholder drawn in placeholder color
- Empty+focused: placeholder drawn faintly, caret at 0
- Typing text: placeholder disappears
- Selecting placeholder text: no selection possible (value is empty)
- Ctrl+C with empty focused input: copies empty string, not placeholder

**Dependencies:**
- Data Contract: InputMeta

### REQ-INPUT-010: Input Viewport

**Level:** MUST

**Statement:** Input text MUST be clipped to viewport columns derived from the laid-out content width. Column width MUST be derived from the average character width reported by font metrics. Fixed-width fonts are preferred for v3 input rendering. The viewport MUST keep the cursor visible. Cursor movement beyond viewport edges MUST scroll the viewport.

**Rationale:** Single-line inputs have limited visible space. Viewport scrolling ensures the cursor is always visible. Average character width from font metrics provides a reasonable column estimate for variable-width fonts; fixed-width fonts make columns exact.

**Acceptance Criteria:**
- Columns = max(1, contentWidthPx / averageCharWidthPx) from measurer metrics
- Cursor at rune index beyond visible columns: ViewStart adjusts to show cursor
- Resize-only viewport clamp: does not emit EventInput
- VisibleWindow() returns the visible text slice, caret column, and selection range

**Dependencies:**
- Data Contract: State (input.State)

### REQ-INPUT-011: Blur Commit on Dirty Input

**Level:** MUST

**Statement:** Click outside a focused dirty input MUST emit EventChange before FocusChange(false). Focused dirty input disappearing after a frame MUST emit EventChange and FocusChange(false) post-frame, before the next frame's render.

**Rationale:** Blurring a modified input without committing the change loses user data. Post-frame commit handles the case where the input is removed from the tree.

**Acceptance Criteria:**
- Click outside dirty input: EventChange emitted, FocusChange(false) emitted
- Dirty input removed from tree: EventChange + FocusChange(false) dispatched after frame presentation
- Non-dirty input blur: no EventChange, only FocusChange(false)

**Dependencies:**
- State Machine: Input Focus
- Algorithm: Frame Rebuild Loop

### REQ-SCOPE-001: Scope Instance Cache

**Level:** MUST

**Statement:** Scope MUST maintain a key-to-instance mapping. GetOrCreate MUST reuse existing instances when (key, token, propsFingerprint) match. Sweep MUST evict instances whose keys are not in the active set, calling unmountFn for each removed instance.

**Rationale:** Instance reuse preserves component state across frame rebuilds. Sweep cleans up stale instances from removed tree branches.

**Acceptance Criteria:**
- Instance created on first GetOrCreate(key)
- Same key + same token + same fingerprint: same instance returned
- Sweep calls unmountFn exactly once per removed key

**Dependencies:**
- Interface Contract: Scope

### REQ-SCOPE-002: Sweep Implements Full Cleanup

**Level:** MUST

**Statement:** Sweep MUST call unmountFn for every key not in the active set. Sweep MUST complete all unmounts before returning. Unmount order is unspecified but all MUST complete.

**Rationale:** Complete cleanup prevents resource leaks from removed branches.

**Acceptance Criteria:**
- After rebuilding tree without a previously-present key: that key's instance is unmounted
- unmountFn is called exactly once per removed instance
- All unmounts complete even if one unmountFn panics (recover + continue)

**Dependencies:**
- Interface Contract: Scope
- State Machine: Component Instance Lifecycle

### REQ-APP-001: Root Builder

**Level:** MUST

**Statement:** App.SetRootBuilder MUST accept a function that returns the root DSL element. Each frame, the root builder is called, the element tree is traversed, and instances are mounted/reused/swept. On builder error, the last good tree MUST be preserved and updates halted.

**Rationale:** Calling the builder fresh each frame enables a functional, immutable approach to tree construction.

**Acceptance Criteria:**
- Root builder returns same tree: no remounts, same instances reused
- Root builder returns different tree: new instances mounted, old ones swept
- Root builder returns error: last good frame preserved, error returned
- Component Render() returns nil RenderTree: treated as empty render output producing no visible nodes; component remains mounted and participates in subsequent frames

**Dependencies:**
- Interface Contract: App.SetRootBuilder

### REQ-APP-002: Render Pipeline Order

**Level:** MUST

**Statement:** Pipeline per frame MUST execute in order: (1) Rebuild element tree and mount/sweep, (2) Render each component to produce RenderTree, (3) Layout compute, (4) Render build draw ops, (5) Present through driver.

**Rationale:** Fixed pipeline order ensures layout always sees the latest render output, and presentation always sees the latest layout.

**Acceptance Criteria:**
- Layout result reflects the current frame's render tree
- Present draws the current frame's draw ops
- Metrics record durations for each stage separately

**Dependencies:**
- Algorithm: Frame Rebuild Loop

### REQ-APP-003: Backpressure

**Level:** MUST

**Statement:** The framework MUST allow at most one pending render request. Multiple SetState calls within the same frame cycle MUST coalesce into a single render. High-frequency SetState calls MUST not overwhelm the render loop.

**Rationale:** Backpressure prevents render storms and keeps frame rate bounded.

**Acceptance Criteria:**
- 100 SetState calls in rapid succession: at most 1 pending render request
- During slow Present: additional SetState calls are coalesced, not queued
- Metrics counter renderRequestsDropped increments when coalescing drops a request

**Dependencies:**
- Algorithm: Frame Rebuild Loop
- Interface Contract: Component Helper

### REQ-METRICS-001: Frame Metrics

**Level:** MUST

**Statement:** The framework MUST expose counters: setStateCalls, renderRequestsDropped, framesRendered, layoutDuration, renderDuration, presentDuration.

**Rationale:** Metrics are required for performance debugging and testing of backpressure behavior.

**Acceptance Criteria:**
- framesRendered increments after each successful Present
- layoutDuration records time spent in layout.Compute
- renderDuration records time spent in render.BuildDrawOps
- presentDuration records time spent in driver.Present

**Dependencies:**
- Algorithm: Frame Rebuild Loop

### REQ-LOG-001: Logging Levels

**Level:** MUST

**Statement:** Debug-level logs MUST include lifecycle hooks, SetState, render traversal, and event dispatch with component key. Info-level MUST include summary metrics (frames/sec, mounts, drops, errors).

**Rationale:** Debug logs enable development debugging. Info logs provide operational visibility without overwhelming output.

**Acceptance Criteria:**
- Debug level: each SetState call logged with component key
- Debug level: each mount/unmount logged with InstanceKey
- Info level: summary printed at configurable interval with frame rate and error counts

**Dependencies:**
- Interface Contract: Component Helper

### REQ-BACKEND-001: Fake Driver for Testing

**Level:** MUST

**Statement:** All component lifecycle, layout, rendering, input, event, and automation tests MUST run through a fake platform driver with no OS dependencies. Fake driver MUST support event injection, frame capture, and state reset.

**Rationale:** Fake driver enables fast, deterministic, headless tests without X11 or any display server.

**Acceptance Criteria:**
- Fake driver Inject(w, event) enqueues input events
- Fake driver Poll(ctx, w) blocks and returns events in order
- Fake driver Present(ctx, w, frame) stores last frame and appends to history
- Fake driver Reset() clears all state for test isolation

**Dependencies:**
- Interface Contract: Fake Driver

### REQ-BACKEND-002: No X11 Types in Core

**Level:** MUST

**Statement:** toolkit/component, toolkit/layout, toolkit/render, and toolkit/framework MUST NOT import any X11 types or symbols. X11 implementation details MUST stay under toolkit/platform/x11. Monitor data MUST use generic platform.Monitor.

**Rationale:** Architecture must not block future Wayland or other backends. Core packages must remain platform-agnostic.

**Acceptance Criteria:**
- Import linter rule: core toolkit packages have no X11 imports
- Monitor struct used across framework boundary has no X11-specific fields
- Driver interface has no X11 types

**Dependencies:**
- Interface Contract: Platform Driver
- Data Contract: Monitor

### REQ-BAR-001: Volume Component Render States

**Level:** MUST

**Statement:** Volume component MUST support four render states: success (N% with icon matching volume level), muted (N% with muted icon, text red), pending (-- without icon, text red), error (ERR without icon, text red).

**Rationale:** These states match existing bar behavior and provide clear feedback for all service conditions.

**Acceptance Criteria:**
- Percent=50, Muted=false, Ready=true: renders "50%" with normal icon
- Percent=50, Muted=true, Ready=true: renders "50%" with muted icon, text red
- Ready=false, Err="": renders "--", no icon, text red
- Ready=false, Err="some error": renders "ERR", no icon, text red

**Dependencies:**
- State Machine: Volume Component
- Data Contract: VolumeSnapshot

### REQ-BAR-002: Volume Confirmed-Only Updates

**Level:** MUST

**Statement:** Volume UI MUST NOT change until the injected volume service confirms the new state via snapshot or event. Click and scroll actions MUST enqueue commands but MUST NOT optimistically update the display.

**Rationale:** Confirmed-only updates prevent the UI from showing a state that disagrees with the actual audio backend.

**Acceptance Criteria:**
- Click toggle: mute command enqueued; display unchanged until service event confirms new state
- Scroll change: volume delta enqueued; display unchanged until service event confirms new percent
- Service event with same state as before: display unchanged

**Dependencies:**
- State Machine: Volume Component
- Interface Contract: services.Volume

### REQ-BAR-003: Volume Icons

**Level:** MUST

**Statement:** Volume icon source MUST depend on volume percent and mute state. Muted state MUST use the muted icon. Non-muted state MUST use Low (0-33%), Medium (34-66%), or High (67-100%) icon based on percent.

**Rationale:** Different icons provide visual feedback for volume level and mute state.

**Acceptance Criteria:**
- Muted=true: muted icon regardless of percent
- Muted=false, percent 0-33: low icon
- Muted=false, percent 34-66: medium icon
- Muted=false, percent 67-100: high icon

**Dependencies:**
- Data Contract: VolumeSnapshot

### REQ-BAR-004: Volume Scroll Delta

**Level:** MUST

**Statement:** Scroll on the volume segment MUST compute delta as `-DeltaY * Step`. Step defaults to 5 when props Step <= 0. Multiple scroll events MUST be accumulated before a single Change call.

**Rationale:** Natural scroll direction: scroll up (negative DeltaY) increases volume. Accumulation prevents flooding the audio backend.

**Acceptance Criteria:**
- Scroll up with DeltaY=-1, Step=5: delta +5
- Scroll down with DeltaY=1, Step=5: delta -5
- Props Step=0: default 5 used
- Three scroll events: one Change call with accumulated delta

**Dependencies:**
- Algorithm: Volume Scroll Accumulation

### REQ-BAR-005: DateTime Component

**Level:** MUST

**Statement:** DateTime component MUST NOT call time.Now() in Render(). Time MUST come from injected Clock service. Initial update MUST load from clock in DidMount. Ticks MUST come from Clock.Every subscription.

**Rationale:** Purity of Render() is a core architecture constraint. Injected clock enables deterministic testing.

**Acceptance Criteria:**
- First frame shows time from fake clock, not real time
- Fake clock tick: next frame shows updated time
- props.Format empty: default format "Mon Jan 02 15:04:05 2006"
- props.TickInterval zero: default 1s
- DateTime render tree contains no action IDs (display-only)

**Dependencies:**
- Interface Contract: services.Clock

### REQ-BAR-006: Bar Service Host

**Level:** MUST

**Statement:** Bar components MUST access services via typed host assertion. services.Host MUST extend component.Host. Missing services.Host, missing Volume, or missing Clock MUST be a mount failure.

**Rationale:** Typed host assertion provides compile-time service discovery. Mount failure on missing services ensures immediate feedback during app initialization.

**Acceptance Criteria:**
- DidMount type-asserts host to services.Host
- Assertion fails: mount error, component not rendered
- services.Host.Volume() returns nil: mount error
- services.Host.Clock() returns nil: mount error

**Dependencies:**
- Interface Contract: Bar Services Host

### REQ-BAR-007: Bar Monitor Placement

**Level:** MUST

**Statement:** Bar placement MUST use selected monitor geometry. Default bar width MUST be selected monitor width. Bar height MUST be 30. Bar MUST be positioned at the bottom of the selected monitor. If selected monitor ID is missing from the monitor list, the bar MUST warn and fall back to primary.

**Rationale:** Explicit monitor selection with fallback matches user expectations for multi-monitor setups.

**Acceptance Criteria:**
- Selected monitor with ID "DP-1": bar placed at DP-1 bottom edge
- Selected monitor not found: warning logged, bar placed on primary
- No primary monitor: first monitor used
- Empty monitor list: startup fails

**Dependencies:**
- Algorithm: Bar Monitor Selection
- Data Contract: Monitor

### REQ-BAR-008: Bar Window Roles

**Level:** MUST

**Statement:** Counter app window MUST use WindowRoleNormal. Bar app window MUST use WindowRoleDock. X11 smoke test MUST assert window roles via explicit app config.

**Rationale:** Dock role triggers WM behavior differences (no decorations, reserved space). Normal role is standard window behavior.

**Acceptance Criteria:**
- Counter window created with WindowRoleNormal
- Bar window created with WindowRoleDock
- X11 smoke: _NET_WM_WINDOW_TYPE_DOCK set on bar window

**Dependencies:**
- Interface Contract: Platform Driver (WindowRole)

### REQ-COUNTER-001: Counter App Behavior

**Level:** MUST

**Statement:** Counter app MUST start at count 0. +1 button MUST increment count. -1 button MUST decrement count. Controlled input MUST mirror its value to a label. Layout MUST have two rows: count row (+1, label, -1) and input row (input, label).

**Rationale:** Minimal validation app exercising component lifecycle, events, input, and layout.

**Acceptance Criteria:**
- Initial render: count label shows "0", input and label empty
- Click +1: count label shows "1"
- Click -1: count label shows "0" (back)
- Focus input, type "abc": label shows "abc"
- Move caret left, type "X": label shows "abXc"
- Select all, paste "hi": label shows "hi"

**Dependencies:**
- All component lifecycle requirements
- All event requirements
- All input requirements

### REQ-AUTO-001: Automation Snapshot

**Level:** MUST

**Statement:** After each render, the runtime MUST build an immutable snapshot containing component state only (not render tree). Snapshot MUST expose GetState(id), GetAllState(), and GetFocused(). The render tree is excluded from the snapshot; visual assertions use DrawOps from captured frames.

**Rationale:** Automation needs deterministic reads of component state after each frame. The render tree is derived data — asserting on DrawOps gives the same coverage without exposing internal IR structure.

**Acceptance Criteria:**
- GetFocused() returns the correct focused target after a click-to-focus
- GetAllState() returns all component states keyed by InstanceKey
- Snapshot is immutable (reads don't change state)
- Snapshot does not expose render tree nodes

**Dependencies:**
- Algorithm: Frame Rebuild Loop

### REQ-AUTO-002: Automation Click

**Level:** MUST

**Statement:** Automation MUST support both semantic targeting (resolve {InstanceKey, ActionID} to a hit region then click via real event path) and coordinate targeting (ClickAt(x, y) escape hatch).

**Rationale:** Semantic targeting is maintainable. Coordinate targeting provides an escape hatch for complex scenarios.

**Acceptance Criteria:**
- Semantic click on "inc" action ID: count increments
- Coordinate click at (x, y) over +1 button: count increments

---

## Validation and Error Behavior

### Input Validation

| Input | Validation | Invalid Behavior |
|---|---|---|
| InstanceKey | Non-empty string | Error on empty key |
| TypeToken | Non-nil | Error on nil token |
| PropsBox | Non-nil, matches token | Error on nil or type mismatch |
| ActionID namespace | Must match trigger field | Dev/test error; prod ignore + rate-limited log |
| ActionID parts | Must match `[A-Za-z0-9._-]` | Error |
| ActionID collision | Unique per (InstanceKey, frame, trigger) | Dev/test error |
| Render tree | No closures, no component refs | Dev/test assertion failure |
| Props size | Under budget | Dev/test error; prod warn |
| Input value | Valid UTF-8 | Reject insertion, emit error |
| Number input chars | Only 0-9, -, . | Filter non-matching |

### State Transition Errors

| Error | Cause | Expected Behavior |
|---|---|---|
| SetState after unmount | Component code calls SetState during/after WillUnmount | Error returned, state unchanged |
| Mount failure | DidMount returns error | Rollback already-mounted siblings in reverse order |
| Render failure | Render() returns error | Use HasRenderError fallback if available; otherwise keep last good frame |
| Root builder error | Builder function returns error | Keep last good tree, halt updates, return error |
| Present failure | Driver.Present returns error | Log error, continue to next frame |
| Poll failure | Driver.Poll returns error | Log error, continue polling |

### External Failure Handling

| Failure | Behavior |
|---|---|
| Clipboard unavailable | Fall back to in-memory clipboard |
| Image load failure | Render alt text in red; component value/text unchanged |
| Volume service error | Render "ERR" without icon, text red |
| Clock tick error | Retain last known time text |
| Missing font | Log error, use fallback font |
| Window creation failure | App startup fails with error |
| Monitor discovery failure | Empty monitor list fails startup |

### Resource Cleanup

| Resource | Cleanup Trigger | Behavior |
|---|---|---|
| Worker goroutines | Unmount (context cancel) | Wait for all workers to exit |
| Host subscriptions | Context cancel | Detach listeners, close channels |
| Scope instances | Sweep | Call WillUnmount, remove from map |
| Measurement cache | Bounded eviction | Evict oldest entries |
| Platform windows | Driver.Close or CloseWindow | Release native resources |
| Tray sockets (future) | App shutdown | Close and clean up |

---

## Edge Cases

| Case | Expected Behavior | Related Requirement |
|---|---|---|
| Empty element tree (no components) | Render empty frame, no errors | REQ-APP-001 |
| Component with no children in render tree | Render tree contains only that component's output | REQ-COMP-013 |
| Same component type, different keys | Independent instances, separate state | REQ-COMP-001 |
| Same key, different TypeToken | Error from Scope.GetOrCreate | REQ-SCOPE-001 |
| Same key, same token, different props fingerprint | Error from Scope.GetOrCreate | REQ-COMP-004 |
| Component unmounted between frames | SetState error; workers awaited; WillUnmount called | REQ-COMP-010 |
| Component mounts, errors in DidMount, remounts next frame with same key | New mount attempt after sweep clears error instance | REQ-COMP-009 |
| Zero-width input (layout gives 0 columns) | Minimum 1 column viewport | REQ-INPUT-010 |
| Input value longer than screen width | Viewport scrolls to keep cursor visible | REQ-INPUT-010 |
| Input cursor at value end, append text | ViewStart stays; if cursor beyond viewport, scroll | REQ-INPUT-010 |
| Empty string input value | Placeholder shown if set; caret at 0 if focused | REQ-INPUT-009 |
| Selection spans beyond viewport | Viewport clamps to show part of selection | REQ-INPUT-010 |
| Multiple rapid SetState calls | Coalesced into single render | REQ-APP-003 |
| SetState with identical value (no-op update) | Render still scheduled (framework does not diff) | REQ-COMP-006 |
| Worker goroutine panics | Recover, log error, worker considered done | REQ-COMP-008 |
| Subscribe called after unmount | Channel returned but immediately closed | REQ-COMP-012 |
| Click at coordinates with no hit region | Blur if dirty input focused; otherwise no-op | REQ-FOCUS-002 |
| Click on disabled input | No focus change, no caret, no event | REQ-INPUT-003 |
| Paste with empty clipboard | No-op, no EventInput | REQ-INPUT-006 |
| Ctrl+C with no selection | Clipboard unchanged, no EventInput | REQ-INPUT-006 |
| Enter on number input | EventSubmit emitted | REQ-INPUT-006 |
| Escape on clean input (not dirty) | Blur without EventChange | REQ-INPUT-011 |
| Volume service ready=false, err="" (pending) | Render "--", no icon, red text | REQ-BAR-001 |
| Volume service ready=false, err set | Render "ERR", no icon, red text | REQ-BAR-001 |
| Volume percent backend clamps to 0-100 | Component shows backend value, does not re-clamp | REQ-BAR-002 |
| Volume scroll with Step=0 | Default step 5 used | REQ-BAR-004 |
| Selected monitor ID empty | Use primary monitor (or first if no primary) | REQ-BAR-007 |
| Monitor list has no primary | Use first monitor in list | REQ-BAR-007 |
| Monitor list empty | Startup fails with error | REQ-BAR-007 |
| Multiple apps using same fake driver instance | Tests using Reset() between cases for isolation | REQ-BACKEND-001 |
| ActionID with trailing slash | Treated as distinct from non-slash (exact match semantics) | REQ-EVENT-001 |
| Unicode runes in input (emoji, combining chars) | Treated as single rune for cursor/index purposes; combining chars may affect column width | REQ-INPUT-002 |
| Bar Volume change delta rounds to zero | Service called with delta (backend decides) | REQ-BAR-004 |
| DateTime tick interval shorter than render time | Ticks coalesced; component always renders latest time | REQ-BAR-005 |

---

## Acceptance Criteria Summary

- [ ] Component instances are reused by InstanceKey across frame rebuilds
- [ ] Props are immutable and fingerprinted; mismatch with same key is error
- [ ] SetState applies pure transforms and coalesces render requests
- [ ] SetState after unmount returns error
- [ ] Workers launched via Go() are tracked and awaited at unmount
- [ ] Mount failure rolls back already-mounted siblings
- [ ] Unmount order: mark unmounted, cancel ctx, WillUnmount, wait workers
- [ ] Host.Subscribe detaches listeners on context cancel
- [ ] Render(ctx, state) is pure and deterministic
- [ ] Render tree contains no closures; all actions are ActionID strings
- [ ] Layout is headless, consuming Measurer, producing deterministic LayoutResult
- [ ] Render produces closed-set DrawOps; same input => identical Frame
- [ ] ActionID namespace matches its trigger field
- [ ] Click events bubble; Input/Submit/Paste/Key events are direct only
- [ ] Framework owns focus; click-to-focus before click dispatch
- [ ] Auto-blur when focused target disappears
- [ ] Input is controlled: component owns state, mutations through pure functions
- [ ] Disabled input: no focus, no mutation
- [ ] ReadOnly input: focus and caret movement allowed, mutation blocked
- [ ] Number input filters to 0-9, -, .
- [ ] Caret blink is framework-owned with deterministic test override
- [ ] Input rendering is renderer-native with selection highlight
- [ ] Blur on dirty input emits EventChange before FocusChange(false)
- [ ] Fake driver enables all tests without OS deps
- [ ] No X11 types in core toolkit packages
- [ ] Volume component: four render states, confirmed-only updates, scroll accumulation
- [ ] DateTime component: time from injected clock, display-only, no action IDs
- [ ] Bar uses WindowRoleDock; counter uses WindowRoleNormal
- [ ] Bar monitor selection with fallback: selected -> primary -> first -> error
- [ ] Counter app: +1/-1 buttons, controlled input with mirrored label
- [ ] Automation snapshot: GetState, GetAllState, GetFocused after each frame
- [ ] Backpressure: at most 1 pending render request
- [ ] Scope.Sweep unmounts stale instances with full cleanup
- [ ] Measurement cache is bounded, per-runtime, keyed by font config
- [ ] All tests run with standard testing library; no testify

---

## Traceability Notes

Every behavioral statement in the original plan maps to requirements, data contracts, interface contracts, state machines, or algorithms in this specification:

- **Component lifecycle** → REQ-COMP-001 through REQ-COMP-013, State Machine: Component Instance Lifecycle
- **Props immutability** → REQ-COMP-003 through REQ-COMP-005, Data Contract: PropsBox
- **State + SetState** → REQ-COMP-006 through REQ-COMP-007, Interface Contract: Component Helper
- **Concurrency** → REQ-COMP-008
- **Lifecycle hooks** → REQ-COMP-011, Interface Contracts: HasDidMount, HasWillUnmount, HasOnEvent, HasRenderError
- **Unmount ordering** → REQ-COMP-010
- **Mount failure** → REQ-COMP-009
- **Host subscriptions** → REQ-COMP-012, Interface Contract: Host
- **Element vs render tree** → REQ-COMP-013
- **Focus** → REQ-FOCUS-001 through REQ-FOCUS-004, State Machine: Input Focus
- **Events** → REQ-EVENT-001 through REQ-EVENT-005, Algorithms: Event Dispatch (Bubbling), Event Dispatch (Direct)
- **Controlled input** → REQ-INPUT-001 through REQ-INPUT-011, Algorithm: Input Keyboard Processing
- **Caret blink** → REQ-INPUT-007, State Machine: Caret Blink
- **Render pipeline** → REQ-RENDER-001 through REQ-RENDER-006
- **Backpressure** → REQ-APP-003
- **Fake driver** → REQ-BACKEND-001
- **X11 isolation** → REQ-BACKEND-002
- **Bar Volume** → REQ-BAR-001 through REQ-BAR-004, State Machine: Volume Component
- **Bar DateTime** → REQ-BAR-005
- **Bar services** → REQ-BAR-006
- **Bar placement** → REQ-BAR-007, Algorithm: Bar Monitor Selection
- **Window roles** → REQ-BAR-008
- **Counter app** → REQ-COUNTER-001
- **Automation** → REQ-AUTO-001 through REQ-AUTO-002
- **Metrics** → REQ-METRICS-001
- **Logging** → REQ-LOG-001
- **Scope** → REQ-SCOPE-001 through REQ-SCOPE-002
- **App root builder** → REQ-APP-001
- **Render pipeline order** → REQ-APP-002, Algorithm: Frame Rebuild Loop

Deferred parity items (Layout Parity Slice, Render Parity Slice, Platform Parity Slice, Tray Parity, Full Bar Parity, Search Tower, Widget/Demo, Automation compatibility) are explicitly out of scope for this specification and are documented as deferred in the plan but not specified here.

---


