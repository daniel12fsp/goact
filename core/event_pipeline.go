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
	handlerMap       render.HandlerMap                 // per-frame handler map from Convert
	regionIndex      map[render.InstanceKey]*HitResult // identity→first hit region index
	regions          []HitResult                       // last layout hit-region map
	onRenderDirty    func()                            // callback to mark runtime dirty
	onInputActivity  func()                            // callback for focused input text/cursor/selection changes
	driver           Driver                            // platform driver for cursor changes
	mouse            MouseState                        // pointer state (hover, drag, buttons)
	mods             ModifierState                     // held modifier key state
	autoFocusTargets map[render.InstanceKey]bool       // targets that have already been auto-focused
	autoFocusReqs    map[render.InstanceKey]bool       // auto-focus requests (set by caller from render tree)
	disabledTargets  map[render.InstanceKey]bool       // targets that are disabled
	clipboard        Clipboard                         // platform clipboard for Ctrl+C/V/X
	diagTrace        func(string)                      // nil == diagnostics off
}

// MouseState tracks pointer state across the event pipeline.
// hovered is the most recent hit result from pointer hit-testing;
// nil means no target is under the pointer.
// dragActive is true once at least one EventDrag has been dispatched.
type MouseState struct {
	hovered            *HitResult
	buttons            uint8
	dragTarget         render.InstanceKey
	dragStartX         float64
	dragStartY         float64
	dragLastX          float64
	dragLastY          float64
	dragActive         bool
	pressedTarget      render.InstanceKey // target under pointer when button was pressed
	pressedInstanceKey render.InstanceKey // render node under pointer when button was pressed

	// Double/triple-click tracking.
	lastClickTarget render.InstanceKey
	lastClickTime   time.Time
	lastClickX      float64
	lastClickY      float64
	clickCount      int

	// Input field drag-selection tracking.
	inputDragAnchor  int
	inputDragTarget  render.InstanceKey
	inputDragOriginX float64 // field rect X origin for coordinate→offset mapping
	inputDragOriginY float64 // field rect Y origin
}

// NewEventPipeline creates an EventPipeline backed by a FocusManager.
func NewEventPipeline() *EventPipeline {
	return &EventPipeline{
		fm:               NewFocusManager(),
		autoFocusTargets: make(map[render.InstanceKey]bool),
		autoFocusReqs:    make(map[render.InstanceKey]bool),
		disabledTargets:  make(map[render.InstanceKey]bool),
	}
}

// SetDiagnosticsTrace registers a callback for diagnostic trace lines.
// Pass nil to disable. When set, [pipeline] trace lines are sent to the
// callback instead of stderr. Also propagates to the internal FocusManager.
func (ep *EventPipeline) SetDiagnosticsTrace(fn func(string)) {
	ep.diagTrace = fn
	ep.fm.diagTrace = fn
}

