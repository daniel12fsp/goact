package core

import (
	"fmt"
	"os"
	"sort"
	"time"

	"toolkit/cursor"
	"toolkit/layout"
	"toolkit/render"
)

// EventPipeline centralizes click/focus/key/input/change routing.
//
// Each frame tick: drain events from driver, process through pipeline,
// mark runtime dirty if handled, update hit regions after layout.
type EventPipeline struct {
	fm               *FocusManager
	disp             *Dispatcher
	regions          []HitResult     // last layout hit-region map
	onRenderDirty    func()          // callback to mark runtime dirty
	onInputActivity  func()          // callback for focused input text/cursor/selection changes
	driver           Driver          // platform driver for cursor changes
	mouse            MouseState      // pointer state (hover, drag, buttons)
	mods             ModifierState   // held modifier key state
	autoFocusTargets map[Target]bool // targets that have already been auto-focused
	autoFocusReqs    map[Target]bool // auto-focus requests (set by caller from render tree)
	disabledTargets  map[Target]bool // targets that are disabled
	clipboard        Clipboard       // platform clipboard for Ctrl+C/V/X
	diagTrace        func(string)    // nil == diagnostics off
}

// MouseState tracks pointer state across the event pipeline.
// hovered is the most recent hit result from pointer hit-testing;
// nil means no target is under the pointer.
// dragActive is true once at least one EventDrag has been dispatched.
type MouseState struct {
	hovered            *HitResult
	buttons            uint8
	dragTarget         Target
	dragStartX         float64
	dragStartY         float64
	dragLastX          float64
	dragLastY          float64
	dragActive         bool
	pressedTarget      Target             // target under pointer when button was pressed
	pressedInstanceKey render.InstanceKey // render node under pointer when button was pressed

	// Double/triple-click tracking.
	lastClickTarget Target
	lastClickTime   time.Time
	lastClickX      float64
	lastClickY      float64
	clickCount      int

	// Input field drag-selection tracking.
	inputDragAnchor  int
	inputDragTarget  Target
	inputDragOriginX float64 // field rect X origin for coordinate→offset mapping
	inputDragOriginY float64 // field rect Y origin
}

// NewEventPipeline creates an EventPipeline backed by a FocusManager
// and a Dispatcher.
func NewEventPipeline() *EventPipeline {
	return &EventPipeline{
		fm:               NewFocusManager(),
		disp:             NewDispatcher(),
		autoFocusTargets: make(map[Target]bool),
		autoFocusReqs:    make(map[Target]bool),
		disabledTargets:  make(map[Target]bool),
	}
}

// SetDiagnosticsTrace registers a callback for diagnostic trace lines.
// Pass nil to disable. When set, [pipeline] trace lines are sent to the
// callback instead of stderr. Also propagates to the internal FocusManager.
func (ep *EventPipeline) SetDiagnosticsTrace(fn func(string)) {
	ep.diagTrace = fn
	ep.fm.diagTrace = fn
}

func (ep *EventPipeline) tracef(format string, args ...any) {
	if ep.diagTrace != nil {
		ep.diagTrace(fmt.Sprintf(format, args...))
	}
}

// SetDirtyCallback sets a callback invoked when an event handler triggers
// a state change that should cause a re-render.
func (ep *EventPipeline) SetDirtyCallback(fn func()) {
	ep.onRenderDirty = fn
}

// SetInputActivityCallback sets a callback invoked when focused input text,
// cursor, or selection state changes. It is separate from EventChange because
// cursor-only movement is UI-affecting but not a text mutation.
func (ep *EventPipeline) SetInputActivityCallback(fn func()) {
	ep.onInputActivity = fn
}

func (ep *EventPipeline) notifyInputActivity() {
	if ep.onInputActivity != nil {
		ep.onInputActivity()
	}
}

// SetDriver sets the platform driver used for cursor changes.
// May be nil in headless mode.
func (ep *EventPipeline) SetDriver(d Driver) {
	ep.driver = d
}

// SetClipboard sets the clipboard adapter for Ctrl+C/V/X operations.
// May be nil in headless mode (clipboard operations become no-ops).
func (ep *EventPipeline) SetClipboard(c Clipboard) {
	ep.clipboard = c
}

// UpdateTree must be called after every layout pass. It provides the
// pipeline with the current set of hit regions and handles focus
// disappearance.
func (ep *EventPipeline) UpdateTree(regions []HitResult) {
	// Check if focused target still has an enabled region.
	active := make(map[Target]bool, len(regions))
	for _, r := range regions {
		if r.Target != nil && !ep.disabledTargets[r.Target] {
			active[r.Target] = true
		}
	}
	ep.fm.HandleDisappearance(active)

	// Remove autoFocusTargets entries for targets that disappeared.
	for t := range ep.autoFocusTargets {
		if !active[t] {
			delete(ep.autoFocusTargets, t)
		}
	}

	// Auto-focus: first compatible (non-disabled) requested node in region order.
	autoFocusReqsCount := 0
	for t := range ep.autoFocusReqs {
		if t != nil {
			autoFocusReqsCount++
		}
	}
	ep.tracef("[pipeline] UpdateTree regions=%d autoFocusReqs=%d", len(regions), autoFocusReqsCount)
	for _, r := range regions {
		if r.Target == nil {
			continue
		}
		if !ep.autoFocusReqs[r.Target] {
			continue // not requested for auto-focus
		}
		if ep.autoFocusTargets[r.Target] {
			ep.tracef("[pipeline] UpdateTree auto-focus SKIP already_focused target=%s", r.Target.NodeIdentity())
			continue // already auto-focused in a prior frame
		}
		if ep.disabledTargets[r.Target] {
			continue // disabled targets cannot receive focus
		}
		ep.fm.Focus(r.Target)
		ep.autoFocusTargets[r.Target] = true
		ep.tracef("[pipeline] UpdateTree auto-focus OK target=%s", r.Target.NodeIdentity())
		break // first matching node wins
	}

	ep.regions = regions
}

