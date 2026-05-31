# GUI Input Features Specification

## Purpose

This specification defines the observable behavior of the GUI input system: pointer hover/cursor tracking, mouse drag, text selection, keyboard modifiers, X11 keysym mapping, keyboard shortcuts, text editing operations, clipboard integration, IME composition, focus management (Tab navigation, auto-focus, modal restore), input validation, controlled text input model, scroll routing, context menus, and disabled/read-only states.

## Finished Application Behavior Summary

After implementation, the toolkit provides a complete text-input surface via `dsl.InputField`. Users can click-to-focus, type with modifier-aware key processing (Shift produces capitals, Ctrl enables shortcuts), select text via Shift+Arrow or mouse drag, copy/paste through the X11 clipboard (full protocol including primary selection), Tab between fields in order, and receive visual feedback: I-beam cursor on hover, focused/error/hover styles, blinking cursor, selection highlight, placeholder text when empty. Components own text state through external `*string` pointers passed to `input.Binding`. The pipeline manages hover target tracking, drag capture, mouse button state, modifier state, keyboard shortcut dispatch, and async event channels for clipboard/IME. The renderer draws cursor bar, selection ranges, and placeholder text from `RenderNode` fields. The testkit provides an `InputSequence` builder for deterministic integration tests of every input interaction.

## Boundaries

### In Scope

- Pointer hover tracking with enter/leave events and cursor shape changes
- Mouse button state tracking (bitmask) and drag capture/dispatch
- Text selection state (start/end cursor positions), keyboard and mouse selection
- Keyboard modifiers (Shift, Ctrl, Alt, Meta) tracked per-event and as sticky state
- X11 keysym-to-rune/key mapping for keyboard input
- Controlled text input model (external `*string`, `*int`, user-owned state)
- Text editing keys: Backspace, Delete, Arrow keys, Home, End, Ctrl+Arrow word navigation, Ctrl+Backspace/Delete word delete
- Text copy (Ctrl+C), cut (Ctrl+X), paste (Ctrl+V) via platform clipboard
- X11 clipboard protocol: primary selection, clipboard selection, `SelectionNotify` async response
- IME composition events (start/update/end) with composition text rendering
- Tab key navigation between input-capable fields, ordered by TabIndex
- Auto-focus on first renderable field (WithAutoFocus)
- Focus push/pop for modal dialog restore
- Keyboard shortcut registration and dispatch (WithShortcut)
- Input validation hook (Validate func) with error style rendering
- Disabled and read-only input state
- Scroll event routing to scrollable ancestor containers
- Context menu event on right-click (EventContextMenu)
- Placeholder text, cursor indicator, selection highlight rendering in headless and X11 renderers
- Cursor blink driven by platform timer toggle
- Hover style (WithHover), focused style (WithFocusedStyle), validation error style (WithValidationErrorStyle)
- Cursor shape per-node (WithCursor)
- Input event injection API in testkit (inject pointer, key, drag, scroll, composition sequences)
- InputSequence builder for composite input test scenarios
- Async event channel on Driver interface for clipboard/IME events

### Out of Scope

- Textarea / multi-line text input
- Undo/redo stack (app-level)
- Submit-on-Enter behavior (app-level)
- Key repeat filtering (app-level)
- IME platform integration (XIM/ibus) for CJK scripts — event types and pipeline exist but platform adapter IME wiring is deferred
- Touch / multi-touch / gesture input
- Gamepad / controller input
- Drag-and-drop between applications or windows
- Password masking, number input, date input, or other specialized input types
- Form-level aggregation or form submission
- Image/HTML clipboard mime types (text only)

### System Responsibilities

- The toolkit owns: event pipeline, focus management, hover state, mouse state, modifier state, keyboard shortcut dispatch, hit-testing for click/hover/drag/scroll, clipboard protocol integration, rendering of cursor/selection/placeholder, input binding mutation logic (ApplyEvent)
- The user's component owns: text value, cursor position, selection range, custom validation, custom event handlers

### External Responsibilities

- The platform adapter (X11) owns: window decoration offset calculation, keycode-to-keysym translation raw input, clipboard selection protocol state machine, async event channel delivery
- The application owns: submit logic, undo history, field-specific keyboard handlers beyond registered shortcuts, IME integration with the platform's input method framework

### Assumptions

- The platform provides key press/release with keycode and modifier state
- The X11 adapter can map keycodes to keysyms using a static table (xkb not required for Latin LTR)
- The platform clipboard provides UTF-8 text transfer
- IME composition produces intermediate text that the pipeline can route as composition events
- Pointer coordinates from the adapter are surface-relative (adapter subtracts window decoration offsets)
- Renderers support text background highlighting (for selection) and cursor line drawing

### Constraints

- REQ-016: horizontal-tb left-to-right writing mode only
- REQ-032: 60 FPS minimum, 16.67ms frame budget, UI work under 1-2ms
- The input binding is stateless (no internal text ownership after controlled model migration)
- The `keysym` package must be pure Go, no CGo

## Data Contracts

### Data Contract: input.Props

**Purpose:** Configures the behavior and appearance of a text input field.

| Field | Type | Required | Constraints | Description |
|---|---|---|---|---|
| Placeholder | string | no | - | Text shown when the input is empty |
| MaxLength | int | no | 0 means unlimited | Maximum number of runes allowed |
| Name | string | no | - | Field identifier for form reference |
| Required | bool | no | - | Whether the field must be non-empty (used by validation hook) |
| Disabled | bool | no | - | When true, field rejects focus, clicks, and key events |
| ReadOnly | bool | no | - | When true, field accepts focus and selection but rejects text mutations |
| Validate | func(text string) error | no | - | Called on every edit; non-nil error activates error style |

**Invariants:**
- When Disabled is true, ReadOnly MUST be treated as true regardless of its value
- Validate MUST be called after each text mutation before EventChange is dispatched

**Lifecycle:**
- Created when: component constructs input.Props and passes to input.NewBinding
- Updated when: component replaces the binding's Props reference
- Never deleted: owned by the binding for its lifetime

### Data Contract: input.State

**Purpose:** Holds the mutable text input state managed externally by the component. The binding reads/writes through pointers.

| Field | Type | Required | Constraints | Description |
|---|---|---|---|---|
| textPtr | *string | yes | non-nil | Pointer to the component-owned text value |
| cursorPtr | *int | yes | non-nil, 0 <= cursor <= len(text) | Pointer to cursor position |
| selStartPtr | *int | no | nil or 0 <= selStart <= len(text) | Pointer to selection start |
| selEndPtr | *int | no | nil or 0 <= selEnd <= len(text) | Pointer to selection end |

**Invariants:**
- `*cursorPtr` MUST always be clamped to [0, len(*textPtr)]
- When `selStartPtr` and `selEndPtr` are both non-nil, `*selStartPtr != *selEndPtr` means there is an active selection
- Selection range is ordered: `*selStartPtr <= *selEndPtr` is the semantic requirement; the component normalizes the order
- When `selStartPtr` or `selEndPtr` is nil, there is no selection