func (ep *EventPipeline) tracef(format string, args ...interface{}) {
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

// SetHandlerMap sets the per-frame handler map from Convert.
func (ep *EventPipeline) SetHandlerMap(hm render.HandlerMap) {
	ep.handlerMap = hm
}

// UpdateTree must be called after every layout pass. It provides the
// pipeline with the current set of hit regions and handles focus
// disappearance.
func (ep *EventPipeline) UpdateTree(regions []HitResult) {
	// Build region index: identity → first hit region.
	ep.regionIndex = make(map[render.InstanceKey]*HitResult, len(regions))
	for i := range regions {
		key := regions[i].Region.InstanceKey
		if key == "" {
			key = regions[i].Target
		}
		if key != "" {
			if _, exists := ep.regionIndex[key]; !exists {
				ep.regionIndex[key] = &regions[i]
			}
		}
	}

	// Check if focused target still has an enabled region.
	active := make(map[render.InstanceKey]bool, len(regions))
	for _, r := range regions {
		key := r.Region.InstanceKey
		if key == "" {
			key = r.Target
		}
		if key != "" && !ep.disabledTargets[key] {
			active[key] = true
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
	autoFocusReqsCount := len(ep.autoFocusReqs)
	ep.tracef("[pipeline] UpdateTree regions=%d autoFocusReqs=%d", len(regions), autoFocusReqsCount)
	for _, r := range regions {
		key := r.Region.InstanceKey
		if key == "" {
			key = r.Target
		}
		if key == "" {
			continue
		}
		if !ep.autoFocusReqs[key] {
			continue // not requested for auto-focus
		}
		if ep.autoFocusTargets[key] {
			ep.tracef("[pipeline] UpdateTree auto-focus SKIP already_focused target=%s", key)
			continue // already auto-focused in a prior frame
		}
		if ep.disabledTargets[key] {
			continue // disabled targets cannot receive focus
		}
		ep.fm.Focus(key)
		ep.autoFocusTargets[key] = true
		ep.tracef("[pipeline] UpdateTree auto-focus OK target=%s", key)
		break // first matching node wins
	}

	ep.regions = regions
}

// dispatchHandler looks up a handler for the given identity and event type
// and calls it. Returns true if a handler was found and called.
func (ep *EventPipeline) dispatchHandler(identity render.InstanceKey, eventType string, evt Event) bool {
	if ep.handlerMap == nil || identity == "" {
		return false
	}
	for i := range ep.regions {
		r := &ep.regions[i]
		rKey := r.Region.InstanceKey
		if rKey == "" {
			rKey = r.Target
		}
		if rKey != identity || r.Region.EventActions == nil {
			continue
		}
		actionID, ok := r.Region.EventActions[eventType]
		if !ok {
			continue
		}
		handler, ok := ep.handlerMap[actionID]
		if !ok {
			return false
		}
		handler(evt)
		return true
	}
	return false
}

// Process drains platform events through the pipeline.
//
// Returns true if at least one event caused a state change (dirty).
func (ep *EventPipeline) Process(events []Event, appIdentity render.InstanceKey) bool {
	handled := false
	for _, evt := range events {
		if ep.dispatchEvent(evt, appIdentity) {
			handled = true
		}
	}
	if handled && ep.onRenderDirty != nil {
		ep.onRenderDirty()
	}
	return handled
}

// dispatchEvent routes a single platform event and reports whether it caused
// a state change that should mark the pipeline dirty.
func (ep *EventPipeline) dispatchEvent(evt Event, appIdentity render.InstanceKey) bool {
	switch evt.Type {
	case EventClick:
		return ep.handleClick(evt, appIdentity)
	case EventKeyDown:
		return ep.handleKeyDown(evt, appIdentity)
	case EventKeyUp:
		ep.handleKeyUp(evt, appIdentity)
		return false
	case EventScroll:
		return ep.handleScroll(evt, appIdentity)
	case EventFocus:
		ep.tracef("[pipeline] Process EventFocus platform_focus")
		ep.fm.PlatformFocus()
		return false
	case EventBlur:
		ep.tracef("[pipeline] Process EventBlur platform_blur")
		ep.fm.PlatformBlur()
		ep.dispatchHandler(appIdentity, "blur", evt)
		return false
	case EventClose:
		ep.dispatchHandler(appIdentity, "close", evt)
		return true
	case EventAppQuit:
		ep.dispatchHandler(appIdentity, "appquit", evt)
		return true
	case EventPointer:
		return ep.handlePointer(evt)
	case EventCompositionStart, EventCompositionUpdate, EventCompositionEnd:
		ep.dispatchComposition(evt)
		return false
	case EventResize:
		ep.dispatchHandler(appIdentity, "resize", evt)
		return false
	case EventContextMenu:
		ep.dispatchHandler(appIdentity, "contextmenu", evt)
		return false
	default:
		return false
	}
}

// dispatchComposition forwards a text composition event to the focused input.
func (ep *EventPipeline) dispatchComposition(evt Event) {
	focused := ep.fm.Focused()
	if focused == "" {
		return
	}
	var compType string
	switch evt.Type {
	case EventCompositionStart:
		compType = "compositionstart"
	case EventCompositionUpdate:
		compType = "compositionupdate"
	case EventCompositionEnd:
		compType = "compositionend"
	default:
		// unknown composition event type; compType stays empty
	}
	ep.dispatchHandler(focused, compType, evt)
}

func (ep *EventPipeline) handleClick(evt Event, appIdentity render.InstanceKey) bool {
	// Extract pointer coordinates.
	pd, ok := evt.Data.(PointerEventData)
	if !ok {
		return false
	}

	// Hit-test.
	hit := HitTest(pd.X, pd.Y, ep.regions)
	if hit == nil {
		diagEventPipelineClickMiss(pd, len(ep.regions))
		wasFocused := ep.fm.Focused() != ""
		ep.fm.Blur()
		return wasFocused
	}
	diagEventPipelineClickHit(pd, hit)

	hitKey := hit.Region.InstanceKey
	if hitKey == "" {
		hitKey = hit.Target
	}

	// Disabled target: click clears focus and passes through (no action).
	if ep.disabledTargets[hitKey] {
		wasFocused := ep.fm.Focused() != ""
		ep.fm.Blur()
		return wasFocused
	}

	// Button 3 (right-click): dispatch EventContextMenu, no drag/focus routing.
	if pd.Button == 3 {
		ep.dispatchContextClick(pd, hit, appIdentity)
		return true
	}

	// Pointer focus: focus the topmost focusable hit, otherwise blur.
	if pd.Button == 1 {
		ep.updateFocusForClick(hit)
	}

	// Double/triple-click tracking (button 1 only).
	if pd.Button == 1 {
		ep.trackMultiClick(pd, hitKey)
	}

	// Drag capture: on button press, set drag state and buttons bitmask.
	if pd.Button >= 1 {
		ep.captureDrag(pd, hit, hitKey)
	}

	// Input field routing: if the hit region has an input binding,
	// place cursor at click position and handle double/triple-click.
	if hit.Region.InputBinding != nil {
		ep.routeInputClick(hit, pd, hitKey)
	}

	// Dispatch the click action on the hit target.
	ep.dispatchClickAction(hit)

	return true
}

// dispatchContextClick forwards a right-click to the hit target's contextmenu
// action and to the app-level contextmenu handler.
func (ep *EventPipeline) dispatchContextClick(pd PointerEventData, hit *HitResult, appIdentity render.InstanceKey) {
	if hit.Region.EventActions != nil {
		if actionID, ok := hit.Region.EventActions["contextmenu"]; ok {
			if handler, ok := ep.handlerMap[actionID]; ok {
				handler(Event{Type: EventContextMenu, Data: pd})
			}
		}
	}
	ep.dispatchHandler(appIdentity, "contextmenu", Event{Type: EventContextMenu, Data: StringPayload(hit.Region.Action)})
}

// trackMultiClick updates multi-click (double/triple) state for button 1.
func (ep *EventPipeline) trackMultiClick(pd PointerEventData, hitKey render.InstanceKey) {
	now := time.Now()
	dist := abs(pd.X-ep.mouse.lastClickX) + abs(pd.Y-ep.mouse.lastClickY)
	if ep.mouse.lastClickTarget == hitKey &&
		now.Sub(ep.mouse.lastClickTime) <= doubleClickWindow &&
		dist <= doubleClickDist {
		ep.mouse.clickCount++
	} else {
		ep.mouse.clickCount = 1
	}
	ep.mouse.lastClickTarget = hitKey
	ep.mouse.lastClickTime = now
	ep.mouse.lastClickX = pd.X
	ep.mouse.lastClickY = pd.Y
}

// captureDrag seeds drag state on button press and updates the button bitmask.
func (ep *EventPipeline) captureDrag(pd PointerEventData, hit *HitResult, hitKey render.InstanceKey) {
	if ep.mouse.buttons == 0 {
		ep.mouse.dragTarget = hitKey
		ep.mouse.pressedTarget = hitKey
		ep.mouse.pressedInstanceKey = hit.Region.InstanceKey
		ep.mouse.dragStartX = pd.X
		ep.mouse.dragStartY = pd.Y
		ep.mouse.dragLastX = pd.X
		ep.mouse.dragLastY = pd.Y
		ep.mouse.dragActive = false
	}
	ep.mouse.buttons |= 1 << (pd.Button - 1)
}

// routeInputClick focuses an input hit (if any) and places the cursor at the
// click position, notifying input activity on cursor movement.
func (ep *EventPipeline) routeInputClick(hit *HitResult, pd PointerEventData, hitKey render.InstanceKey) {
	ib, ok := hit.Region.InputBinding.(InputBinding)
	if !ok {
		return
	}
	ep.fm.FocusVisibleTarget(hitKey, hit.Region.FocusVisibleOnPointer)
	before := snapshotInputPosition(ib)
	ep.handleInputClick(ib, hit, pd)
	after := snapshotInputPosition(ib)
	if inputPositionChanged(before, after) {
		ep.notifyInputActivity()
	}
}

// dispatchClickAction fires the click action bound to the hit target, if any.
func (ep *EventPipeline) dispatchClickAction(hit *HitResult) {
	if hit.Region.EventActions == nil {
		return
	}
	actionID, ok := hit.Region.EventActions["click"]
	if !ok {
		return
	}
	handler, ok := ep.handlerMap[actionID]
	if !ok {
		return
	}
	handler(Event{
		Type: EventClick,
		Data: StringPayload(hit.Region.Action),
	})
}

func (ep *EventPipeline) updateFocusForClick(hit *HitResult) {
	hitKey := hit.Region.InstanceKey
	if hitKey == "" {
		hitKey = hit.Target
	}
	switch {
	case hit.Region.Focusable || hit.Region.InputBinding != nil:
		ep.fm.FocusVisibleTarget(hitKey, hit.Region.FocusVisibleOnPointer)
		ep.tracef("[pipeline] handleClick focus SET target=%s", hitKey)
	case hit.Region.Action == "":
		if focused := ep.fm.Focused(); focused != "" && focused != hitKey {
			ep.fm.Blur()
			ep.tracef("[pipeline] handleClick focus BLUR (no action, not focusable)")
			return
		}
		ep.tracef("[pipeline] handleClick focus KEEP (inert within focused target=%s)", hitKey)
	default:
		ep.tracef("[pipeline] handleClick focus KEEP (action=%q target=%s)", hit.Region.Action, hitKey)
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
	target := string(hit.Region.InstanceKey)
	if target == "" {
		target = string(hit.Target)
	}
	r := hit.Region.Rect
	fmt.Fprintf(os.Stderr, "DIAG layer=event-pipeline adapter=%s branch=click-hit event=enter x=%.1f y=%.1f button=%d action=%s target=%s rect=%.1f,%.1f,%.1f,%.1f z=%d\n", pd.Source, pd.X, pd.Y, pd.Button, hit.Region.Action, target, r.X, r.Y, r.Width, r.Height, hit.Region.Z)
}

func (ep *EventPipeline) handleKeyDown(evt Event, _ render.InstanceKey) bool {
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
		if focused := ep.fm.Focused(); focused != "" {
			ep.fm.FocusVisibleTarget(focused, true)
		}
	}

	focused := ep.fm.Focused()
	if focused == "" {
		ep.tracef("[pipeline] handleKeyDown DROP no focused target")
		return false
	}
	ep.tracef("[pipeline] handleKeyDown focused=%s", focused)

	// Clipboard shortcuts (Ctrl+C/V/X).
	if ep.handleClipboardShortcut(keyData, focused) {
		return true
	}

	// Apply key to any input binding associated with the focused target.
	var binding InputBinding
	var bindingHit *HitResult
	for i := range ep.regions {
		r := &ep.regions[i]
		rKey := r.Region.InstanceKey
		if rKey == "" {
			rKey = r.Target
		}
		if rKey == focused && r.Region.InputBinding != nil {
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
			// Dispatch EventChange to the focused target with binding text as data.
			changeEvt := Event{Type: EventChange}
			if tb, ok := binding.(interface{ Text() string }); ok {
				changeEvt.Data = StringPayload(tb.Text())
			}
			ep.dispatchHandler(focused, "change", changeEvt)
		}
	}

	// Dispatch the key event to focused target.
	keyHandled := ep.dispatchHandler(focused, "keydown", evt)

	return inputHandled || keyHandled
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

// handleKeyUp processes a key-up event: updates modifier state and dispatches.
func (ep *EventPipeline) handleKeyUp(evt Event, _ render.InstanceKey) {
	keyData, ok := evt.Data.(KeyEventData)
	if !ok {
		return
	}
	ep.clearModifier(keyData.Key)

	focused := ep.fm.Focused()
	if focused != "" {
		ep.dispatchHandler(focused, "keyup", evt)
	}
}

// handleTabNavigation moves focus among focusable hit regions in TabIndex
// order. Plain Tab moves forward, Shift+Tab moves backward. Wrap-around at
// boundaries. Returns true if focus was moved (Tab handled).
func (ep *EventPipeline) handleTabNavigation() bool {
	type focusableRegion struct {
		identity render.InstanceKey
		tabIdx   int
	}
	var inputs []focusableRegion
	seen := make(map[render.InstanceKey]bool, len(ep.regions))
	for _, r := range ep.regions {
		key := r.Region.InstanceKey
		if key == "" {
			key = r.Target
		}
		if key == "" || seen[key] {
			continue
		}
		if (r.Region.Focusable || r.Region.InputBinding != nil) && !ep.disabledTargets[key] {
			inputs = append(inputs, focusableRegion{key, r.Region.TabIndex})
			seen[key] = true
		}
	}
	if len(inputs) == 0 {
		return false
	}

	// Sort by TabIndex ascending. Unset TabIndex (-1) sorted last.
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
		if in.identity == focused {
			idx = i
			break
		}
	}

	// Determine direction from current modifier state.
	shift := (ep.mods.Bits() & ShiftMask) != 0

	if idx == -1 {
		// Focused target not in input list: focus first.
		ep.fm.FocusVisibleTarget(inputs[0].identity, true)
		return true
	}

	n := len(inputs)
	if shift {
		idx = (idx - 1 + n) % n
	} else {
		idx = (idx + 1) % n
	}
	if inputs[idx].identity == focused && len(inputs) == 1 {
		return false
	}
	ep.fm.FocusVisibleTarget(inputs[idx].identity, true)
	return true
}

// handleScroll processes a scroll event: hit-tests coordinates, checks
// for inline scroll actions, finds scrollable ancestors, and dispatches.
func (ep *EventPipeline) handleScroll(evt Event, appIdentity render.InstanceKey) bool {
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

	// Find scrollable region from hit target.
	var scrollableKey render.InstanceKey
	var scrollAxis int // 0=ScrollNone

	if hit != nil {
		hitKey := hit.Region.InstanceKey
		if hitKey == "" {
			hitKey = hit.Target
		}
		for _, r := range ep.regions {
			rKey := r.Region.InstanceKey
			if rKey == "" {
				rKey = r.Target
			}
			if rKey == hitKey && r.Region.ScrollAxis != int(layout.ScrollNone) {
				scrollableKey = rKey
				scrollAxis = r.Region.ScrollAxis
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

	if scrollableKey != "" {
		scrollEvt := Event{
			Type: EventScroll,
			Data: DragEventData{DX: float64(dx), DY: float64(dy)},
		}
		ep.dispatchHandler(scrollableKey, "scroll", scrollEvt)
		return true
	}

	// No scrollable ancestor: dispatch raw event to app as fallback.
	ep.dispatchHandler(appIdentity, "scroll", evt)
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

	var oldTarget render.InstanceKey
	var oldKey render.InstanceKey
	if ep.mouse.hovered != nil {
		oldTarget = ep.mouse.hovered.Target
		if oldTarget == "" {
			oldTarget = ep.mouse.hovered.Region.InstanceKey
		}
		oldKey = ep.mouse.hovered.Region.InstanceKey
	}

	var newTarget render.InstanceKey
	var newKey render.InstanceKey
	if hit != nil {
		newTarget = hit.Target
		if newTarget == "" {
			newTarget = hit.Region.InstanceKey
		}
		newKey = hit.Region.InstanceKey
	}

	targetChanged := newTarget != oldTarget
	hoverChanged := targetChanged || newKey != oldKey
	if hoverChanged {
		if targetChanged && oldTarget != "" {
			ep.dispatchHandler(oldTarget, "pointerleave", Event{Type: EventPointerLeave})
		}
		if targetChanged && newTarget != "" {
			ep.dispatchHandler(newTarget, "pointerenter", Event{Type: EventPointerEnter})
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
	hitKey := render.InstanceKey("")
	if hit != nil {
		hitKey = hit.Target
		if hitKey == "" {
			hitKey = hit.Region.InstanceKey
		}
	}
	if ep.mouse.buttons == 0 || ep.mouse.inputDragTarget == "" ||
		hit == nil || hitKey != ep.mouse.inputDragTarget ||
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
	if ep.mouse.buttons == 0 || ep.mouse.dragTarget == "" {
		return
	}
	if pd.Buttons == 0 {
		if ep.mouse.dragActive {
			ep.dispatchHandler(ep.mouse.dragTarget, "dragend", Event{Type: EventDragEnd})
		}
		ep.mouse.dragTarget = ""
		ep.mouse.pressedTarget = ""
		ep.mouse.pressedInstanceKey = ""
		ep.mouse.buttons = 0
		ep.mouse.dragActive = false
		ep.mouse.inputDragTarget = ""
		return
	}
	if !ep.mouse.dragActive {
		ep.mouse.dragActive = true
		ep.dispatchHandler(ep.mouse.dragTarget, "drag", Event{
			Type: EventDrag,
			Data: DragEventData{DX: 0, DY: 0},
		})
	}
	dx := pd.X - ep.mouse.dragLastX
	dy := pd.Y - ep.mouse.dragLastY
	ep.dispatchHandler(ep.mouse.dragTarget, "drag", Event{
		Type: EventDrag,
		Data: DragEventData{DX: dx, DY: dy},
	})
	ep.mouse.dragLastX = pd.X
	ep.mouse.dragLastY = pd.Y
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
	if focused == "" {
		return false
	}
	for _, r := range ep.regions {
		rKey := r.Region.InstanceKey
		if rKey == "" {
			rKey = r.Target
		}
		if rKey == focused && r.Region.InputBinding != nil {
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
func (ep *EventPipeline) SetAutoFocusTarget(identity render.InstanceKey, autoFocus bool) {
	if autoFocus {
		ep.autoFocusReqs[identity] = true
	} else {
		delete(ep.autoFocusReqs, identity)
	}
}

// SetDisabledTarget marks a target as disabled. Disabled targets cannot
// receive auto-focus. Pass false to clear the disabled state.
func (ep *EventPipeline) SetDisabledTarget(identity render.InstanceKey, disabled bool) {
	if disabled {
		ep.disabledTargets[identity] = true
	} else {
		delete(ep.disabledTargets, identity)
	}
}

// clipboardAwareBinding is an optional extension of InputBinding that
// exposes selection, text, and read-only state for clipboard operations.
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
		if tb, ok := ib.(interface{ Text() string }); ok {
			runes := []rune(tb.Text())
			wordStart := WordBoundaryAt(runes, offset)
			wordEnd := WordBoundaryEnd(runes, offset)
			ib.SetCursorAndSelection(wordEnd, wordStart, wordEnd)
		}
	case 3:
		if tb, ok := ib.(interface{ Text() string }); ok {
			runeLen := len([]rune(tb.Text()))
			ib.SetCursorAndSelection(runeLen, 0, runeLen)
		}
	default:
		ib.PlaceCursor(offset)
	}

	ensureCursorVisibleForHit(ib, hit)

	// Store drag-selection anchor and origin for pointer-move extension.
	ep.mouse.inputDragAnchor = offset
	hitKey := hit.Target
	if hitKey == "" {
		hitKey = hit.Region.InstanceKey
	}
	ep.mouse.inputDragTarget = hitKey
	ep.mouse.inputDragOriginX = hit.Region.Rect.X
	ep.mouse.inputDragOriginY = hit.Region.Rect.Y
}

// handleClipboardShortcut checks for Ctrl+C, Ctrl+V, Ctrl+X on the focused
// target's binding. Returns true if handled.
func (ep *EventPipeline) handleClipboardShortcut(kd *KeyEventData, focused render.InstanceKey) bool {
	if kd == nil || (kd.Modifiers&CtrlMask) == 0 {
		return false
	}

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
		rKey := r.Region.InstanceKey
		if rKey == "" {
			rKey = r.Target
		}
		if rKey == focused && r.Region.InputBinding != nil {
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

// handleCopy copies selected text to clipboard.
func (ep *EventPipeline) handleCopy(cb clipboardAwareBinding, _ *KeyEventData) {
	if ep.clipboard == nil || !cb.HasSelection() {
		return
	}
	selected := cb.SelectedText()
	if selected == "" {
		return
	}
	if err := ep.clipboard.Write(ClipboardText, selected); err != nil {
		_ = err
	}
	if pc, ok := ep.clipboard.(PrimaryClipboard); ok {
		if err := pc.WritePrimary(ClipboardText, selected); err != nil {
			_ = err
		}
	}
}

// handlePaste inserts clipboard text at cursor.
func (ep *EventPipeline) handlePaste(cb clipboardAwareBinding, _ *KeyEventData) {
	if ep.clipboard == nil || cb.ReadOnly() || cb.Disabled() {
		return
	}
	text, err := ep.clipboard.Read(ClipboardText)
	if err != nil || text == "" {
		return
	}

	oldText := cb.Text()
	runes := []rune(oldText)

	start, end := cb.SelectionRange()
	if start < 0 {
		start = cb.Cursor()
		end = start
	}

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

// handleCut copies selected text to clipboard and deletes the selection.
func (ep *EventPipeline) handleCut(cb clipboardAwareBinding, _ *KeyEventData) {
	if ep.clipboard == nil || !cb.HasSelection() {
		return
	}
	selected := cb.SelectedText()
	if selected == "" {
		return
	}
	if err := ep.clipboard.Write(ClipboardText, selected); err != nil {
		_ = err
	}
	if pc, ok := ep.clipboard.(PrimaryClipboard); ok {
		if err := pc.WritePrimary(ClipboardText, selected); err != nil {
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
	if focused == "" || root == nil {
		return
	}
	// Find the binding for the focused target via region scan.
	var targetBinding render.InputBindingRef
	for _, r := range ep.regions {
		rKey := r.Region.InstanceKey
		if rKey == "" {
			rKey = r.Target
		}
		if rKey == focused && r.Region.InputBinding != nil {
			targetBinding = r.Region.InputBinding
			break
		}
	}
	if targetBinding == nil {
		return
	}
	propagateFocusWalk(root, targetBinding, ep.fm.FocusVisible())
}

func propagateFocusWalk(n *render.RenderNode, targetBinding render.InputBindingRef, focusVisible bool) {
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

func maxLengthOf(binding InputBinding) int {
	if b, ok := binding.(maxLengthBinding); ok {
		return b.MaxLength()
	}
	return 0
}

func rejectInput(binding InputBinding, reason, attempted string) {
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

// hoveredIdentity returns the identity of the target under the pointer.
func (ep *EventPipeline) hoveredIdentity() render.InstanceKey {
	if ep.mouse.hovered == nil {
		return ""
	}
	key := ep.mouse.hovered.Target
	if key == "" {
		key = ep.mouse.hovered.Region.InstanceKey
	}
	return key
}

// PropagateStatus walks the render tree setting NodeStatus on nodes
// whose InstanceKey matches the relevant targets or hit-region node keys.
func (ep *EventPipeline) PropagateStatus(root *render.RenderNode) {
	propagateStatusWalk(root,
		ep.hoveredIdentity(),
		ep.hoveredInstanceKey(),
		ep.fm.Focused(),
		ep.fm.FocusVisible(),
		ep.mouse.pressedTarget,
		ep.mouse.pressedInstanceKey,
	)
}

func propagateStatusWalk(n *render.RenderNode,
	hovered render.InstanceKey, hoveredKey render.InstanceKey,
	focused render.InstanceKey, focusVisible bool,
	pressed render.InstanceKey, pressedKey render.InstanceKey,
) {
	if n == nil {
		return
	}
	if (hovered != "" && hovered == n.InstanceKey) || (hoveredKey != "" && n.InstanceKey == hoveredKey) {
		n.NodeStatus |= render.StatusHovered
	}
	if focused != "" && focused == n.InstanceKey {
		n.NodeStatus |= render.StatusFocused
		if focusVisible {
			n.NodeStatus |= render.StatusFocusVisible
		}
	}
	// Fallback: when the focused target's identity doesn't match any
	// InstanceKey (common for apps using AutoFocus without explicit keys),
	// propagate focus-visible to nodes already marked StatusFocused.
	if focused != "" && focusVisible && n.NodeStatus&render.StatusFocused != 0 {
		n.NodeStatus |= render.StatusFocusVisible
	}
	if (pressed != "" && pressed == n.InstanceKey) || (pressedKey != "" && n.InstanceKey == pressedKey) {
		n.NodeStatus |= render.StatusPressed
	}
	for i := range n.Children {
		propagateStatusWalk(&n.Children[i], hovered, hoveredKey, focused, focusVisible, pressed, pressedKey)
	}
}

// hoveredInstanceKey returns the InstanceKey of the hovered render node.
func (ep *EventPipeline) hoveredInstanceKey() render.InstanceKey {
	if ep.mouse.hovered == nil {
		return ""
	}
	return ep.mouse.hovered.Region.InstanceKey
}

// scrollButtonDelta converts X11 scroll button codes to dx/dy deltas.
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
	if hit == nil || hit.Region.EventActions == nil || dy == 0 || ep.handlerMap == nil {
		return false
	}
	var actionKey string
	if dy > 0 {
		actionKey = "scroll-up"
	} else {
		actionKey = "scroll-down"
	}
	if actionID, ok := hit.Region.EventActions[actionKey]; ok {
		if handler, ok := ep.handlerMap[actionID]; ok {
			handler(Event{Type: EventClick})
			return true
		}
	}
	return false
}