// Process drains platform events through the pipeline: hit-test clicks,
// route focus/blur, dispatch keys to the focused target, apply input
// bindings, emit EventChange, and mark dirty as needed.
//
// Returns true if at least one event caused a state change (dirty).
func (ep *EventPipeline) Process(events []Event, app Target) bool {
	handled := false

	for _, evt := range events {
		switch evt.Type {
		case EventClick:
			if ep.handleClick(evt, app) {
				handled = true
			}

		case EventKeyDown:
			if ep.handleKeyDown(evt) {
				handled = true
			}

		case EventKeyUp:
			ep.handleKeyUp(evt)

		case EventScroll:
			if ep.handleScroll(evt, app) {
				handled = true
			}

		case EventFocus:
			// Platform window regained focus — restore last known focus.
			ep.tracef("[pipeline] Process EventFocus platform_focus")
			ep.fm.PlatformFocus()

		case EventBlur:
			// Platform window lost focus — save and clear intra-app focus.
			ep.tracef("[pipeline] Process EventBlur platform_blur")
			ep.fm.PlatformBlur()

		case EventClose:
			app.HandleEvent(evt)
			handled = true

		case EventPointer:
			if ep.handlePointer(evt) {
				handled = true
			}

		case EventCompositionStart, EventCompositionUpdate, EventCompositionEnd:
			if focused := ep.fm.Focused(); focused != nil {
				focused.HandleEvent(evt)
			}

		default:
			// Other events (resize, scroll, pointer) go directly to app.
			app.HandleEvent(evt)
		}
	}

	if handled && ep.onRenderDirty != nil {
		ep.onRenderDirty()
	}

	return handled
}

func (ep *EventPipeline) handleClick(evt Event, app Target) bool {
	// Extract pointer coordinates.
	pd, ok := evt.Data.(PointerEventData)
	if !ok {
		return false
	}

	// Hit-test.
	hit := HitTest(pd.X, pd.Y, ep.regions)
	if hit == nil {
		diagEventPipelineClickMiss(pd, len(ep.regions))
		wasFocused := ep.fm.Focused() != nil
		ep.fm.Blur()
		return wasFocused
	}
	diagEventPipelineClickHit(pd, hit)

	// Disabled target: click clears focus and passes through (no action).
	if ep.disabledTargets[hit.Target] {
		wasFocused := ep.fm.Focused() != nil
		ep.fm.Blur()
		return wasFocused
	}

	// Button 3 (right-click): dispatch EventContextMenu, no drag/focus routing.
	if pd.Button == 3 {
		ctxEvt := Event{
			Type: EventContextMenu,
			Data: pd,
		}
		ep.disp.DispatchClick(ctxEvt, hit)

		// Also forward to the app as contextmenu with string action data.
		app.HandleEvent(Event{
			Type: EventContextMenu,
			Data: string(hit.Region.Action),
		})
		return true
	}

	// Pointer focus: focus the topmost focusable hit, otherwise blur.
	// Exception: clicking an action region (button, arrow, etc.) preserves
	// existing focus — it should not steal keyboard focus from the parent.
	// Also: clicking inert content within the already-focused target
	// preserves focus (so Tab/arrows keep working after a click).
	if pd.Button == 1 {
		ep.updateFocusForClick(hit)
	}

	// Double/triple-click tracking (button 1 only).
	if pd.Button == 1 {
		now := time.Now()
		dist := abs(pd.X-ep.mouse.lastClickX) + abs(pd.Y-ep.mouse.lastClickY)
		if ep.mouse.lastClickTarget == hit.Target &&
			now.Sub(ep.mouse.lastClickTime) <= doubleClickWindow &&
			dist <= doubleClickDist {
			ep.mouse.clickCount++
		} else {
			ep.mouse.clickCount = 1
		}
		ep.mouse.lastClickTarget = hit.Target
		ep.mouse.lastClickTime = now
		ep.mouse.lastClickX = pd.X
		ep.mouse.lastClickY = pd.Y
	}

	// Drag capture: on button press, set drag state and buttons bitmask.
	// Button bit convention: bit 0=button1, bit 1=button2, bit 2=button3.
	// No EventDrag is dispatched here; the first EventPointer with a held
	// button triggers the initial EventDrag (D005: no EventDragStart).
	if pd.Button >= 1 {
		if ep.mouse.buttons == 0 {
			ep.mouse.dragTarget = hit.Target
			ep.mouse.pressedTarget = hit.Target
			ep.mouse.pressedInstanceKey = hit.Region.InstanceKey
			ep.mouse.dragStartX = pd.X
			ep.mouse.dragStartY = pd.Y
			ep.mouse.dragLastX = pd.X
			ep.mouse.dragLastY = pd.Y
			ep.mouse.dragActive = false
		}
		ep.mouse.buttons |= 1 << (pd.Button - 1)
	}

	// Input field routing: if the hit region has an input binding,
	// place cursor at click position and handle double/triple-click.
	if hit.Region.InputBinding != nil {
		if ib, ok := hit.Region.InputBinding.(InputBinding); ok {
			ep.fm.FocusVisibleTarget(hit.Target, hit.Region.FocusVisibleOnPointer)
			before := snapshotInputPosition(ib)
			ep.handleInputClick(ib, hit, pd)
			after := snapshotInputPosition(ib)
			if inputPositionChanged(before, after) {
				ep.notifyInputActivity()
			}
		}
	}

	// Dispatch the action event.
	actionEvt := Event{
		Type: EventClick,
		Data: ActionEventData{
			Action:   hit.Region.Action,
			Original: evt,
		},
	}
	ep.disp.DispatchClick(actionEvt, hit)

	// Also forward to the app.
	actionStr := string(hit.Region.Action)
	appDispatch := Event{
		Type: EventClick,
		Data: actionStr,
	}
	app.HandleEvent(appDispatch)

	return true
}