**Lifecycle:**
- Created when: component allocates `string`, `int` variables and passes their addresses to `input.NewBinding`
- Updated when: `ApplyEvent` writes to `*textPtr`, `*cursorPtr`, `*selStartPtr`, `*selEndPtr`
- Deleted when: component drops the variables (GC'd)

### Data Contract: input.Binding

**Purpose:** Wires props to external state and processes keyboard events for text editing.

| Field | Type | Description |
|---|---|---|
| Props | input.Props | Configurable properties (style, validation, constraints) |
| State | *input.State | Pointer to externally-owned state (text, cursor, selection) |
| changed | bool (unexported) | True when a text-mutating event was applied since last ResetChanged |

**Invariants:**
- Binding MUST call `Validate(*State.textPtr)` after every text-mutating ApplyEvent
- Binding MUST NOT own the text, cursor, or selection memory — it mutates through pointers
- Changed flag MUST be set only on text content changes, not on cursor-only or selection-only operations

**Lifecycle:**
- Created: `NewBinding(props, state)` where state holds non-nil `textPtr` and `cursorPtr`
- Used: `ApplyEvent(event)` called by the pipeline for each keydown event on the focused target
- Consumed: component reads `Changed()`, resets via `ResetChanged()`
- Never explicitly destroyed (GC'd with component)

### Data Contract: render.RenderNode input fields

**Purpose:** Carries the visual state of an input field from the DSL to the renderer.

New fields on `RenderNode`:

| Field | Type | Description |
|---|---|---|
| CursorPos | int | Byte offset of the cursor bar within the text |
| SelectionStart | int | Byte offset of selection start (0 when no selection) |
| SelectionEnd | int | Byte offset of selection end (0 when no selection) |
| Placeholder | string | Text to render when Text is empty and field is not focused |
| HasFocus | bool | True when this node's target is the currently focused target |
| Disabled | bool | True when the input is disabled |
| ReadOnly | bool | True when the input is read-only |
| CursorShape | core.CursorShape | Cursor shape to set when pointer hovers over this node |

Existing fields modified:

| Field | Type | Change |
|---|---|---|
| Text | string | Now holds current text content (previously held snapshot from State) |

### Data Contract: core.MouseState

**Purpose:** Tracks the current mouse/pointer state within the pipeline.

| Field | Type | Description |
|---|---|---|
| hoveredTarget | core.Target | Currently hovered target, or nil |
| buttons | uint8 | Bitmask of currently pressed buttons (bit 0 = button 1, etc.) |
| dragTarget | core.Target | Target that initiated the current drag, or nil |
| dragStartX | float64 | X coordinate where drag started |
| dragStartY | float64 | Y coordinate where drag started |
| dragLastX | float64 | Most recent X during drag |
| dragLastY | float64 | Most recent Y during drag |

**Invariants:**
- `dragTarget` MUST be non-nil iff `buttons != 0` and a drag sequence started
- `dragTarget` MUST be cleared when all buttons are released
- `hoveredTarget` MUST be updated on every `EventPointer` (including during drag)

### Data Contract: core.ModifierState

**Purpose:** Tracks the currently held keyboard modifiers.

| Field | Type | Description |
|---|---|---|
| shift | bool | Shift key is held |
| ctrl | bool | Control key is held |
| alt | bool | Alt key is held |
| meta | bool | Meta/Super/Windows key is held |

**Invariants:**
- Modifiers are updated on KeyDown with a modifier keycode and KeyUp with that keycode
- Sticky: once set by KeyDown, remain set until corresponding KeyUp

### Data Contract: core.Shortcut

**Purpose:** Registers a keyboard shortcut for the default handler.

| Field | Type | Description |
|---|---|---|
| Key | string | Key name (e.g., "c", "Tab", "Enter") |
| Modifiers | uint16 | Required modifier combination |
| Action | render.ActionID | Action to dispatch when shortcut fires |

## Interface Contracts

### Interface Contract: Driver.Clipboard()

**Type:** Integration

**Purpose:** Provides platform clipboard access for copy/paste operations.

**Inputs:** N/A (method returns interface)

**Outputs:**

| Name | Type | Description |
|---|---|---|
| Clipboard | core.Clipboard | Platform clipboard adapter |

**Behavior Rules:**
- `Clipboard.Read(mime)` MUST return the current clipboard text content for the given MIME type
- `Clipboard.Write(mime, data)` MUST set the clipboard content and claim ownership
- Supported MIME type: `"text/plain"`
- Read MUST return error when clipboard is empty or unavailable
- Write MUST return error when clipboard ownership cannot be claimed

**Acceptance Criteria:**
- Ctrl+C copies selected text to clipboard
- Ctrl+V pastes clipboard text at cursor position
- Ctrl+X cuts selected text (copy + delete)

### Interface Contract: Driver.Chan()

**Type:** Event

**Purpose:** Provides a channel for async platform events that arrive between frame polls.

**Inputs:** N/A (method returns channel)

**Outputs:**

| Name | Type | Description |
|---|---|---|
| chan | <-chan core.Event | Channel receiving async events |

**Behavior Rules:**
- MAY return nil if the platform has no async event source
- Events on this channel MUST be drained along with Poll() results during Tick
- Used for: clipboard SelectionNotify responses, IME composition events
- Frame loop MUST non-blocking read from the channel (select with default)

**Acceptance Criteria:**
- X11 clipboard read via SelectionNotify does not block the frame loop
- IME composition events arrive through this channel

### Interface Contract: input.Binding.ApplyEvent

**Type:** API

**Purpose:** Processes a keyboard event against the binding's external state.

**Inputs:**

| Name | Type | Required | Validation | Description |
|---|---|---|---|---|
| evt | core.Event | yes | Type must be EventKeyDown | Keyboard event with KeyEvent data |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| changed | bool | True if text content was mutated |

**Behavior Rules:**
- MUST return false if `Props.Disabled` or `Props.ReadOnly` is true
- MUST return false if `evt.Type != core.EventKeyDown`
- MUST return false if `evt.Data` is not a `KeyEvent`
- For rune insertion: MUST check `Ctrl` modifier — if Ctrl is held, MUST NOT insert the rune
- For rune insertion: MUST respect `MaxLength`
- For rune insertion: MUST insert at `*cursorPtr`, shift existing text right
- For Backspace: MUST delete character before `*cursorPtr`, shift text left
- For Delete: MUST delete character at `*cursorPtr`
- For ArrowLeft/Right: MUST move cursor; with Shift modifier, MUST extend selection
- For Home: MUST move cursor to position 0; with Shift, extend selection
- For End: MUST move cursor to len(text); with Shift, extend selection
- For Ctrl+ArrowLeft: MUST move cursor to previous word boundary
- For Ctrl+ArrowRight: MUST move cursor to next word boundary
- For Ctrl+Backspace: MUST delete from cursor to previous word boundary
- For Ctrl+Delete: MUST delete from cursor to next word boundary
- For Ctrl+A: MUST select all text (selStart=0, selEnd=len)
- Selection MUST be cleared when cursor moves without Shift modifier
- After text mutation: MUST call `*State.textPtr = newText` (write through pointer)
- After cursor change: MUST call `*State.cursorPtr = newPos`
- After selection change: MUST call `*State.selStartPtr = start`, `*State.selEndPtr = end`
- MUST set `changed=true` on text content change only
- MUST call `Props.Validate(newText)` after text mutation; if error, pipeline shows error style
- Paste (Ctrl+V) and Cut (Ctrl+X): handled by the default handler, not by ApplyEvent directly (default handler reads clipboard and synthesizes a rune-insertion or backspace sequence)

**Acceptance Criteria:**
- Typing 'a' inserts 'a' at cursor
- Shift+'a' inserts 'A'
- Ctrl+'a' selects all text (does not insert 'a')
- Arrow moves cursor without changing text
- Shift+Arrow extends selection
- Backspace at position 0 is a no-op
- Delete at end is a no-op
- Word navigation skips to space/punctuation boundaries
- MaxLength prevents insertion beyond limit
- Disabled/ReadOnly fields reject all mutations

### Interface Contract: dsl.InputField

**Type:** API

**Purpose:** Creates a text input render node with visual state from externally-owned data.

**Inputs:**

| Name | Type | Required | Validation | Description |
|---|---|---|---|---|
| text | string | yes | - | Current text content from component |
| cursorPos | int | yes | 0 <= cursor <= len(text) | Current cursor position |
| selStart | int | yes | 0 <= selStart <= len(text) | Selection start position |
| selEnd | int | yes | 0 <= selEnd <= len(text) | Selection end position |
| placeholder | string | no | - | Placeholder text |
| binding | *input.Binding | yes | non-nil | Input binding for event routing |
| opts | ...Option | no | - | Style, event action, shortcut, tab-index options |

**Outputs:**

| Name | Type | Description |
|---|---|---|
| node | *render.RenderNode | Render node with Kind=KindInputField |

**Behavior Rules:**
- MUST set `RenderNode.InputBinding` to the provided binding
- MUST set `RenderNode.Text`, `CursorPos`, `SelectionStart`, `SelectionEnd`, `Placeholder` from parameters
- MUST apply DSL options for style, actions, instance key
- Default width: 160px, default height: 24px

**Acceptance Criteria:**
- Node carries correct visual state for renderer
- Node carries binding reference for pipeline event routing

### Interface Contract: dsl.WithTabIndex

**Type:** API

**Purpose:** Sets a tab order index on a render node for keyboard focus navigation.

**Signature:** `func WithTabIndex(n int) Option`

**Behavior Rules:**
- TabIndex values are integer indices starting from 0
- Pipeline sorts hit regions by TabIndex ascending for Tab navigation
- Nodes without WithTabIndex have implicit TabIndex of MaxInt (ordered last)
- Nodes with the same TabIndex are ordered by their position in the hit regions slice

### Interface Contract: dsl.WithShortcut

**Type:** API

**Purpose:** Registers a keyboard shortcut on a render node.

**Signature:** `func WithShortcut(key string, modifiers uint16, action render.ActionID) Option`

**Behavior Rules:**
- Shortcuts are registered in `RenderNode.EventActions["shortcut:<key>:<mods>"]`
- Pipeline checks shortcuts for the focused target first, then bubbles
- First matching shortcut wins (no conflict resolution)
- Shortcuts fire on KeyDown when modifier state matches

### Interface Contract: dsl.WithHover, WithFocusedStyle, WithValidationErrorStyle

**Type:** API

**Purpose:** Registers conditional styles on render nodes.

**Signatures:**
- `func WithHover(style styles.Descriptor) Option`
- `func WithFocusedStyle(style styles.Descriptor) Option`
- `func WithValidationErrorStyle(style styles.Descriptor) Option`

**Behavior Rules:**
- Styles stored in `RenderNode` metadata fields
- Pipeline sets `HasFocus` on `RenderNode` when its target is focused
- Pipeline sets `hovered` state on the `HitRegion`
- Renderer applies conditional styles based on `HasFocus`, hover state, and validation error presence

### Interface Contract: dsl.WithCursor

**Type:** API

**Purpose:** Declares the cursor shape for a node on hover.

**Signature:** `func WithCursor(shape core.CursorShape) Option`

**Behavior Rules:**
- Stored as `RenderNode.CursorShape`
- Pipeline calls `Driver.SetCursor(shape)` on hover enter, `Driver.SetCursor(CursorArrow)` on hover leave

### Interface Contract: dsl.WithOnContextMenu

**Type:** API

**Purpose:** Registers a context menu action handler.

**Signature:** `func WithOnContextMenu(action render.ActionID) Option`

**Behavior Rules:**
- Stored in `RenderNode.EventActions["contextmenu"]`
- Pipeline dispatches `EventContextMenu` on right-click (button 3 press) to the hit target

### Interface Contract: dsl.WithAutoFocus

**Type:** API

**Purpose:** Marks a node for automatic focus on first render.

**Signature:** `func WithAutoFocus() Option`

**Behavior Rules:**
- Pipeline tracks "first render" for each new target
- First node in the hit region list with AutoFocus gets focus on initial tree update
- Only fires once per node lifecycle

### Interface Contract: dsl.WithScrollable

**Type:** API

**Purpose:** Marks a node as a scrollable container.

**Signature:** `func WithScrollable() Option`

**Behavior Rules:**
- Pipeline hit-tests scroll events to the deepest scrollable ancestor
- Scroll events bubble from hit target up to scrollable ancestor

### Interface Contract: InputSequence (testkit)

**Type:** API

**Purpose:** Builds and injects input event sequences for deterministic integration tests.

**Methods:**
- `NewInputSequence() *InputSequence` — creates a new builder
- `Move(x, y float64) *InputSequence` — pointer move
- `Click(button int) *InputSequence` — button press + release at current position
- `RightClick() *InputSequence` — button 3 press + release
- `KeyDown(key string, mods uint16) *InputSequence` — key press with modifiers
- `KeyUp(key string, mods uint16) *InputSequence` — key release
- `Key(r rune, mods uint16) *InputSequence` — insert rune with modifiers
- `Drag(x1, y1, x2, y2 float64, button int) *InputSequence` — press at (x1,y1), move to (x2,y2), release
- `Scroll(dx, dy float64) *InputSequence` — scroll event
- `Wait(d time.Duration) *InputSequence` — advance fake clock
- `Compose(text, display string) *InputSequence` — IME composition event (text = committed, display = composing)
- `Run(harness *testkit.Harness) error` — executes the sequence through the harness

**Behavior Rules:**
- Events are injected in order into the driver's poll queue
- Fake clock advances for Wait() calls before subsequent events
- Coordinates MUST be surface-relative pixels

### Interface Contract: Driver.SetCursor

**Type:** Integration

**Purpose:** Changes the platform cursor shape.

**Existing, now used.** Behavior:
- Called by pipeline on hover enter/leave
- MUST NOT error on unsupported shapes (degrade to arrow)
- Called with `CursorArrow` when no target is hovered

### Interface Contract: core.Clipboard

**Type:** Integration

**Purpose:** Platform clipboard read/write interface.

**Methods:**
- `Read(mime string) (string, error)` — reads clipboard text
- `Write(mime, data string) error` — writes clipboard text

**Existing in adapter/x11/clipboard.go. Extended to handle primary selection.**
- Write MUST handle `SelectionRequest` events for incremental data delivery (X11 protocol)

## State Machines

### State Machine: FocusManager

Existing. Extended with `Push/Pop` for modal restore.

#### States

| State | Meaning | Entry Conditions | Exit Conditions |
|---|---|---|---|
| NoFocus | No target has focus | Initial state or after blur | Focus() called with non-nil target |
| Focused | A target has focus | Focus() called with non-nil target | Blur() called or target disappears |
| ModalSuspended | Focus saved on stack, dialog has temporary focus | Push() called | Pop() called |

#### Events (new)

| Event | Source | Meaning |
|---|---|---|
| Push() | Pipeline / app | Save current focus and clear it for modal |
| Pop() | Pipeline / app | Restore previously saved focus |

#### Transitions (new)

| Current State | Event | Guard | Next State | Actions |
|---|---|---|---|---|
| Focused | Push() | - | ModalSuspended | Save focused target on stack, call Blur() |
| NoFocus | Push() | - | ModalSuspended | Save nil on stack |
| ModalSuspended | Pop() | stack non-empty | Restored state | Focus(saved target), pop stack |

#### Invalid Transitions

| Current State | Event | Expected Behavior |
|---|---|---|
| ModalSuspended | Push() | Push again — appends to stack |
| NoFocus | Pop() | No-op (stack empty) |

### State Machine: MouseState (Pipeline)

Tracks hover, button press, and drag state.

#### States

| State | Meaning | Entry Conditions | Exit Conditions |
|---|---|---|---|
| Idle | No button pressed, no target hovered | Initial state | Button press or pointer enter |
| Hovering | Pointer over a target, no buttons pressed | Pointer move over target with buttons=0 | Button press or pointer leave |
| Dragging | Button held, drag in progress | Button press on target | All buttons released |

#### Events

| Event | Source | Meaning |
|---|---|---|
| EventPointer | Platform | Pointer moved or button released |
| EventClick | Platform | Button pressed |

#### Transitions

| Current State | Event | Guard | Next State | Actions |
|---|---|---|---|---|
| Idle | EventPointer | Point is over a hit region | Hovering | Set hoveredTarget, dispatch EventPointerEnter, call SetCursor(hovered.CursorShape) |
| Idle | EventClick | - | Dragging | Set dragTarget=hit.Target, set dragStart, set button bit, set hoveredTarget |
| Hovering | EventPointer | Point is over same target | Hovering | No-op |
| Hovering | EventPointer | Point is over different target | Hovering | Dispatch EventPointerLeave to old, enter to new, update hoveredTarget, update cursor |
| Hovering | EventPointer | Point is over no target | Idle | Dispatch EventPointerLeave, clear hoveredTarget, SetCursor(Arrow) |
| Hovering | EventClick | Hit target matches hovered | Dragging | Set dragTarget, set dragStart, set button bit |
| Dragging | EventPointer | Point over same or different target | Dragging | Compute dx/dy, dispatch EventDrag to dragTarget with delta |
| Dragging | EventPointer (release) | Released button was the drag button | Hovering or Idle | Dispatch EventDragEnd, clear button bit, clear dragTarget |

#### Invalid Transitions

| Current State | Event | Expected Behavior |
|---|---|---|
| Idle | EventPointer | No hit region under point — stays Idle, no events |
| Dragging | EventClick | Second button pressed during drag — set additional button bit, do not change dragTarget unless first button already released |

### State Machine: ModifierState (Pipeline)

Tracks held modifier keys.

#### States

Modifier keys are tracked as independent booleans. State is the tuple `(shift, ctrl, alt, meta)`.

#### Events

| Event | Source | Meaning |
|---|---|---|
| EventKeyDown | Platform | Key pressed; if key is a modifier, set the bit |
| EventKeyUp | Platform | Key released; if key is a modifier, clear the bit |

#### Transitions

| Event | Guard | Action |
|---|---|---|
| KeyDown | key == "ShiftLeft" or "ShiftRight" | shift = true |
| KeyDown | key == "ControlLeft" or "ControlRight" | ctrl = true |
| KeyDown | key == "AltLeft" or "AltRight" | alt = true |
| KeyDown | key == "MetaLeft" or "MetaRight" | meta = true |
| KeyUp | key matches held modifier | Clear corresponding bit |
| KeyUp | key does not match any held modifier | No-op |

## Algorithms

### Algorithm: HitTest

**Purpose:** Find the deepest hit region at a given surface-relative point.

**Existing. No change.** Behavior:
- Iterates hit regions in reverse Z order (topmost first)
- Returns first region whose Rect contains (x, y)
- Returns nil if no region matches

### Algorithm: Tab Navigation

**Purpose:** Move focus to the next input-capable target in tab order.

**Inputs:**
- regions: []HitResult (current frame hit regions)
- focused: Target (currently focused target)
- reverse: bool (Shift+Tab goes backwards)

**Outputs:**
- next: Target (next target to focus, or nil if none)

**Steps:**
1. Filter regions to those with non-nil `Region.InputBinding`
2. Sort filtered regions by `TabIndex` ascending
3. Find index of currently focused target in sorted list
4. If reverse: decrement index, wrap to last if index < 0
5. If forward: increment index, wrap to first if index >= len
6. Return target at new index

**Failure Cases:**
- No input-capable regions: return nil (no-op)
- Focused target not in list: focus first item in sorted list

**Acceptance Criteria:**
- Tab cycles forward through fields in TabIndex order
- Shift+Tab cycles backwards
- Wraps around at boundaries
- Fields without explicit TabIndex are ordered last by position

### Algorithm: Shortcut Matching

**Purpose:** Find a registered shortcut matching a key event with current modifier state.

**Inputs:**
- focused: Target (currently focused target)
- key: string (key name from keysym)
- mods: uint16 (current modifier state)

**Outputs:**
- action: render.ActionID (matched action, or empty string if no match)
- target: Target (target that registered the shortcut)

**Steps:**
1. Walk from focused target up through dispatcher parents
2. At each target, check its associated region's RenderNode.EventActions
3. Look for key `"shortcut:<key>:<mods>"`
4. If found, return action and current target
5. If not found, continue to parent
6. If no match, return empty action

**Acceptance Criteria:**
- Ctrl+C matches shortcut registered with key="c", mods=CtrlMask
- First match in the parent chain wins
- No match dispatches key event normally

### Algorithm: Word Boundary Detection

**Purpose:** Find the previous or next word boundary for Ctrl+Arrow and Ctrl+Backspace/Delete.

**Inputs:**
- text: string
- pos: int (current cursor position)
- direction: forward | backward

**Outputs:**
- boundary: int (new cursor position)

**Steps:**
1. If direction is backward:
   a. Skip whitespace and punctuation runes going left from pos-1
   b. Skip word runes (letters/digits) going left
   c. Return the position after the last skipped rune
2. If direction is forward:
   a. Skip word runes (letters/digits) going right from pos
   b. Skip whitespace and punctuation runes going right
   c. Return the position after the word runes

**Failure Cases:**
- pos == 0 and backward: return 0
- pos == len(text) and forward: return len(text)

**Acceptance Criteria:**
- "hello world" with cursor at 0, forward: cursor moves to 5 (after "hello")
- "hello world" with cursor at 6, backward: cursor moves to 0

### Algorithm: Selection Copy (Ctrl+C)

**Purpose:** Copy selected text to clipboard.

**Inputs:**
- state: *input.State (current input state)
- clipboard: core.Clipboard

**Outputs:** None

**Steps:**
1. If `state.selStartPtr == nil || state.selEndPtr == nil`, no-op (no selection)
2. If `*selStart == *selEnd`, no-op (empty selection)
3. Extract text range: `(*textPtr)[min(*selStart,*selEnd):max(*selStart,*selEnd)]`
4. Call `clipboard.Write("text/plain", selectedText)`

**Acceptance Criteria:**
- Ctrl+C with selected text copies to clipboard
- Ctrl+C with no selection is a no-op

### Algorithm: Paste (Ctrl+V)

**Purpose:** Insert clipboard text at cursor position.

**Inputs:**
- state: *input.State
- clipboard: core.Clipboard

**Outputs:**
- changed: bool

**Steps:**
1. If `Props.ReadOnly || Props.Disabled`, no-op
2. Call `clipboard.Read("text/plain")`
3. If error or empty text, no-op
4. If MaxLength > 0 and `len(*textPtr) + len(clipText) > MaxLength`, truncate clipText
5. Insert clipText at `*cursorPtr` (splice)
6. Set `*cursorPtr += len(clipText)`
7. Clear selection
8. Mark changed=true, call Validate

**Acceptance Criteria:**
- Ctrl+V pastes clipboard text at cursor
- Ctrl+V with non-empty selection replaces selection with clipboard text

### Algorithm: Selection Cut (Ctrl+X)

**Purpose:** Copy selected text to clipboard and delete it.

**Steps:**
1. Execute Selection Copy algorithm
2. If text was copied, execute Delete Selection:
   a. Remove range from text
   b. Set cursor to the deletion point
   c. Clear selection
   d. Mark changed=true, call Validate

### Algorithm: Cursor Blink

**Purpose:** Toggle cursor visibility for visual feedback.

**Inputs:**
- clock: core.Clock
- lastToggle: time.Time
- blinkInterval: 530ms
- visible: bool (current visibility)

**Outputs:**
- visible: bool (updated visibility)

**Steps:**
1. If `clock.Since(lastToggle) >= blinkInterval`, flip `visible`, update `lastToggle`
2. Return `visible`

**Behavior Rules:**
- When the field is not focused, cursor is NOT visible regardless of toggle
- Blink timer is driven by the platform scheduler, not a separate goroutine
- Resolution: per-frame check in Tick

### Algorithm: Frame Loop Event Drain

**Purpose:** Collect all pending events from both sync and async sources.

**Existing, extended.**

**Steps:**
1. Call `driver.Poll()` -> append all returned events to pending slice
2. If `driver.Chan()` returns non-nil channel:
   a. Loop: select on channel with default
   b. While events available, append to pending slice
3. Process pending events through pipeline

## Requirements

### REQ-INPUT-001: Hover Target Tracking

**Level:** MUST

**Statement:**
The event pipeline MUST track the currently hovered target. On every `EventPointer`, the pipeline MUST hit-test the pointer coordinates. When the hovered target changes, the pipeline MUST dispatch `EventPointerEnter` to the new target and `EventPointerLeave` to the old target.

**Rationale:**
Hover events enable cursor changes, hover styles, and tooltip support. Centralizing hover tracking in the pipeline avoids per-component hit-test duplication.

**Acceptance Criteria:**
- Moving pointer over a button dispatches `EventPointerEnter` to that button's target
- Moving pointer off the button dispatches `EventPointerLeave`
- Moving pointer over no hit region dispatches leave to the previous target

**Dependencies:**
- REQ-INPUT-004 (cursor shape)

### REQ-INPUT-002: Drag Capture and Dispatch

**Level:** MUST

**Statement:**
The event pipeline MUST track mouse button state as a bitmask. On button press over a hit region, the pipeline MUST set the drag capture target and dispatch `EventDragStart`. On `EventPointer` while any button is held, the pipeline MUST dispatch `EventDrag` to the drag target with delta (dx, dy). On button release, the pipeline MUST dispatch `EventDragEnd` and clear the drag target.

**Rationale:**
Drag is fundamental to text selection, sliders, scrollbars, and window resize. Button bitmask prevents incorrect drag-clear when one button is released while another is held.

**Acceptance Criteria:**
- Click-drag on a text field selects text via drag events
- Releasing the button dispatches `EventDragEnd` and clears drag state
- Middle-click during left-drag does not cancel the left-drag

**Dependencies:**
- REQ-INPUT-001 (hover target)
- REQ-INPUT-003 (mouse state data contract)

### REQ-INPUT-003: Cursor Shape on Hover

**Level:** MUST

**Statement:**
When the hovered target's render node declares a `CursorShape` (via `WithCursor`), the pipeline MUST call `Driver.SetCursor(shape)` on enter and `Driver.SetCursor(CursorArrow)` on leave. When no target is hovered, the cursor MUST be `CursorArrow`.

**Rationale:**
I-beam cursor over text, hand over buttons, resize handles — standard GUI affordances. The infrastructure (`CursorShape` enum, `Driver.SetCursor`) already exists.

**Acceptance Criteria:**
- Hovering over an InputField changes cursor to I-beam
- Moving off the field restores arrow cursor
- Nodes without WithCursor default to arrow

**Dependencies:**
- REQ-INPUT-001 (hover tracking)

### REQ-INPUT-004: Text Selection State

**Level:** MUST

**Statement:**
`input.State` MUST carry `selStartPtr *int` and `selEndPtr *int` for selection range. When both are non-nil and their values differ, a selection is active. `ApplyEvent` MUST track selection: Shift+Arrow extends selection, unmodified Arrow/cursor movement clears selection. Mouse drag on a text field MUST set selection from drag start to current position.

**Rationale:**
Selection is the prerequisite for copy/paste, and is a basic text editing operation in every GUI toolkit.

**Acceptance Criteria:**
- Shift+RightArrow selects one character to the right
- Shift+LeftArrow at selection start clears selection
- Click-drag over text selects from click point to release point
- Ctrl+A selects all text

**Dependencies:**
- REQ-INPUT-002 (drag for mouse selection)
- REQ-INPUT-005 (keyboard modifiers)

### REQ-INPUT-005: Keyboard Modifier Tracking

**Level:** MUST

**Statement:**
The `input.KeyEvent` struct MUST carry a `Modifiers uint16` field. The event pipeline MUST track modifier key state (Shift, Ctrl, Alt, Meta) from KeyDown/KeyUp events and attach the current modifier bitmask to every `KeyEvent` dispatched to `ApplyEvent`. The `keysym` package MUST use modifiers to produce the correct rune (e.g., Shift+'a' → 'A').

**Rationale:**
Capital letters, keyboard shortcuts (Ctrl+C/V/X/Z/A), and selection modifiers (Shift+Arrow) require modifier awareness. Without it, text input is lowercase-only and shortcuts don't work.

**Acceptance Criteria:**
- Holding Shift and pressing 'a' produces rune 'A'
- Holding Ctrl and pressing 'a' produces no rune (Ctrl mask is set)
- Modifier state is correctly attached to KeyEvent data

**Dependencies:**
- REQ-INPUT-006 (keysym mapping)
- REQ-INPUT-011 (shortcuts)

### REQ-INPUT-006: X11 Keysym Mapping

**Level:** MUST

**Statement:**
The `adapter/keysym/` package MUST provide a pure-Go mapping from X11 keycode + modifier state to a rune and key name string. It MUST cover all ASCII printable characters, functional keys (Backspace, Delete, Home, End, ArrowLeft/Right/Up/Down, Tab, Enter, Escape), and modifier keys (Shift, Ctrl, Alt, Meta). Unmapped keycodes MUST return zero rune and "Unknown" key name.

**Rationale:**
X11 raw keycodes are hardware-dependent. A keysym mapping normalizes them for deterministic processing. Pure Go avoids CGo build complexity.

**Acceptance Criteria:**
- Keycode for 'a' key without Shift maps to rune 'a'
- Keycode for 'a' key with Shift maps to rune 'A'
- Backspace keycode maps to key name "Backspace", zero rune
- An unmapped keycode returns zero rune, "Unknown"

**Dependencies:**
- REQ-INPUT-005 (modifier state for case mapping)

### REQ-INPUT-007: Controlled Input Model

**Level:** MUST

**Statement:**
`input.Binding` MUST NOT own the text, cursor, or selection memory. The component MUST pass external `*string`, `*int`, `*int`, `*int` pointers to `input.NewState`. `ApplyEvent` MUST write mutations through these pointers. The `dsl.InputField` signature MUST accept `text string, cursorPos int, selStart int, selEnd int, placeholder string, binding *Binding, opts ...Option`.

**Rationale:**
The component owns state, enabling undo stacks, external validation, and controlled-vs-uncontrolled flexibility. The binding is a stateless key handler.

**Acceptance Criteria:**
- Component creates `var text string; var cursor int` and passes `&text, &cursor` to NewState
- After typing, the component's `text` variable holds the updated value
- The component passes `text, cursor, selStart, selEnd` to `dsl.InputField` in its Render method

**Dependencies:**
- None (foundational for all input features)

### REQ-INPUT-008: Text Editing Keys

**Level:** MUST

**Statement:**
`ApplyEvent` MUST handle the following keys: Backspace (delete character before cursor), Delete (delete character at cursor), ArrowLeft/Right (move cursor), Home (cursor to start), End (cursor to end), Ctrl+ArrowLeft/Right (word boundary navigation), Ctrl+Backspace (delete word before cursor), Ctrl+Delete (delete word after cursor), Ctrl+A (select all).

**Rationale:**
Standard text editing vocabulary. Without these keys, the text field is less functional than a terminal.

**Acceptance Criteria:**
- Delete removes character after cursor
- Home moves cursor to position 0
- Ctrl+ArrowRight skips to the next word
- Ctrl+Backspace deletes the word before cursor
- Ctrl+A selects all text

**Dependencies:**
- REQ-INPUT-005 (modifiers for Ctrl combinations)
- REQ-INPUT-007 (controlled model for external state mutation)

### REQ-INPUT-009: Clipboard Copy/Paste/Cut

**Level:** MUST

**Statement:**
The pipeline's default handler MUST handle Ctrl+C (copy selected text to clipboard), Ctrl+V (paste clipboard text at cursor), and Ctrl+X (cut selected text). These operations MUST use the `Driver.Clipboard()` interface. Paste MUST respect `MaxLength` and `ReadOnly`/`Disabled` props.

**Rationale:**
Copy/paste is the most fundamental GUI text operation. The clipboard interface and X11 adapter already exist.

**Acceptance Criteria:**
- Ctrl+C with selected text copies to clipboard
- Ctrl+V pastes clipboard text at cursor
- Ctrl+X cuts selected text (copy + delete)
- Ctrl+C with no selection is a no-op

**Dependencies:**
- REQ-INPUT-004 (text selection)
- REQ-INPUT-005 (keyboard modifiers)
- Existing `Driver.Clipboard()` interface

### REQ-INPUT-010: X11 Clipboard Protocol

**Level:** MUST

**Statement:**
The X11 clipboard adapter MUST implement the full X11 selection protocol: `XSetSelectionOwner` for claiming selections, `SelectionRequest` handling for serving data to requestors, and `XConvertSelection` + `SelectionNotify` for reading from other clients. Both CLIPBOARD and PRIMARY selections MUST be supported.

**Rationale:**
Chosen during design (Q18). Full protocol is required for interoperable copy/paste with other X11 applications.

**Acceptance Criteria:**
- Copying in toolkit and pasting in another X11 app works
- Copying in another X11 app and pasting in toolkit works
- Middle-click paste uses PRIMARY selection

**Dependencies:**
- REQ-INPUT-009 (clipboard operations)
- REQ-INPUT-013 (async event channel for SelectionNotify)

### REQ-INPUT-011: Keyboard Shortcuts

**Level:** MUST

**Statement:**
Components MUST be able to register keyboard shortcuts via `dsl.WithShortcut(key string, modifiers uint16, action render.ActionID)`. The pipeline's default handler MUST match the current key+modifier combination against registered shortcuts in the focused target's parent chain (first match wins) and dispatch the action. When a shortcut matches, the key event MUST NOT be dispatched to `ApplyEvent`.

**Rationale:**
Apps need custom shortcuts beyond the built-in set (Ctrl+C/V/X). The DSL option pattern matches the existing event action registration.

**Acceptance Criteria:**
- Component registers `WithShortcut("s", CtrlMask, "app:save")` — Ctrl+S dispatches "app:save" action
- Ctrl+S does not insert 's' into the text field
- Shortcut on parent node is matched when child is focused

**Dependencies:**
- REQ-INPUT-005 (modifier tracking)
- Existing event action dispatch

### REQ-INPUT-012: Tab Navigation

**Level:** MUST

**Statement:**
Pressing Tab while a target is focused MUST move focus to the next input-capable target ordered by `TabIndex`. Shift+Tab MUST move focus to the previous target. Fields without explicit TabIndex MUST be ordered last by tree position. Wrap-around at boundaries.

**Rationale:**
Tab navigation is the primary keyboard method for moving between input fields. The TabIndex pattern matches HTML conventions.

**Acceptance Criteria:**
- Tab moves focus from field A to field B when B has the next TabIndex
- Shift+Tab reverses direction
- Wrapping works: last field → Tab → first field
- Non-input nodes are skipped

**Dependencies:**
- REQ-INPUT-005 (modifiers for Shift detection)
- `dsl.WithTabIndex`

### REQ-INPUT-013: Async Event Channel

**Level:** MUST

**Statement:**
The `Driver` interface MUST expose a `Chan() <-chan Event` method. The frame loop MUST drain events from this channel alongside `Poll()` results. The channel MUST deliver: X11 clipboard `SelectionNotify` responses and IME composition events.

**Rationale:**
X11 selection protocol is inherently async (request→response). IME composition produces async events. Without an async channel, clipboard reads block the frame loop.

**Acceptance Criteria:**
- Clipboard `SelectionNotify` arrives through the channel and is processed in the same frame
- Channel is non-blocking drained (select with default)
- Platforms without async events return nil channel

**Dependencies:**
- REQ-INPUT-010 (X11 clipboard protocol)

### REQ-INPUT-014: IME Composition Events

**Level:** MUST

**Statement:**
The core event types MUST include `EventCompositionStart`, `EventCompositionUpdate`, and `EventCompositionEnd`. The pipeline MUST dispatch these to the focused target. `EventCompositionUpdate` MUST carry the composing text and the committed text. Platform adapter IME wiring is deferred, but the event pipeline MUST accept and route composition events.

**Rationale:**
IME support requires specific event types for composition state tracking. Defining the event contract now prevents API churn later.

**Acceptance Criteria:**
- Event types exist and are dispatchable through the pipeline
- Composition events carry composing text and committed text in their Data field
- Pipeline routes them to the focused target

**Dependencies:**
- REQ-INPUT-013 (async channel for IME events)

### REQ-INPUT-015: Input Validation

**Level:** MUST

**Statement:**
`input.Props` MUST carry a `Validate func(text string) error`. The pipeline MUST call `Validate` after every text mutation (via `ApplyEvent`). When `Validate` returns a non-nil error, the pipeline MUST set an error flag on the binding and the renderer MUST apply the error style (`WithValidationErrorStyle`) to the node. When `Validate` returns nil, the error flag MUST be cleared.

**Rationale:**
Form validation is a GUI baseline. A validation hook keeps the input package minimal while enabling arbitrary validation rules.

**Acceptance Criteria:**
- Setting `Validate: func(s string) error { if len(s) < 3 { return errors.New("too short") } }` shows error style when text is shorter than 3 characters
- Error style clears when text becomes valid
- `Required` field is enforced by a built-in validator

**Dependencies:**
- REQ-INPUT-007 (controlled model — Validate receives current text)
- REQ-INPUT-017 (error style rendering)

### REQ-INPUT-016: Disabled and Read-Only States

**Level:** MUST

**Statement:**
`input.Props` MUST carry `Disabled bool` and `ReadOnly bool`. When `Disabled` is true, the field MUST reject focus (click hit-test passes through to parent), reject all key events, and render in a dimmed style. When `ReadOnly` is true, the field MUST accept focus and selection but reject text mutation through `ApplyEvent`.

**Rationale:**
Disabled and read-only are standard form field states. Rejecting at the binding level ensures consistency regardless of how events reach the field.

**Acceptance Criteria:**
- Clicking a disabled field does not focus it (click goes to parent)
- Typing into a read-only field does not change text, but selection works
- Disabled field shows dimmed rendering

**Dependencies:**
- REQ-INPUT-001 (hit-test skip for disabled)
- Renderer conditional styles

### REQ-INPUT-017: Input Field Rendering

**Level:** MUST

**Statement:**
The headless and X11 renderers MUST render input fields with: placeholder text (dimmed) when text is empty and the field is not focused; a blinking cursor bar at the cursor position (visible when focused); selection background highlight over the selected range; error style when validation fails; focused style when the field has focus; hover style when the pointer is over the field; disabled/read-only dimmed styles.

**Rationale:**
Visual feedback is what makes an input field usable. Without it, the field is indistinguishable from static text.

**Acceptance Criteria:**
- Empty focused field shows placeholder text and blinking cursor
- Selected text range has a background highlight
- Error state shows a red border or background
- Disabled field appears grayed out

**Dependencies:**
- REQ-INPUT-004 (selection range for highlight)
- REQ-INPUT-015 (validation error flag)
- REQ-INPUT-001 (hover state for hover style)
- `RenderNode` fields: CursorPos, SelectionStart, SelectionEnd, Placeholder, HasFocus, Disabled, ReadOnly

### REQ-INPUT-018: Scroll Event Routing

**Level:** MUST

**Statement:**
Scroll events MUST be hit-tested. The pipeline MUST dispatch scroll events to the deepest scrollable ancestor of the hit target. Nodes MUST declare scrollability via `dsl.WithScrollable()`.

**Rationale:**
Scrollable containers are essential for content that exceeds the viewport. Central hit-testing avoids per-component scroll handling.

**Acceptance Criteria:**
- Scroll event over a child within a scrollable container is dispatched to the container
- Scroll event over a non-scrollable area is dispatched to the app (no-op if unhandled)
- Scroll events bubble from hit target to ancestors

**Dependencies:**
- REQ-INPUT-001 (hit-test infrastructure)
- `dsl.WithScrollable`

### REQ-INPUT-019: Context Menu Event

**Level:** MUST

**Statement:**
Right-click (button 3 press) MUST dispatch `EventContextMenu` to the hit target instead of `EventClick`. The event MUST bubble through parent targets. Components register context menu handlers via `dsl.WithOnContextMenu(action)`.

**Rationale:**
Right-click context menus are standard GUI interaction. Distinguishing the button in the event type prevents every handler from checking button numbers.

**Acceptance Criteria:**
- Right-click on a node dispatches EventContextMenu
- Left-click on the same node dispatches EventClick (unchanged behavior)
- EventContextMenu bubbles through parent chain

**Dependencies:**
- REQ-INPUT-002 (mouse button state for button discrimination)

### REQ-INPUT-020: Auto-Focus

**Level:** MUST

**Statement:**
Nodes marked with `dsl.WithAutoFocus()` MUST receive focus on the first frame where the hit region tree includes that node. The pipeline MUST track "first render" per target and auto-focus only once per node lifecycle.

**Rationale:**
The first input field in a form should auto-focus so users can start typing immediately without clicking.

**Acceptance Criteria:**
- Form with three input fields, first one has WithAutoFocus — first field is focused on render
- Subsequent frames do not re-trigger auto-focus

**Dependencies:**
- Existing `FocusManager`

### REQ-INPUT-021: Focus Push/Pop for Modals

**Level:** MUST

**Statement:**
`FocusManager` MUST support `Push()` to save the currently focused target and `Pop()` to restore it. Calling `Push()` when nothing is focused MUST save nil (Pop restores no-focus). Multiple Push calls MUST stack (Pop restores in LIFO order).

**Rationale:**
When a modal dialog opens, focus should move to the dialog and restore to the previous field on close.

**Acceptance Criteria:**
- Focus field A; Push(); Focus dialogField; Pop() — field A is focused again
- Multiple Push/Pop pairs restore correctly in LIFO order

**Dependencies:**
- Existing `FocusManager`

### REQ-INPUT-022: Pointer Coordinate Normalization

**Level:** MUST

**Statement:**
All pointer coordinates in `PointerEventData` MUST be surface-relative (0,0 = top-left of the renderable area). The X11 adapter MUST subtract window decoration border offsets before emitting events. Hit-test regions MUST be in the same coordinate space.

**Rationale:**
Coordinate mismatch between hit-test regions and pointer events causes silent click failures. This is a latent bug in the current implementation.

**Acceptance Criteria:**
- Click at pixel (100, 50) relative to the window content area hits the region at (100, 50)
- Golden tests and X11 parity tests pass with matching coordinate spaces

**Dependencies:**
- X11 adapter window decoration handling

### REQ-INPUT-023: InputSequence Test Builder

**Level:** MUST

**Statement:**
The `testkit` package MUST provide an `InputSequence` builder for constructing and injecting input event sequences into a test harness. It MUST support: pointer move, click, drag, key down/up, rune insertion, scroll, IME composition, and time advancement.

**Rationale:**
All new input features (hover, drag, selection, shortcuts, Tab navigation, clipboard) need deterministic integration tests. Manual event construction is verbose and error-prone.

**Acceptance Criteria:**
- `NewInputSequence().Move(100, 200).Click(1).Key('a', 0).Run(h)` fires pointer move, button press, and key down events
- Drag sequence synthesizes press→move→release
- Fake clock advances on Wait() calls

**Dependencies:**
- Existing `testkit.Harness`
- Existing fake clock

### REQ-INPUT-024: Event Injection API

**Level:** MUST

**Statement:**
The testkit driver MUST expose methods: `InjectPointer(x, y float64, button int)`, `InjectPointerMove(x, y float64)`, `InjectPointerUp(button int)`, `InjectKeyDown(key string, mods uint16)`, `InjectKeyUp(key string, mods uint16)`, `InjectRune(r rune, mods uint16)`, `InjectScroll(dx, dy float64)`. Each method MUST construct a `core.Event` with the correct type and data and append it to the poll queue.

**Rationale:**
The `InputSequence` builder depends on fine-grained event injection. These methods provide the atomic operations.

**Acceptance Criteria:**
- `InjectPointer` creates EventClick with PointerEventData at (x, y), given button
- `InjectRune` creates EventKeyDown with KeyEvent carrying the rune and modifiers
- Injected events appear in the driver's Poll() output

**Dependencies:**
- Existing testkit driver

### REQ-INPUT-025: Performance Budget Preservation

**Level:** MUST

**Statement:**
All input processing (hover hit-test, modifier tracking, shortcut matching, Tab navigation sort, drag dispatch) MUST execute within the existing 16.67ms frame budget and contribute no more than 1ms of additional UI work per frame.

**Rationale:**
REQ-032 mandates 60 FPS minimum. Input processing is per-frame work — it must be negligible.

**Acceptance Criteria:**
- Existing performance tests continue to pass
- Hover hit-test reuses existing hit-test (one additional call per EventPointer)
- Tab navigation sort is O(n log n) only on Tab key press (not every frame)

**Dependencies:**
- REQ-032 (existing performance requirement)

## Validation and Error Behavior

| Input / Action | Invalid Condition | Expected Behavior |
|---|---|---|
| ApplyEvent | evt.Type != EventKeyDown | Return false, no state change |
| ApplyEvent | evt.Data not KeyEvent | Return false, no state change |
| ApplyEvent | Props.Disabled == true | Return false, no state change |
| ApplyEvent | Props.ReadOnly == true and mutation | Return false, allow cursor/selection |
| ApplyEvent | MaxLength exceeded | Return false, no insertion |
| ApplyEvent | Backspace at cursor=0 | Return false, no state change |
| ApplyEvent | Delete at cursor=len(text) | Return false, no state change |
| ApplyEvent | Arrow at boundary | No state change, no error |
| Validate | Returns error | Error style applied to node, text still committed |
| Clipboard.Read | Selection timeout | Return empty string + error, paste is no-op |
| Clipboard.Read | No selection owner | Return empty string + error, paste is no-op |
| Clipboard.Write | Cannot claim ownership | Return error, copy/cut silently fails |
| Tab navigation | No input-capable regions | No-op, no focus change |
| Tab navigation | Focused target not in hit regions | Focus first input-capable target |
| Shortcut match | No matching shortcut | Key dispatched to ApplyEvent normally |
| Drag | Pointer leaves window during drag | Keep dragTarget, dispatch EventDrag with last known coordinates |
| Drag | All buttons released | Clear dragTarget, dispatch EventDragEnd |
| SetCursor | Unsupported cursor shape | Degrade to CursorArrow silently |
| Auto-focus | No node has WithAutoFocus | No auto-focus, user must click |
| Push/Pop | Pop with empty stack | No-op |
| WithTabIndex | Negative index | Treated as 0 |
| WithShortcut | Invalid action ID format | Ignored (no panic) |

## Edge Cases

| Case | Expected Behavior | Related Requirement |
|---|---|---|
| Pointer moves from child to parent in same frame | Enter dispatched to common ancestor, leave to child | REQ-INPUT-001 |
| Drag starts, pointer moves outside window, button released outside | EventDragEnd dispatched on button release regardless of pointer position | REQ-INPUT-002 |
| Selection start > selection end | Normalized by ApplyEvent (min/max) | REQ-INPUT-004 |
| Shift held, Arrow key, then Shift released, Arrow key | Selection set during Shift+Arrow, cleared on first unmodified Arrow | REQ-INPUT-004, REQ-INPUT-005 |
| Ctrl held during rune key press | Rune not inserted; if shortcut matches, shortcut fires | REQ-INPUT-005, REQ-INPUT-011 |
| Key event with Ctrl+Shift+'a' | Rune = 'A', modifiers = Ctrl\|Shift | REQ-INPUT-005, REQ-INPUT-006 |
| Text field resized while dragging selection | Selection coordinates clamped to new text length | REQ-INPUT-004 |
| Paste text larger than MaxLength | Text truncated to fit MaxLength | REQ-INPUT-009 |
| Multiple Tab press while no input-capable fields exist | No-op each time | REQ-INPUT-012 |
| Tab with no focused target | Focus first input-capable target | REQ-INPUT-012 |
| Two shortcuts with same key+mods on different ancestors | First match in parent chain wins | REQ-INPUT-011 |
| Clipboard Read during frame (async) | Non-blocking: if data not ready, event queued for next frame | REQ-INPUT-010, REQ-INPUT-013 |
| Validate returns error on initial empty text with Required | Error shown immediately (not just on blur) | REQ-INPUT-015 |
| Disabled field is the only one with AutoFocus | No auto-focus occurs | REQ-INPUT-016, REQ-INPUT-020 |
| Right-click on disabled field | EventContextMenu dispatched to parent (disabled field skipped in hit-test) | REQ-INPUT-016, REQ-INPUT-019 |
| Zero-width input field | Rendered at minimum 1px width; cursor drawn at edge | REQ-INPUT-017 |
| Cursor at end of text, text wider than field | Cursor drawn at right edge (text scrolls within field logically) | REQ-INPUT-017 |
| IME composition event with no focused target | Event dropped | REQ-INPUT-014 |
| Switch from focused to disabled field during same frame | Blur dispatched to old, new field not focused | REQ-INPUT-016 |
| Primary selection paste (middle-click) and clipboard paste (Ctrl+V) in sequence | Both work independently through respective selections | REQ-INPUT-009, REQ-INPUT-010 |
| Pointer event with coordinates outside any hit region | Clear hoveredTarget, dispatch leave if previously hovering | REQ-INPUT-001 |

## Acceptance Criteria Summary

- [ ] Moving pointer over an InputField dispatches EventPointerEnter and changes cursor to I-beam
- [ ] Moving pointer off the field dispatches EventPointerLeave and restores arrow cursor
- [ ] Click-drag over an InputField selects text from click to release point
- [ ] Typing characters inserts at cursor, updates external string pointer
- [ ] Shift+'a' produces 'A', Ctrl+'a' selects all text
- [ ] Backspace, Delete, Home, End, Arrow keys, Ctrl+Arrow word navigation all work
- [ ] Ctrl+C copies selected text to X11 clipboard
- [ ] Ctrl+V pastes clipboard text at cursor
- [ ] Ctrl+X cuts selected text
- [ ] Middle-click pastes PRIMARY selection
- [ ] Tab cycles focus forward through fields in TabIndex order
- [ ] Shift+Tab cycles focus backward
- [ ] Ctrl+S registered via WithShortcut dispatches "app:save" action
- [ ] Validate func returning error shows error style on the field
- [ ] Disabled field rejects focus and clicks pass through to parent
- [ ] Read-only field allows focus and selection but rejects text mutation
- [ ] Empty focused field shows placeholder text and blinking cursor
- [ ] Selected text range shows background highlight in renderer
- [ ] Right-click dispatches EventContextMenu instead of EventClick
- [ ] WithAutoFocus field gets focus on first render
- [ ] Push/Pop on FocusManager saves/restores focus for modal dialogs
- [ ] Scroll event is dispatched to the deepest scrollable ancestor
- [ ] InputSequence builder can synthesize click, drag, key, scroll, and composition sequences
- [ ] X11 clipboard SelectionNotify arrives through async event channel
- [ ] Performance tests continue to pass within budget
- [ ] All features work identically in headless and X11 renderers

## Traceability Notes

| Design Decision (Q#) | Mapped Requirement(s) |
|---|---|
| Q1 (hover tracking) | REQ-INPUT-001, REQ-INPUT-003 |
| Q2 (selection) | REQ-INPUT-004, REQ-INPUT-009, REQ-INPUT-017 |
| Q3 (modifiers) | REQ-INPUT-005, REQ-INPUT-011 |
| Q4 (keysym) | REQ-INPUT-006 |
| Q5 (Tab navigation) | REQ-INPUT-012 |
| Q6 (submit app-level) | Out of scope |
| Q7 (focused style/cursor blink) | REQ-INPUT-017 |
| Q8 (scroll routing) | REQ-INPUT-018 |
| Q9 (drag capture) | REQ-INPUT-002 |
| Q10 (event injection) | REQ-INPUT-023, REQ-INPUT-024 |
| Q11 (cursor shape) | REQ-INPUT-003 |
| Q12 (context menu) | REQ-INPUT-019 |
| Q13 (rendering input) | REQ-INPUT-017 |
| Q14 (controlled model) | REQ-INPUT-007 |
| Q15 (validation) | REQ-INPUT-015 |
| Q16 (IME events) | REQ-INPUT-014 |
| Q17 (InputSequence) | REQ-INPUT-023 |
| Q18 (X11 clipboard) | REQ-INPUT-009, REQ-INPUT-010 |
| Q19 (shortcuts) | REQ-INPUT-011 |
| Q20 (editing keys) | REQ-INPUT-008 |
| Q21 (textarea skip) | Out of scope |
| Q22 (async channel) | REQ-INPUT-013 |
| Q23 (button bitmask) | REQ-INPUT-002 |
| Q24 (key repeat app-level) | Out of scope |
| Q25 (disabled/read-only) | REQ-INPUT-016 |
| Q26 (undo app-level) | Out of scope |
| Q27 (coordinate space) | REQ-INPUT-022 |
| Q28 (DSL signature) | REQ-INPUT-007 |
| Q29 (auto-focus/modal) | REQ-INPUT-020, REQ-INPUT-021 |

## Open Questions

| Question | Why It Matters | Recommended Answer |
|---|---|---|
| Should `CursorPos` on RenderNode be byte offset or rune offset? | Affects cursor rendering for multi-byte UTF-8 text. The renderer draws per-glyph, so rune offset is needed. Byte offset is what string indexing produces. | Use rune offset. Convert `*cursorPtr` from rune index to byte offset when writing to `*textPtr`, and store rune position in `RenderNode.CursorPos`. Or: `ApplyEvent` works in byte offsets internally and the DSL converts to rune offset for rendering. The component stores byte offsets. |
| Should selection on disabled field be possible? | "Disabled" means "not interactive." Selection is an interaction. | No — disabled fields reject all interaction including selection. Read-only fields allow selection. |