func (ep *EventPipeline) updateFocusForClick(hit *HitResult) {
	switch {
	case hit.Region.Focusable || hit.Region.InputBinding != nil:
		ep.fm.FocusVisibleTarget(hit.Target, hit.Region.FocusVisibleOnPointer)
		ep.tracef("[pipeline] handleClick focus SET target=%s", hit.Target.NodeIdentity())
	case hit.Region.Action == "":
		// Clicking inert content blurs only when clicking outside
		// the currently focused target.
		if ep.fm.Focused() != nil && ep.fm.Focused() != hit.Target {
			ep.fm.Blur()
			ep.tracef("[pipeline] handleClick focus BLUR (no action, not focusable)")
			return
		}
		ep.tracef("[pipeline] handleClick focus KEEP (inert within focused target=%s)", hit.Target.NodeIdentity())
	default:
		ep.tracef("[pipeline] handleClick focus KEEP (action=%q target=%s)", hit.Region.Action, hit.Target.NodeIdentity())
	}
}

func diagEventPipelineClickMiss(pd PointerEventData, regions int) {
	if os.Getenv("TOOLKIT_DIAG_EVENTS") == "" {
		return
	}
	fmt.Fprintf(os.Stderr, "DIAG layer=event-pipeline adapter=%s branch=click-hit event=skip reason=no-hit x=%.1f y=%.1f button=%d regions=%d\n", pd.Source, pd.X, pd.Y, pd.Button, regions)
}

func diagEventPipelineClickHit(pd PointerEventData, hit *HitResult) {
	if os.Getenv("TOOLKIT_DIAG_EVENTS") == "" || hit == nil {
		return
	}
	target := "<nil>"
	if hit.Target != nil {
		target = hit.Target.NodeIdentity()
	}
	r := hit.Region.Rect
	fmt.Fprintf(os.Stderr, "DIAG layer=event-pipeline adapter=%s branch=click-hit event=enter x=%.1f y=%.1f button=%d action=%s target=%s rect=%.1f,%.1f,%.1f,%.1f z=%d\n", pd.Source, pd.X, pd.Y, pd.Button, hit.Region.Action, target, r.X, r.Y, r.Width, r.Height, hit.Region.Z)
}

func (ep *EventPipeline) handleKeyDown(evt Event) bool {
	// Update modifier state and attach current bitmask to event data.
	keyData := ep.updateModifiers(evt)
	if keyData == nil {
		return false
	}

	// Re-wrap event with updated key data (carries latest modifier bitmask).
	evt.Data = *keyData

	ep.tracef("[pipeline] handleKeyDown key=%q rune=%c mod=0x%x ctrl=%v",
		keyData.Key, keyData.Rune, keyData.Modifiers, keyData.Modifiers&CtrlMask != 0)

	// Tab navigation: plain Tab/Shift+Tab moves focus between
	// input-capable hit regions ordered by TabIndex.
	if keyData.Key == "Tab" && (keyData.Modifiers&CtrlMask) == 0 {
		if ep.handleTabNavigation() {
			return true
		}
		// Nothing to navigate to, or single region already focused:
		// make focus visible and fall through to dispatch.
		if focused := ep.fm.Focused(); focused != nil {
			ep.fm.FocusVisibleTarget(focused, true)
		}
	}

	focused := ep.fm.Focused()
	if focused == nil {
		ep.tracef("[pipeline] handleKeyDown DROP no focused target")
		return false
	}
	ep.tracef("[pipeline] handleKeyDown focused=%s", focused.NodeIdentity())

	// Shortcut matching: walk parent chain, check EventActions for shortcut keys.
	// First match wins. Matched shortcuts suppress ApplyEvent dispatch.
	if ep.handleShortcut(evt) {
		return true
	}

	// Clipboard shortcuts (Ctrl+C/V/X): after custom shortcut matching, before ApplyEvent.
	if ep.handleClipboardShortcut(keyData, focused) {
		return true
	}

	// Apply key to any input binding associated with the focused target.
	var binding InputBinding
	var bindingHit *HitResult
	for i := range ep.regions {
		r := &ep.regions[i]
		if r.Target == focused && r.Region.InputBinding != nil {
			if ib, ok := r.Region.InputBinding.(InputBinding); ok {
				binding = ib
				bindingHit = r
				break
			}
		}
	}

	inputHandled := false
	if binding != nil {
		before := snapshotInputPosition(binding)
		textChanged := binding.ApplyEvent(evt)
		after := snapshotInputPosition(binding)
		positionChanged := inputPositionChanged(before, after)
		inputHandled = textChanged || positionChanged
		if inputHandled {
			ensureCursorVisibleForHit(binding, bindingHit)
			ep.notifyInputActivity()
		}

		if textChanged {
			binding.ResetChanged()

			// Dispatch EventChange to the focused target only for text mutations.
			changeEvt := Event{
				Type:   EventChange,
				Target: focused,
			}
			focused.HandleEvent(changeEvt)
		}
		// Read validation error — already set on binding during ApplyEvent.
		// The renderer reads it via the HitRegion.InputBinding field (TASK-021).
		if vb, ok := binding.(interface{ ValidationError() error }); ok {
			if verr := vb.ValidationError(); verr != nil {
				// Error already stored on binding via ApplyEvent.
				_ = verr
			}
		}
	}

	// Dispatch the key event to focused target.
	ep.disp.DispatchKey(evt, focused)

	return inputHandled
}

type inputPositionSnapshot struct {
	hasCursor    bool
	cursor       int
	hasSelection bool
	selStart     int
	selEnd       int
}

func snapshotInputPosition(binding InputBinding) inputPositionSnapshot {
	snap := inputPositionSnapshot{selStart: -1, selEnd: -1}
	if cr, ok := binding.(interface{ Cursor() int }); ok {
		snap.hasCursor = true
		snap.cursor = cr.Cursor()
	}
	if sr, ok := binding.(interface{ SelectionRange() (int, int) }); ok {
		snap.hasSelection = true
		snap.selStart, snap.selEnd = sr.SelectionRange()
	}
	return snap
}

func inputPositionChanged(before, after inputPositionSnapshot) bool {
	if before.hasCursor && after.hasCursor && before.cursor != after.cursor {
		return true
	}
	if before.hasSelection && after.hasSelection {
		return before.selStart != after.selStart || before.selEnd != after.selEnd
	}
	return false
}

// handleShortcut walks the parent chain starting from the focused target,
// checking each node's EventActions for a shortcut matching the given key
// and modifier bitmask. The first match wins: the action is dispatched as
// an EventClick with the action ID as string Data.
// Returns true if a shortcut matched (suppressing ApplyEvent dispatch).
func (ep *EventPipeline) handleShortcut(evt Event) bool {
	keyData, ok := evt.Data.(KeyEventData)
	if !ok {
		return false
	}

	// Derive key name: prefer explicit Key field, fall back to Rune.
	keyName := keyData.Key
	if keyName == "" && keyData.Rune != 0 {
		keyName = string(keyData.Rune)
	}
	if keyName == "" {
		return false
	}

	mods := keyData.Modifiers
	shortcutKey := fmt.Sprintf("shortcut:%s:%d", keyName, mods)

	// Walk from focused target up through dispatcher parents.
	for t := ep.fm.Focused(); t != nil; t = ep.disp.Parent(t) {
		target := t
		// Find this target in the regions slice to access its EventActions.
		for _, r := range ep.regions {
			if r.Target == target {
				if r.Region.EventActions == nil {
					break
				}
				if action, found := r.Region.EventActions[shortcutKey]; found {
					// Match! Dispatch action to this target as an EventClick.
					target.HandleEvent(Event{
						Type: EventClick,
						Data: string(action),
					})
					return true
				}
				break
			}
		}
	}

	return false
}

// handleKeyUp processes a key-up event: updates modifier state.
func (ep *EventPipeline) handleKeyUp(evt Event) {
	keyData, ok := evt.Data.(KeyEventData)
	if !ok {
		return
	}
	ep.clearModifier(keyData.Key)

	focused := ep.fm.Focused()
	if focused != nil {
		ep.disp.DispatchKey(evt, focused)
	}
}

// handleTabNavigation moves focus among focusable hit regions in TabIndex
// order. Plain Tab moves forward, Shift+Tab moves backward. Wrap-around at
// boundaries. Returns true if focus was moved (Tab handled).
func (ep *EventPipeline) handleTabNavigation() bool {
	type focusableRegion struct {
		target Target
		tabIdx int
	}
	var inputs []focusableRegion
	for _, r := range ep.regions {
		if (r.Region.Focusable || r.Region.InputBinding != nil) && !ep.disabledTargets[r.Target] {
			inputs = append(inputs, focusableRegion{r.Target, r.Region.TabIndex})
		}
	}
	if len(inputs) == 0 {
		return false
	}

	// Sort by TabIndex ascending. Unset TabIndex (-1) sorted last.
	// Stable sort preserves slice order for equal TabIndex values.
	sort.SliceStable(inputs, func(i, j int) bool {
		ti, tj := inputs[i].tabIdx, inputs[j].tabIdx
		if ti == -1 {
			return false
		}
		if tj == -1 {
			return true
		}
		return ti < tj
	})

	// Find index of currently focused target in sorted list.
	focused := ep.fm.Focused()
	idx := -1
	for i, in := range inputs {
		if in.target == focused {
			idx = i
			break
		}
	}

	// Determine direction from current modifier state.
	shift := (ep.mods.Bits() & ShiftMask) != 0

	if idx == -1 {
		// Focused target not in input list: focus first.
		ep.fm.FocusVisibleTarget(inputs[0].target, true)
		return true
	}

	n := len(inputs)
	if shift {
		idx = (idx - 1 + n) % n
	} else {
		idx = (idx + 1) % n
	}
	// When there is only one tabbable region and it is already focused,
	// navigation is a no-op — do not consume the event so the app can
	// use Tab for its own purposes (e.g. chunk navigation).
	if inputs[idx].target == focused && len(inputs) == 1 {
		return false
	}
	ep.fm.FocusVisibleTarget(inputs[idx].target, true)
	return true
}

// handleScroll processes a scroll event: hit-tests coordinates, checks
// for inline scroll actions, finds scrollable ancestors, and dispatches.
func (ep *EventPipeline) handleScroll(evt Event, app Target) bool {
	pd, ok := evt.Data.(PointerEventData)
	if !ok {
		return false
	}

	// Convert X11 scroll button (4/5/6/7) to dx/dy delta.
	dx, dy := scrollButtonDelta(pd.Button)
	if dx == 0 && dy == 0 {
		return false
	}

	// Hit-test to find the target under the scroll coordinates.
	hit := HitTest(pd.X, pd.Y, ep.regions)

	// Check for inline scroll actions on the hit region.
	if ep.dispatchScrollAction(hit, dy) {
		return true
	}

	// Walk parent chain from hit target to find first scrollable ancestor.
	var scrollableTarget Target
	var scrollAxis int // 0=ScrollNone

	if hit != nil {
		for t := hit.Target; t != nil; t = ep.disp.Parent(t) {
			found := false
			for _, r := range ep.regions {
				if r.Target == t && r.Region.ScrollAxis != int(layout.ScrollNone) {
					scrollableTarget = t
					scrollAxis = r.Region.ScrollAxis
					found = true
					break
				}
			}
			if found {
				break
			}
		}
	}

	// Filter dx/dy by scroll axis.
	switch layout.ScrollAxis(scrollAxis) {
	case layout.ScrollVertical:
		dx = 0
	case layout.ScrollHorizontal:
		dy = 0
	case layout.ScrollNone, layout.ScrollBoth:
	}

	// Zero delta after filtering: no-op.
	if dx == 0 && dy == 0 {
		return false
	}

	if scrollableTarget != nil {
		scrollEvt := Event{
			Type: EventScroll,
			Data: DragEventData{DX: float64(dx), DY: float64(dy)},
		}
		ep.disp.DispatchScroll(scrollEvt, scrollableTarget)
		return true
	}

	// No scrollable ancestor: dispatch raw event to app as fallback.
	app.HandleEvent(evt)
	return false
}

// updateModifiers checks if the event key is a modifier and updates the
// modifier state accordingly. It then attaches the current bitmask to
// the key event data and returns it. Returns nil if event data is invalid.
func (ep *EventPipeline) updateModifiers(evt Event) *KeyEventData {
	keyData, ok := evt.Data.(KeyEventData)
	if !ok {
		return nil
	}

	switch keyData.Key {
	case KeyShiftLeft, KeyShiftRight:
		ep.mods.shift = true
	case KeyControlLeft, KeyControlRight:
		ep.mods.ctrl = true
	case KeyAltLeft, KeyAltRight:
		ep.mods.alt = true
	case KeyMetaLeft, KeyMetaRight:
		ep.mods.meta = true
	}

	keyData.Modifiers = ep.mods.Bits()
	return &keyData
}

// clearModifier clears the modifier bit for the given key name.
func (ep *EventPipeline) clearModifier(key string) {
	switch key {
	case KeyShiftLeft, KeyShiftRight:
		ep.mods.shift = false
	case KeyControlLeft, KeyControlRight:
		ep.mods.ctrl = false
	case KeyAltLeft, KeyAltRight:
		ep.mods.alt = false
	case KeyMetaLeft, KeyMetaRight:
		ep.mods.meta = false
	}
}

// handlePointer processes a raw pointer event: hit-tests current regions,
// dispatches EventPointerEnter/Leave on hover changes, updates the
// platform cursor, and handles input-field drag selection.
func (ep *EventPipeline) handlePointer(evt Event) bool {
	pd, ok := evt.Data.(PointerEventData)
	if !ok {
		return false
	}

	hit := HitTest(pd.X, pd.Y, ep.regions)

	oldPressedTarget := ep.mouse.pressedTarget
	oldPressedKey := ep.mouse.pressedInstanceKey

	var oldTarget Target
	var oldKey render.InstanceKey
	if ep.mouse.hovered != nil {
		oldTarget = ep.mouse.hovered.Target
		oldKey = ep.mouse.hovered.Region.InstanceKey
	}

	var newTarget Target
	var newKey render.InstanceKey
	if hit != nil {
		newTarget = hit.Target
		newKey = hit.Region.InstanceKey
	}

	targetChanged := newTarget != oldTarget
	hoverChanged := targetChanged || newKey != oldKey
	if hoverChanged {
		if targetChanged && oldTarget != nil {
			oldTarget.HandleEvent(Event{Type: EventPointerLeave, Target: oldTarget})
		}
		if targetChanged && newTarget != nil {
			newTarget.HandleEvent(Event{Type: EventPointerEnter, Target: newTarget})
		}
		if ep.driver != nil {
			shape := cursor.Arrow
			if hit != nil && hit.Region.CursorShape != 0 {
				shape = hit.Region.CursorShape
			}
			if err := ep.driver.SetCursor(shape); err != nil {
				_ = err
			}
		}
	}

	ep.mouse.hovered = hit

	ep.handleInputDragSelection(hit, pd)
	ep.handleDragMovement(pd)
	pressedChanged := oldPressedTarget != ep.mouse.pressedTarget || oldPressedKey != ep.mouse.pressedInstanceKey
	return hoverChanged || pressedChanged
}

func (ep *EventPipeline) handleInputDragSelection(hit *HitResult, pd PointerEventData) {
	if ep.mouse.buttons == 0 || ep.mouse.inputDragTarget == nil ||
		hit == nil || hit.Target != ep.mouse.inputDragTarget ||
		hit.Region.InputBinding == nil {
		return
	}
	ib, ok := hit.Region.InputBinding.(InputBinding)
	if !ok {
		return
	}
	scroll := updateDragScrollOffset(ib, hit, pd.X)
	xPx := pd.X - ep.mouse.inputDragOriginX + float64(scroll)
	advances := IntsToFloat64s(hit.Region.GlyphAdvances)
	offset := ClosestRuneOffset(xPx, "", advances)
	if tb, ok2 := ib.(interface{ Text() string }); ok2 {
		offset = ClosestRuneOffset(xPx, tb.Text(), advances)
	}
	before := snapshotInputPosition(ib)
	ib.SetCursorAndSelection(offset, ep.mouse.inputDragAnchor, offset)
	ensureCursorVisibleForHit(ib, hit)
	after := snapshotInputPosition(ib)
	if inputPositionChanged(before, after) {
		ep.notifyInputActivity()
	}
	if ep.onRenderDirty != nil {
		ep.onRenderDirty()
	}
}

func (ep *EventPipeline) handleDragMovement(pd PointerEventData) {
	if ep.mouse.buttons == 0 || ep.mouse.dragTarget == nil {
		return
	}
	if pd.Buttons == 0 {
		if ep.mouse.dragActive {
			ep.disp.DispatchScroll(Event{Type: EventDragEnd}, ep.mouse.dragTarget)
		}
		ep.mouse.dragTarget = nil
		ep.mouse.pressedTarget = nil
		ep.mouse.pressedInstanceKey = ""
		ep.mouse.buttons = 0
		ep.mouse.dragActive = false
		ep.mouse.inputDragTarget = nil
		return
	}
	if !ep.mouse.dragActive {
		ep.mouse.dragActive = true
		ep.disp.DispatchScroll(Event{
			Type: EventDrag,
			Data: DragEventData{DX: 0, DY: 0},
		}, ep.mouse.dragTarget)
	}
	dx := pd.X - ep.mouse.dragLastX
	dy := pd.Y - ep.mouse.dragLastY
	ep.disp.DispatchScroll(Event{
		Type: EventDrag,
		Data: DragEventData{DX: dx, DY: dy},
	}, ep.mouse.dragTarget)
	ep.mouse.dragLastX = pd.X
	ep.mouse.dragLastY = pd.Y
}

// Dispatcher returns the underlying dispatcher for parent registration.
func (ep *EventPipeline) Dispatcher() *Dispatcher {
	return ep.disp
}

// FocusManager returns the underlying focus manager.
func (ep *EventPipeline) FocusManager() *FocusManager {
	return ep.fm
}

// HasFocusedInput returns true when the currently focused target has an
// InputBinding in the current hit regions. Used by frame loops to decide
// whether to schedule blink redraws.
func (ep *EventPipeline) HasFocusedInput() bool {
	focused := ep.fm.Focused()
	if focused == nil {
		return false
	}
	for _, r := range ep.regions {
		if r.Target == focused && r.Region.InputBinding != nil {
			return true
		}
	}
	return false
}

// Regions returns the current hit regions.
func (ep *EventPipeline) Regions() []HitResult {
	return ep.regions
}

// SetAutoFocusTarget marks a target to receive focus automatically on its
// first appearance in UpdateTree. Pass false to clear the request.
func (ep *EventPipeline) SetAutoFocusTarget(t Target, autoFocus bool) {
	if autoFocus {
		ep.autoFocusReqs[t] = true
	} else {
		delete(ep.autoFocusReqs, t)
	}
}

// SetDisabledTarget marks a target as disabled. Disabled targets cannot
// receive auto-focus. Pass false to clear the disabled state.
func (ep *EventPipeline) SetDisabledTarget(t Target, disabled bool) {
	if disabled {
		ep.disabledTargets[t] = true
	} else {
		delete(ep.disabledTargets, t)
	}
}

// clipboardAwareBinding is an optional extension of InputBinding that
// exposes selection, text, and read-only state for clipboard operations.
// The real input.Binding satisfies this. If a binding doesn't implement it,
// clipboard shortcuts silently no-op.
type clipboardAwareBinding interface {
	InputBinding
	HasSelection() bool
	SelectedText() string
	ReadOnly() bool
	Disabled() bool
	Text() string
	Cursor() int
	SetText(string)
	SetCursor(int)
	ClearSelection()
	// SelectionRange returns the normalized selection start/end in rune offsets.
	// Returns -1, -1 when there is no selection or selection is unsupported.
	SelectionRange() (start, end int)
}

// Double/triple-click thresholds.
const (
	doubleClickWindow = 400 * time.Millisecond
	doubleClickDist   = 5 // pixels (Manhattan distance)
)

// handleInputClick routes a button-1 click on an input field to cursor
// placement, word selection (double-click), or select-all (triple-click).
func (ep *EventPipeline) handleInputClick(ib InputBinding, hit *HitResult, pd PointerEventData) {
	scroll := inputScrollOffset(ib)
	xPx := pd.X - hit.Region.Rect.X + float64(scroll)
	advances := IntsToFloat64s(hit.Region.GlyphAdvances)
	offset := ClosestRuneOffset(xPx, "", advances)

	if tb, ok := ib.(interface{ Text() string }); ok {
		offset = ClosestRuneOffset(xPx, tb.Text(), advances)
	}

	switch ep.mouse.clickCount {
	case 2:
		// Double-click: select word at click position.
		if tb, ok := ib.(interface{ Text() string }); ok {
			runes := []rune(tb.Text())
			wordStart := WordBoundaryAt(runes, offset)
			wordEnd := WordBoundaryEnd(runes, offset)
			ib.SetCursorAndSelection(wordEnd, wordStart, wordEnd)
		}
	case 3:
		// Triple-click: select all text.
		if tb, ok := ib.(interface{ Text() string }); ok {
			runeLen := len([]rune(tb.Text()))
			ib.SetCursorAndSelection(runeLen, 0, runeLen)
		}
	default:
		// Single click: place cursor, clear selection.
		ib.PlaceCursor(offset)
	}

	ensureCursorVisibleForHit(ib, hit)

	// Store drag-selection anchor and origin for pointer-move extension.
	ep.mouse.inputDragAnchor = offset
	ep.mouse.inputDragTarget = hit.Target
	ep.mouse.inputDragOriginX = hit.Region.Rect.X
	ep.mouse.inputDragOriginY = hit.Region.Rect.Y
}

// handleClipboardShortcut checks for Ctrl+C, Ctrl+V, Ctrl+X on the focused
// target's binding. Returns true if handled (suppressing ApplyEvent).
func (ep *EventPipeline) handleClipboardShortcut(kd *KeyEventData, focused Target) bool {
	if kd == nil || (kd.Modifiers&CtrlMask) == 0 {
		return false
	}

	// Only handle c, v, x under Ctrl.
	var action byte
	switch kd.Rune {
	case 'c', 'C':
		action = 'c'
	case 'v', 'V':
		action = 'v'
	case 'x', 'X':
		action = 'x'
	default:
		return false
	}

	// Find the binding for the focused target.
	var binding InputBinding
	var bindingHit *HitResult
	for i := range ep.regions {
		r := &ep.regions[i]
		if r.Target == focused && r.Region.InputBinding != nil {
			if ib, ok := r.Region.InputBinding.(InputBinding); ok {
				binding = ib
				bindingHit = r
				break
			}
		}
	}
	if binding == nil {
		return false
	}

	// Type-assert to clipboard-aware binding. If the binding doesn't
	// implement clipboardAwareBinding, clipboard ops are no-ops.
	cb, ok := binding.(clipboardAwareBinding)
	if !ok {
		return false
	}

	before := snapshotInputPosition(binding)
	switch action {
	case 'c':
		ep.handleCopy(cb, kd)
	case 'v':
		ep.handlePaste(cb, kd)
	case 'x':
		ep.handleCut(cb, kd)
	}
	after := snapshotInputPosition(binding)
	if inputPositionChanged(before, after) {
		ensureCursorVisibleForHit(binding, bindingHit)
		ep.notifyInputActivity()
	}

	return true
}

// handleCopy copies selected text to clipboard. Also writes to PRIMARY
// when the clipboard adapter supports it. No-op if no selection or
// clipboard is unavailable.
func (ep *EventPipeline) handleCopy(cb clipboardAwareBinding, _ *KeyEventData) {
	if ep.clipboard == nil || !cb.HasSelection() {
		return
	}
	selected := cb.SelectedText()
	if selected == "" {
		return
	}
	if err := ep.clipboard.Write(ClipboardText, selected); err != nil {
		// Clipboard write failure is non-critical.
		_ = err
	}
	if pc, ok := ep.clipboard.(PrimaryClipboard); ok {
		if err := pc.WritePrimary(ClipboardText, selected); err != nil {
			// Primary selection write failure is non-critical.
			_ = err
		}
	}
}

// handlePaste inserts clipboard text at cursor. No-op if field is
// ReadOnly or Disabled, or clipboard is unavailable/empty.
func (ep *EventPipeline) handlePaste(cb clipboardAwareBinding, _ *KeyEventData) {
	if ep.clipboard == nil || cb.ReadOnly() || cb.Disabled() {
		return
	}
	text, err := ep.clipboard.Read(ClipboardText)
	if err != nil || text == "" {
		return
	}

	// Replace selection with clipboard text, then insert at cursor.
	oldText := cb.Text()
	runes := []rune(oldText)

	start, end := cb.SelectionRange()
	if start < 0 {
		start = cb.Cursor()
		end = start
	}

	// Build new text: remove selection, insert clipboard text.
	pastedRunes := []rune(text)
	newRunes := make([]rune, 0, len(runes)-end+start+len(pastedRunes))
	newRunes = append(newRunes, runes[:start]...)
	newRunes = append(newRunes, pastedRunes...)
	newRunes = append(newRunes, runes[end:]...)
	if maxLengthOf(cb) > 0 && len(newRunes) > maxLengthOf(cb) {
		rejectInput(cb, "maxLength", text)
		return
	}

	cb.SetText(string(newRunes))
	cb.SetCursor(start + len(pastedRunes))
	cb.ClearSelection()
}

// handleCut copies selected text to clipboard (and PRIMARY) and deletes
// the selection. No-op if no selection or clipboard is unavailable.
func (ep *EventPipeline) handleCut(cb clipboardAwareBinding, _ *KeyEventData) {
	if ep.clipboard == nil || !cb.HasSelection() {
		return
	}
	selected := cb.SelectedText()
	if selected == "" {
		return
	}
	if err := ep.clipboard.Write(ClipboardText, selected); err != nil {
		// Clipboard write failure is non-critical.
		_ = err
	}
	if pc, ok := ep.clipboard.(PrimaryClipboard); ok {
		if err := pc.WritePrimary(ClipboardText, selected); err != nil {
			// Primary selection write failure is non-critical.
			_ = err
		}
	}

	start, end := cb.SelectionRange()
	if start < 0 {
		return
	}

	oldText := cb.Text()
	runes := []rune(oldText)
	newText := string(append(runes[:start], runes[end:]...))
	cb.SetText(newText)
	cb.SetCursor(start)
	cb.ClearSelection()
}

// PropagateFocus sets HasFocus on input field nodes in the render tree
// that belong to the currently focused target. Call this between Render()
// and BuildDrawOps so that rasterizers draw the blinking caret.
func (ep *EventPipeline) PropagateFocus(root *render.RenderNode) {
	focused := ep.fm.Focused()
	if focused == nil || root == nil {
		return
	}
	type bindingProvider interface{ InputBinding() any }
	bp, ok := focused.(bindingProvider)
	if !ok {
		return
	}
	fb := bp.InputBinding()
	if fb == nil {
		return
	}
	propagateFocusWalk(root, fb, ep.fm.FocusVisible())
}

func propagateFocusWalk(n *render.RenderNode, targetBinding any, focusVisible bool) {
	if n == nil {
		return
	}
	if n.InputProps != nil && n.InputBinding == targetBinding {
		n.NodeStatus |= render.StatusFocused
		if focusVisible {
			n.NodeStatus |= render.StatusFocusVisible
		}
	}
	for i := range n.Children {
		propagateFocusWalk(&n.Children[i], targetBinding, focusVisible)
	}
}

type cursorVisibilityBinding interface {
	EnsureCursorVisible(viewportWidth int, advances []int)
}

type scrollOffsetBinding interface {
	ScrollOffset() int
	SetScrollOffset(int)
}

type maxLengthBinding interface {
	MaxLength() int
}

type inputRejectBinding interface {
	RejectInput(reason string, attempted string)
}

func ensureCursorVisibleForHit(binding InputBinding, hit *HitResult) {
	if binding == nil || hit == nil {
		return
	}
	if b, ok := binding.(cursorVisibilityBinding); ok {
		b.EnsureCursorVisible(int(hit.Region.Rect.Width), hit.Region.GlyphAdvances)
	}
}

func inputScrollOffset(binding InputBinding) int {
	if b, ok := binding.(interface{ ScrollOffset() int }); ok {
		return b.ScrollOffset()
	}
	return 0
}

func updateDragScrollOffset(binding InputBinding, hit *HitResult, pointerX float64) int {
	b, ok := binding.(scrollOffsetBinding)
	if !ok || hit == nil {
		return inputScrollOffset(binding)
	}
	scroll := b.ScrollOffset()
	left := hit.Region.Rect.X
	right := hit.Region.Rect.X + hit.Region.Rect.Width
	if pointerX < left {
		scroll -= int(left-pointerX) + 4
	} else if pointerX > right {
		scroll += int(pointerX-right) + 4
	}
	scroll = clampInputScroll(scroll, int(hit.Region.Rect.Width), hit.Region.GlyphAdvances)
	b.SetScrollOffset(scroll)
	return scroll
}

func clampInputScroll(scroll, viewportWidth int, advances []int) int {
	contentWidth := 0
	for _, adv := range advances {
		if adv > 0 {
			contentWidth += adv
		}
	}
	if viewportWidth <= 0 || contentWidth <= viewportWidth {
		return 0
	}
	maxScroll := contentWidth - viewportWidth
	if scroll < 0 {
		return 0
	}
	if scroll > maxScroll {
		return maxScroll
	}
	return scroll
}

func maxLengthOf(binding any) int {
	if b, ok := binding.(maxLengthBinding); ok {
		return b.MaxLength()
	}
	return 0
}

func rejectInput(binding any, reason, attempted string) {
	if b, ok := binding.(inputRejectBinding); ok {
		b.RejectInput(reason, attempted)
	}
}

// abs returns the absolute value of x as a float64.
func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// StatusFor returns the composite interaction status for the given target.
func (ep *EventPipeline) StatusFor(t Target) render.Status {
	var s render.Status
	if t == nil {
		return s
	}
	if ep.mouse.hovered != nil && ep.mouse.hovered.Target == t {
		s |= render.StatusHovered
	}
	if ep.fm.Focused() == t {
		s |= render.StatusFocused
		if ep.fm.FocusVisible() {
			s |= render.StatusFocusVisible
		}
	}
	if ep.mouse.pressedTarget == t {
		s |= render.StatusPressed
	}
	if ep.disabledTargets[t] {
		s |= render.StatusDisabled
	}
	if es, ok := t.(ErrorState); ok && es.ErrorStatus() != nil {
		s |= render.StatusError
	}
	return s
}

// hoveredTarget returns the target under the pointer, or nil.
func (ep *EventPipeline) hoveredTarget() Target {
	if ep.mouse.hovered == nil {
		return nil
	}
	return ep.mouse.hovered.Target
}

func (ep *EventPipeline) hoveredInstanceKey() render.InstanceKey {
	if ep.mouse.hovered == nil {
		return ""
	}
	return ep.mouse.hovered.Region.InstanceKey
}

// PropagateStatus walks the render tree setting NodeStatus on nodes
// whose InstanceKey matches the relevant targets or hit-region node keys.
func (ep *EventPipeline) PropagateStatus(root *render.RenderNode) {
	propagateStatusWalk(root, ep.hoveredTarget(), ep.hoveredInstanceKey(), ep.fm.Focused(), ep.fm.FocusVisible(), ep.mouse.pressedTarget, ep.mouse.pressedInstanceKey)
}

func propagateStatusWalk(n *render.RenderNode, hovered Target, hoveredKey render.InstanceKey, focused Target, focusVisible bool, pressed Target, pressedKey render.InstanceKey) {
	if n == nil {
		return
	}
	id := string(n.InstanceKey)
	if (hovered != nil && hovered.NodeIdentity() == id) || (hoveredKey != "" && n.InstanceKey == hoveredKey) {
		n.NodeStatus |= render.StatusHovered
	}
	if focused != nil && focused.NodeIdentity() == id {
		n.NodeStatus |= render.StatusFocused
		if focusVisible {
			n.NodeStatus |= render.StatusFocusVisible
		}
	}
	// Fallback: when the focused target's NodeIdentity doesn't match any
	// InstanceKey (common for apps using AutoFocus without explicit keys),
	// propagate focus-visible to nodes already marked StatusFocused by the
	// render converter (ui.WithAutoFocus).
	if focused != nil && focusVisible && n.NodeStatus&render.StatusFocused != 0 {
		n.NodeStatus |= render.StatusFocusVisible
	}
	if (pressed != nil && pressed.NodeIdentity() == id) || (pressedKey != "" && n.InstanceKey == pressedKey) {
		n.NodeStatus |= render.StatusPressed
	}
	if es, ok := focused.(ErrorState); ok && focused.NodeIdentity() == id && es.ErrorStatus() != nil {
		n.NodeStatus |= render.StatusError
	}
	for i := range n.Children {
		propagateStatusWalk(&n.Children[i], hovered, hoveredKey, focused, focusVisible, pressed, pressedKey)
	}
}

// scrollButtonDelta converts X11 scroll button codes to dx/dy deltas.
// button4=dy>0 (up), button5=dy<0 (down), button6=dx>0 (left), button7=dx<0 (right).
func scrollButtonDelta(button int) (dx, dy int) {
	switch button {
	case 4:
		return 0, 1
	case 5:
		return 0, -1
	case 6:
		return 1, 0
	case 7:
		return -1, 0
	default:
		return 0, 0
	}
}

// dispatchScrollAction checks for inline scroll-up/scroll-down EventActions
// on the hit region and dispatches if found.
func (ep *EventPipeline) dispatchScrollAction(hit *HitResult, dy int) bool {
	if hit == nil || hit.Region.EventActions == nil || dy == 0 {
		return false
	}
	var actionKey string
	if dy > 0 {
		actionKey = "scroll-up"
	} else {
		actionKey = "scroll-down"
	}
	if actionID, ok := hit.Region.EventActions[actionKey]; ok {
		hit.Target.HandleEvent(Event{
			Type: EventClick,
			Data: string(actionID),
		})
		return true
	}
	return false
}
