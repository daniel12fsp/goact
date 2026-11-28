package ui

import (
	"context"
	"errors"
	"fmt"
	"image"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"toolkit/automation"
	display "toolkit/displayer"
	dsl "toolkit/dsl"
	flex "toolkit/flex"
	"toolkit/flux"
	"toolkit/log"
	renderpkg "toolkit/render"
	"toolkit/ui/components"
)

// RuntimeStyle holds the runtime configuration for a UI bar or overlay, derived from
// root element properties, a theme style map, and CLI arguments.
type RuntimeStyle struct {
	BackendTarget string
	Position      string
	Font          string
	Height        int
	MaxUpdateHz   int
	WindowRole    display.WindowRole
	WindowName    string
	WindowClass   string
	InstanceName  string
	MonitorID     string
	MonitorX      int
	MonitorY      int
	MonitorWidth  int
	WindowRadius  int
}

const (
	runtimeBackendWayland   = "wayland"
	positionBottom          = "bottom"
	positionLeft            = "left"
	positionRight           = "right"
	scrollPayloadUp         = "up"
	scrollPayloadDown       = "down"
	automationStepsEnv      = "toolkit_test_steps_file"
	automationStepsEnvUpper = "UI_TOOLKIT_TEST_STEPS_FILE"
)

func defaultRuntimeStyle() RuntimeStyle {
	return RuntimeStyle{
		BackendTarget: display.DisplayX11,
		Position:      "top",
		Height:        30,
		MaxUpdateHz:   30,
		WindowRole:    display.WindowRoleBar,
		WindowName:    "ui_toolkit",
		WindowClass:   "UIToolkit",
		InstanceName:  "ui_toolkit",
	}
}

func runtimeStyleFromRoot(root dsl.Element) RuntimeStyle {
	rs := defaultRuntimeStyle()
	applyRootRuntimeStyle(&rs, root)

	style, ok := root.GetProp("style").(map[string]any)
	if !ok || style == nil {
		return rs
	}

	applyStyleRuntimeStyle(&rs, style)
	return rs
}

func applyRootRuntimeStyle(rs *RuntimeStyle, root dsl.Element) {
	applyRootLayoutStyle(rs, root)
	applyRootWindowIdentityStyle(rs, root)
	applyRootMonitorStyle(rs, root)
	if radius, ok := toInt(root.GetProp("windowRadius")); ok && radius > 0 {
		rs.WindowRadius = radius
	}
}

func applyRootLayoutStyle(rs *RuntimeStyle, root dsl.Element) {
	if h, ok := toInt(root.GetProp("height")); ok && h > 0 {
		rs.Height = h
	}
	if v, ok := root.GetProp("backendTarget").(string); ok && v != "" {
		rs.BackendTarget = v
	}
	if v, ok := root.GetProp("position").(string); ok && v != "" {
		rs.Position = v
	}
	applyRootFontRefreshStyle(rs, root)
}

func applyRootFontRefreshStyle(rs *RuntimeStyle, root dsl.Element) {
	if v, ok := root.GetProp("font").(string); ok && v != "" {
		rs.Font = v
	}
	if hz, ok := toInt(root.GetProp("maxUpdateHz")); ok && hz > 0 {
		rs.MaxUpdateHz = hz
	}
}

func applyRootWindowIdentityStyle(rs *RuntimeStyle, root dsl.Element) {
	if v, ok := root.GetProp("windowRole").(string); ok && v != "" {
		rs.WindowRole = display.WindowRole(v)
	}
	if v, ok := root.GetProp("windowName").(string); ok && v != "" {
		rs.WindowName = v
	}
	if v, ok := root.GetProp("windowClass").(string); ok && v != "" {
		rs.WindowClass = v
	}
	if v, ok := root.GetProp("instanceName").(string); ok && v != "" {
		rs.InstanceName = v
	}
}

func applyRootMonitorStyle(rs *RuntimeStyle, root dsl.Element) {
	if v, ok := root.GetProp("monitorID").(string); ok && v != "" {
		rs.MonitorID = v
	}
	if x, ok := toInt(root.GetProp("monitorX")); ok {
		rs.MonitorX = x
	}
	if y, ok := toInt(root.GetProp("monitorY")); ok {
		rs.MonitorY = y
	}
	if w, ok := toInt(root.GetProp("monitorWidth")); ok && w > 0 {
		rs.MonitorWidth = w
	}
}

func applyStyleRuntimeStyle(rs *RuntimeStyle, style map[string]any) {
	applyBackendStyle(rs, style)
	applyWindowStyle(rs, style)
	applyFontStyle(rs, style)
	applyRefreshStyle(rs, style)
	applyWindowRoleStyle(rs, style)
}

func applyBackendStyle(rs *RuntimeStyle, style map[string]any) {
	if v, ok := style["backendTarget"].(string); ok && v != "" {
		rs.BackendTarget = v
	}
	if backend, ok := style["backend"].(map[string]any); ok {
		if target, ok := backend["target"].(string); ok && target != "" {
			rs.BackendTarget = target
		}
	}
}

func applyWindowStyle(rs *RuntimeStyle, style map[string]any) {
	if v, ok := style["position"].(string); ok && v != "" {
		rs.Position = v
	}
	if window, ok := style["window"].(map[string]any); ok {
		if pos, ok := window["position"].(string); ok && pos != "" {
			rs.Position = pos
		}
	}
}

func applyFontStyle(rs *RuntimeStyle, style map[string]any) {
	if v, ok := style["font"].(string); ok && v != "" {
		rs.Font = v
	}
	if font, ok := style["font"].(map[string]any); ok {
		if family, ok := font["family"].(string); ok && family != "" {
			rs.Font = family
		}
	}
}

func applyRefreshStyle(rs *RuntimeStyle, style map[string]any) {
	if hz, ok := toInt(style["maxUpdateHz"]); ok && hz > 0 {
		rs.MaxUpdateHz = hz
	}
	if refresh, ok := style["refresh"].(map[string]any); ok {
		if hz, ok := toInt(refresh["maxUpdateHz"]); ok && hz > 0 {
			rs.MaxUpdateHz = hz
		}
	}
}

func applyWindowRoleStyle(rs *RuntimeStyle, style map[string]any) {
	if v, ok := style["windowRole"].(string); ok && v != "" {
		rs.WindowRole = display.WindowRole(v)
	}
	if role, ok := style["window"].(map[string]any); ok {
		applyWindowRoleMap(rs, role)
	}
}

func applyWindowRoleMap(rs *RuntimeStyle, role map[string]any) {
	if v, ok := role["role"].(string); ok && v != "" && rs.WindowRole == "" {
		rs.WindowRole = display.WindowRole(v)
	}
	if v, ok := role["name"].(string); ok && v != "" && rs.WindowName == "" {
		rs.WindowName = v
	}
	applyWindowClassInstance(rs, role)
}

func applyWindowClassInstance(rs *RuntimeStyle, role map[string]any) {
	if v, ok := role["class"].(string); ok && v != "" && rs.WindowClass == "" {
		rs.WindowClass = v
	}
	if v, ok := role["instance"].(string); ok && v != "" && rs.InstanceName == "" {
		rs.InstanceName = v
	}
}

func toInt(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int32:
		return int(n), true
	case int64:
		return int(n), true
	case float64:
		return int(n), true
	default:
		return 0, false
	}
}

func parseThemeRenderColor(raw, field string, fallback components.RenderColor) components.RenderColor {
	if parsed, ok := parseHexRenderColor(raw); ok {
		return parsed
	}
	log.Warn("ui: invalid theme color; using fallback", "field", field, "value", raw)
	return fallback
}

func mustParseHexRenderColor(raw string) components.RenderColor {
	parsed, ok := parseHexRenderColor(raw)
	if !ok {
		panic("invalid hardcoded hex color: " + raw)
	}
	return parsed
}

func parseHexRenderColor(raw string) (components.RenderColor, bool) {
	value := strings.TrimSpace(raw)
	value = strings.TrimPrefix(value, "#")
	if len(value) != 6 && len(value) != 8 {
		return components.RenderColor{}, false
	}

	r, ok := parseHexByte(value[0:2])
	if !ok {
		return components.RenderColor{}, false
	}
	g, ok := parseHexByte(value[2:4])
	if !ok {
		return components.RenderColor{}, false
	}
	b, ok := parseHexByte(value[4:6])
	if !ok {
		return components.RenderColor{}, false
	}
	a := uint8(255)
	if len(value) == 8 {
		a, ok = parseHexByte(value[6:8])
		if !ok {
			return components.RenderColor{}, false
		}
	}

	return components.RenderColor{R: r, G: g, B: b, A: a}, true
}

func parseHexByte(value string) (uint8, bool) {
	parsed, err := strconv.ParseUint(value, 16, 8)
	if err != nil {
		return 0, false
	}
	return uint8(parsed), true
}

func toDisplayPosition(position string) display.Position {
	switch position {
	case positionBottom:
		return display.PositionBottom
	case positionLeft:
		return display.PositionLeft
	case positionRight:
		return display.PositionRight
	default:
		return display.PositionTop
	}
}

func resolveBackendType(target string) (string, error) {
	if target == "" {
		return display.DisplayX11, nil
	}
	if target == display.DisplayAuto {
		return display.DetectDisplay()
	}
	return target, nil
}

func applyWaylandRootWidth(style *RuntimeStyle, root dsl.Element, backendType string) {
	if backendType != runtimeBackendWayland || style.WindowRole != display.WindowRoleNormal || style.MonitorWidth != 0 {
		return
	}
	if width, ok := toInt(root.GetProp("width")); ok && width > 0 {
		style.MonitorWidth = width
	}
}

// FrameworkRuntime orchestrates rendering, event handling, and lifecycle for a UI bar.
// It bridges the DSL element tree, the display backend, the flux state store, and
// the canvas renderer.
type FrameworkRuntime struct {
	provider       RuntimeProvider
	root           dsl.Element
	style          RuntimeStyle
	backendType    string
	backend        display.Backend
	surface        display.BarSurface
	canvasRenderer renderpkg.CanvasRenderer
	fontManager    renderpkg.FontManager

	// renderMu serializes all rendering work. opentype.Face (and sfnt.Buffer inside)
	// is not concurrency-safe, so overlapping RenderFrame/CaptureScreenshot calls can panic.
	renderMu           sync.Mutex
	firstFrameRendered bool // guarded by renderMu; startup diagnostics only

	// renderReqCh coalesces render requests coming from store callbacks / input handlers.
	// Buffer=1 so bursts (e.g. typing) collapse into at most one pending render.
	renderReqCh chan struct{}

	running atomic.Bool

	mu                sync.RWMutex
	regions           []renderpkg.ClickRegion
	lastImage         *image.RGBA
	componentRegistry map[string]components.StateComponent
	dispatcher        *automation.Dispatcher
	store             *flux.Store
	popupStore        *flux.Store // guarded by renderMu; popup state changes only via dispatch
	unsubStores       []func()
}

// FrameworkDeps collects the dependencies required to create a FrameworkRuntime.
type FrameworkDeps struct {
	Backend      display.Backend
	FontManager  renderpkg.FontManager
	CanvasRender renderpkg.CanvasRenderer
}

// NewFrameworkRuntime creates a new FrameworkRuntime with the given provider and dependencies.
func NewFrameworkRuntime(provider RuntimeProvider, deps FrameworkDeps) (*FrameworkRuntime, error) {
	if provider == nil {
		return nil, fmt.Errorf("runtime provider is nil")
	}
	if deps.Backend == nil {
		return nil, fmt.Errorf("display backend is nil")
	}
	if deps.FontManager == nil {
		return nil, fmt.Errorf("font manager is nil")
	}
	if deps.CanvasRender == nil {
		return nil, fmt.Errorf("canvas renderer is nil")
	}

	root := provider.RuntimeRoot()
	style := runtimeStyleFromRoot(root)

	fonts := deps.FontManager
	canvasRenderer := deps.CanvasRender
	// The injected native backend is authoritative; keep legacy target resolution
	// for mocks and other backends that historically used the root's default.
	target := style.BackendTarget
	if deps.Backend.Name() == runtimeBackendWayland {
		target = deps.Backend.Name()
	}
	backendType, err := resolveBackendType(target)
	if err != nil {
		closeLogError(fonts)
		return nil, runtimeDisplayError("resolve backend type", err)
	}

	applyWaylandRootWidth(&style, root, backendType)

	backend := deps.Backend
	position := toDisplayPosition(style.Position)
	if err := backend.Init(&display.Config{Type: backendType, Position: position, Height: style.Height}); err != nil {
		closeLogError(backend, fonts)
		return nil, runtimeDisplayError("initialize display backend", err)
	}

	log.Info("ui: creating bar surface",
		"backend", backendType,
		"monitor_id", style.MonitorID,
		"monitor_geometry", fmt.Sprintf("%dx%d+%d+%d", style.MonitorWidth, style.Height, style.MonitorX, style.MonitorY),
		"position", style.Position,
	)

	surface, err := backend.CreateBar(display.BarOptions{
		Position:     position,
		Height:       style.Height,
		Width:        style.MonitorWidth,
		WindowRole:   style.WindowRole,
		WindowName:   style.WindowName,
		WindowClass:  style.WindowClass,
		InstanceName: style.InstanceName,
		Transparent:  style.WindowRadius > 0,
		MonitorID:    style.MonitorID,
		MonitorX:     style.MonitorX,
		MonitorY:     style.MonitorY,
	})
	if err != nil {
		closeLogError(backend, fonts)
		return nil, runtimeDisplayError("create bar surface", err)
	}

	rt := &FrameworkRuntime{
		provider:          provider,
		root:              root,
		style:             style,
		backendType:       backendType,
		backend:           backend,
		surface:           surface,
		canvasRenderer:    canvasRenderer,
		fontManager:       fonts,
		renderReqCh:       make(chan struct{}, 1),
		componentRegistry: make(map[string]components.StateComponent),
	}

	rt.dispatcher = automation.NewDispatcher()
	rt.setupFluxStore(provider)

	if windowSetter, ok := provider.(runtimeWindowSetter); ok {
		_, height := rt.frameSize()
		windowSetter.SetRuntimeWindow(surface.GetWindow(), height)
	}

	backend.SetClickHandler(rt.handleClickAction)
	backend.SetKeyHandler(rt.handleKeyAction)
	rt.setupStateChangeDispatcher()
	return rt, nil
}

func runtimeDisplayError(operation string, err error) error {
	wrapped := fmt.Errorf("toolkit/ui: %s: %w", operation, err)
	log.Error("toolkit/ui: display runtime failed", "operation", operation, "err", wrapped)
	return wrapped
}

func closeLogError(closers ...closeable) {
	for _, c := range closers {
		if c == nil {
			continue
		}
		if err := c.Close(); err != nil {
			log.Error("ui: close failed", "err", err)
		}
	}
}

func (rt *FrameworkRuntime) setupFluxStore(provider RuntimeProvider) {
	storeProvider, ok := provider.(FluxStoreProvider)
	if !ok {
		return
	}
	rt.store = storeProvider.FluxStore()
	if rt.store == nil {
		return
	}
	rt.dispatcher.SetDispatchFn(func(action automation.Action) {
		rt.store.Dispatch(flux.Action{Type: string(action.Type), Payload: action})
	})
	unsub := rt.store.SubscribeSelector(
		func(state flux.StateSnapshot) any { return state.LastAction },
		func(prev, next any) bool {
			nextAction, ok := next.(flux.Action)
			if !ok {
				return false
			}
			if !isFluxRenderRelevant(nextAction) {
				return true
			}
			if nextAction.Type == flux.ActionInvalidate {
				return false
			}
			return reflect.DeepEqual(prev, next)
		},
		func(selected any, _ flux.StateSnapshot) {
			if action, ok := selected.(flux.Action); !ok || action.Type != flux.ActionInvalidate {
				rt.applyFluxAction()
			}
			rt.requestRender()
		},
	)
	rt.unsubStores = append(rt.unsubStores, unsub)
}

func (rt *FrameworkRuntime) setupStateChangeDispatcher() {
	components.SetStateChangeDispatcher(func(id string, patch components.ComponentStatePatch) bool {
		// Component event handlers often hold the component's internal mutex while
		// emitting state changes. If we immediately reflect the patch back into the
		// same component via the flux subscription path, we can deadlock.
		//
		// Tag the action as component-originated so applyFluxComponentState can skip
		// the redundant SetState call.
		act := flux.ComponentSetStateAction(id, patch)
		act.Meta = map[string]any{"origin": "component"}
		rt.store.Dispatch(act)
		if patch.Focused != nil {
			if *patch.Focused {
				rt.store.Dispatch(flux.Action{Type: flux.ActionFocusSet, Payload: id, Meta: map[string]any{"origin": "component"}})
			} else {
				rt.store.Dispatch(flux.Action{Type: flux.ActionFocusClear, Meta: map[string]any{"origin": "component"}})
			}
		}
		return true
	})
}

// Register registers a stateful component under the given ID.
func (rt *FrameworkRuntime) Register(id string, comp components.StateComponent) {
	if id == "" || comp == nil {
		return
	}
	rt.mu.Lock()
	rt.componentRegistry[id] = comp
	rt.mu.Unlock()
	log.Info("ui: registered state component", "component_id", id)
}

func isFluxRenderRelevant(action flux.Action) bool {
	switch action.Type {
	case flux.ActionInvalidate, flux.ActionComponentSetState, flux.ActionInputSetState, flux.ActionDropdownSetState, flux.ActionSearchTowerSetState,
		flux.ActionFocusSet, flux.ActionFocusClear,
		string(automation.ActionSetState), string(automation.ActionFocus), string(automation.ActionBlur):
		return true
	default:
		return false
	}
}

func (rt *FrameworkRuntime) applyFluxAction() {
	if rt.store == nil {
		return
	}

	state := rt.store.GetState()
	if rt.applyFluxComponentState(state) {
		return
	}
	action, ok := state.LastAction.Payload.(automation.Action)
	if !ok {
		return
	}

	rt.mu.RLock()
	comp, exists := rt.componentRegistry[action.ComponentID]
	rt.mu.RUnlock()
	if !exists && action.Type != automation.ActionBlur {
		return
	}

	switch action.Type {
	case automation.ActionSetState:
		rt.applyFluxActionSetState(action, comp)
	case automation.ActionTypeText:
		rt.applyFluxActionTypeText(action, comp)
	case automation.ActionFocus:
		rt.applyFluxActionFocus(action, comp)
	case automation.ActionBlur:
		rt.applyFluxActionBlur()
	}
}

func (rt *FrameworkRuntime) applyFluxActionSetState(action automation.Action, comp components.StateComponent) {
	patch, ok := action.Payload.(components.ComponentStatePatch)
	if !ok {
		return
	}
	if err := comp.SetState(context.Background(), patch); err != nil {
		log.Error("ui: SetState failed", "componentID", action.ComponentID, "err", err)
	}
}

func (rt *FrameworkRuntime) applyFluxActionTypeText(action automation.Action, comp components.StateComponent) {
	text, ok := action.Payload.(string)
	if !ok {
		return
	}
	if err := comp.SetState(context.Background(), components.ComponentStatePatch{Value: text}); err != nil {
		log.Error("ui: SetState failed", "componentID", action.ComponentID, "err", err)
	}
}

func (rt *FrameworkRuntime) applyFluxActionFocus(_ automation.Action, comp components.StateComponent) {
	f := true
	if err := comp.SetState(context.Background(), components.ComponentStatePatch{Focused: &f}); err != nil {
		log.Error("ui: SetState (blur) failed", "err", err)
	}
}

func (rt *FrameworkRuntime) applyFluxActionBlur() {
	focusedID, _ := rt.focusedFromFlux()
	if focusedID == "" {
		return
	}
	rt.mu.RLock()
	focusedComp, found := rt.componentRegistry[focusedID]
	rt.mu.RUnlock()
	if !found {
		return
	}
	f := false
	if err := focusedComp.SetState(context.Background(), components.ComponentStatePatch{Focused: &f}); err != nil {
		log.Error("ui: SetState (blur) failed", "componentID", focusedID, "err", err)
	}
}

func (rt *FrameworkRuntime) focusedFromFlux() (string, bool) {
	if rt.store == nil {
		return "", false
	}
	state := rt.store.GetState()
	focused, ok := state.Data["focused"].(string)
	return focused, ok
}

func (rt *FrameworkRuntime) applyFluxComponentState(state flux.State) bool {
	payload, ok := state.LastAction.Payload.(flux.ComponentStateActionPayload)
	if !ok || payload.ComponentID == "" {
		return false
	}

	// If this patch came from the component itself (via DispatchStateChange), the
	// component has already applied the patch under its own lock. Re-applying it
	// here is redundant and can deadlock.
	if origin, ok := state.LastAction.Meta["origin"].(string); ok && origin == "component" {
		return true
	}

	rt.mu.RLock()
	comp, exists := rt.componentRegistry[payload.ComponentID]
	rt.mu.RUnlock()
	if !exists {
		return false
	}
	if err := comp.SetState(context.Background(), payload.Patch); err != nil {
		log.Error("ui: SetState failed", "componentID", payload.ComponentID, "err", err)
	}
	return true
}

func (rt *FrameworkRuntime) click(x, y int) error {
	return rt.clickWithButton(x, y, 0)
}

func clickPayloadForButton(moduleName, payload string, button int) string {
	if payload == "" {
		return ""
	}

	if moduleName == "volume" || moduleName == "microphone" {
		switch button {
		case 4:
			return scrollPayloadUp
		case 5:
			return scrollPayloadDown
		}
	}

	return payload
}

func (rt *FrameworkRuntime) clickWithButton(x, y, button int) error {
	// Copy the regions under lock, then handle the click outside the lock.
	// Click handlers may dispatch flux actions, which can synchronously trigger
	// renders; holding rt.mu while invoking handlers can deadlock.
	rt.mu.RLock()
	regions := make([]renderpkg.ClickRegion, len(rt.regions))
	copy(regions, rt.regions)
	rt.mu.RUnlock()

	if rt.clickPopup(x, y, button, regions) {
		return nil
	}

	point := image.Pt(x, y)
	for i := len(regions) - 1; i >= 0; i-- {
		region := regions[i]
		if !point.In(region.Bounds) || region.EventPayload == "" {
			continue
		}

		// Blur any focused input when clicking outside an input field.
		rt.blurIfNotInput(region.EventPayload)

		payload := clickPayloadForButton(region.ModuleName, region.EventPayload, button)
		if payload == "" {
			return nil
		}

		handled := false
		if region.ModuleName != "" {
			if dispatcher, ok := rt.provider.(runtimeEventDispatcher); ok {
				handled = dispatcher.DispatchModuleEvent(context.Background(), region.ModuleName, payload)
			}
		}

		if !handled {
			InvokeClickHandler(payload)
		}

		return nil
	}
	// Clicked on empty space (no region hit): blur.
	rt.blurIfNotInput("")
	return nil
}

// blurIfNotInput blurs the currently focused component when the clicked payload
// does not belong to an input field.
func (rt *FrameworkRuntime) blurIfNotInput(payload string) {
	if strings.HasPrefix(payload, "input:") {
		return
	}
	if err := rt.Blur(); err != nil {
		log.Error("ui: blur on click failed", "err", err)
	}
}

func (rt *FrameworkRuntime) handleClickAction(action interface{}) error {
	switch a := action.(type) {
	case display.ClickPoint:
		return rt.clickWithButton(a.X, a.Y, a.Button)
	case *display.ClickPoint:
		if a == nil {
			return nil
		}
		return rt.clickWithButton(a.X, a.Y, a.Button)
	default:
		return nil
	}
}

func (rt *FrameworkRuntime) handleKeyAction(keySym uint32) error {
	// First, let the focused component handle the key directly (e.g. input typing).
	focusedID, _ := rt.focusedFromFlux()
	if focusedID != "" {
		rt.forwardKeyToFocused(focusedID, keySym)
	}

	// Bubble the key event up the component tree.
	rt.bubbleKeyEvent(keySym, focusedID)
	return nil
}

func (rt *FrameworkRuntime) forwardKeyToFocused(focusedID string, keySym uint32) {
	rt.mu.RLock()
	comp, exists := rt.componentRegistry[focusedID]
	rt.mu.RUnlock()
	if !exists {
		return
	}
	if keyed, ok := comp.(components.FocusedKeyComponent); ok {
		_ = keyed.HandleFocusedKey(keySym)
	}
}

func (rt *FrameworkRuntime) bubbleKeyEvent(keySym uint32, focusedID string) {
	nodeTreeProvider, ok := rt.provider.(componentNodeTreeProvider)
	if !ok {
		return
	}
	root := nodeTreeProvider.ComponentNodeTree()
	if root == nil {
		return
	}

	start := root
	if focusedID != "" {
		if n := findNodeByComponentID(root, focusedID); n != nil {
			start = n
		}
	}

	evt := &dsl.KeyEvent{KeySym: keySym}
	for n := start; n != nil; n = n.Parent {
		if fn, ok := n.Element.Props["onKeyPress"].(func(*dsl.KeyEvent)); ok {
			fn(evt)
			if evt.PropagationStopped() {
				return
			}
		}
	}
}

func findNodeByComponentID(root *components.Node, id string) *components.Node {
	if root == nil {
		return nil
	}
	if root.Component != nil {
		if sc, ok := root.Component.(components.StateComponent); ok {
			if sc.ID() == id {
				return root
			}
		}
	}
	for _, child := range root.Children {
		if found := findNodeByComponentID(child, id); found != nil {
			return found
		}
	}
	return nil
}

func (rt *FrameworkRuntime) renderTreeToImage(trees []*components.RenderTree, width, height int) (*image.RGBA, []renderpkg.ClickRegion, error) {
	bgColor := mustParseHexRenderColor("#1e1e1eff")
	fgColor := mustParseHexRenderColor("#c8c8c8ff")
	if rt.style.WindowRadius > 0 {
		bgColor = components.RenderColor{}
	}
	bg := &bgColor
	fg := &fgColor
	renderTheme := rt.canvasRenderer.Theme()
	renderTheme.ModuleGap = effectiveModuleGap(rt.root)
	rt.canvasRenderer.SetTheme(renderTheme)

	layoutUnits := ComputeTopLevelLayoutUnits(rt.root, trees, width, height, rt.canvasRenderer.MeasureNodeDimensions)
	if len(layoutUnits) == 0 {
		// Fallback: compute flex layout from the DSL tree when the top-level child
		// wraps a flex container (e.g. scrollable > flex). This preserves column/row
		// direction and justify/align for non-module component trees.
		layoutUnits = computeFallbackFlexLayout(rt.root, trees, width, height, rt.canvasRenderer.MeasureNodeDimensions)
	}
	img, newRegions, err := rt.canvasRenderer.Image(trees, width, height, bg, fg, layoutUnits)
	if err != nil {
		return nil, nil, err
	}

	if rt.style.WindowRadius > 0 {
		renderpkg.ClipRoundedImage(img, rt.style.WindowRadius)
	}
	if offsetSetter, ok := rt.provider.(runtimeModuleOffsetSetter); ok {
		if trayX, ok := moduleLeftBound(newRegions, "traybar"); ok {
			offsetSetter.SetModuleOffset("traybar", trayX)
		}
	}

	rt.mu.Lock()
	rt.regions = newRegions
	rt.lastImage = img
	rt.mu.Unlock()

	return img, newRegions, nil
}

// computeFallbackFlexLayout computes tree positions from the DSL flex layout when
// the top-level child is not a direct flex (e.g., wrapped in a scrollable).
// measureNode returns (width, height).
func computeFallbackFlexLayout(root dsl.Element, trees []*components.RenderTree, parentW, parentH int, measureNode func(*components.RenderNode) (int, int)) []components.LayoutUnit {
	outer, ok := findWrappedFlex(root, trees)
	if !ok {
		return nil
	}

	items := buildFallbackFlexItems(outer, trees, parentH, measureNode)
	container := propsToContainer(outer.Props)
	rects := flex.Compute(container, parentW, parentH, items)
	return buildFallbackLayoutUnits(rects, trees, parentH)
}

// findWrappedFlex walks through wrapper elements (e.g. scrollable) to find the
// first flex container whose children match the flattened trees.
func findWrappedFlex(root dsl.Element, trees []*components.RenderTree) (dsl.Element, bool) {
	if root.Type != elementTypeWindow || len(root.Children) == 0 || len(trees) == 0 {
		return dsl.Element{}, false
	}
	outer := root.Children[0]
	for outer.Type != elementTypeFlex {
		if len(outer.Children) == 0 {
			return dsl.Element{}, false
		}
		outer = outer.Children[0]
	}
	if len(outer.Children) != len(trees) {
		return dsl.Element{}, false
	}
	return outer, true
}

func buildFallbackFlexItems(outer dsl.Element, trees []*components.RenderTree, parentH int, measureNode func(*components.RenderNode) (int, int)) []flex.Item {
	items := make([]flex.Item, 0, len(trees))
	container := propsToContainer(outer.Props)
	for i := range trees {
		item := propsToItem(outer.Children[i].Props)
		if trees[i] != nil && trees[i].Root != nil {
			w, h := measureNode(trees[i].Root)
			item.IntrinsicW = w
			if item.IntrinsicH <= 0 {
				item.IntrinsicH = h
			}
		}
		// Stretch cross-axis for row layouts when no intrinsic height is set.
		if item.IntrinsicH <= 0 && container.Direction == flex.Row {
			item.IntrinsicH = parentH
		}
		items = append(items, item)
	}
	return items
}

func buildFallbackLayoutUnits(rects []flex.Rect, trees []*components.RenderTree, parentH int) []components.LayoutUnit {
	units := make([]components.LayoutUnit, 0, len(rects))
	for i, rect := range rects {
		if i >= len(trees) {
			break
		}
		contentH := parentH
		if trees[i] == nil || trees[i].Root == nil || trees[i].Root.Type != components.RenderNodeContainer {
			contentH = rect.H
		}
		units = append(units, components.LayoutUnit{
			Name:          "unit",
			ModuleIndices: []int{i},
			Width:         rect.W,
			XOffset:       rect.X,
			YOffset:       rect.Y,
			ContentHeight: contentH,
			Justify:       "flex-start",
		})
	}
	return units
}

func (rt *FrameworkRuntime) renderToImage(ctx context.Context) (*image.RGBA, error) {
	rt.renderMu.Lock()
	defer rt.renderMu.Unlock()

	tree, err := rt.provider.Render(ctx)
	if err != nil {
		return nil, err
	}
	trees := FlattenRenderTree(tree)

	width := 1920
	height := rt.style.Height
	if height <= 0 {
		height = 30
	}
	if geom, ok := rt.provider.(runtimeWindowGeometryProvider); ok {
		if w, h, _ := geom.RuntimeWindowGeometry(tree); w > 0 {
			width = w
			if h > 0 {
				height = h
			}
		}
	}

	if rt.backendType == runtimeBackendWayland {
		width, height = rt.frameSize()
	}

	img, _, err := rt.renderTreeToImage(trees, width, height)
	return img, err
}

// RenderFrame renders a single frame: it re-renders the provider tree, flattens it,
// computes layout, creates X11 sub-windows, and renders the content.
func (rt *FrameworkRuntime) RenderFrame(ctx context.Context) error {
	rt.renderMu.Lock()
	defer rt.renderMu.Unlock()

	started := time.Now()
	tree, err := rt.provider.Render(ctx)
	if err != nil {
		return err
	}
	providerElapsed := time.Since(started)
	trees := FlattenRenderTree(tree)

	width, height := rt.frameSize()
	if err := rt.applyWindowGeometry(tree, &width, &height); err != nil {
		return err
	}

	drawStarted := time.Now()
	img, newRegions, err := rt.renderTreeToImage(trees, width, height)
	if err != nil {
		return err
	}

	drawElapsed := time.Since(drawStarted)
	updateStarted := time.Now()
	if err := rt.surface.Update(img, newRegions, rt.click, rt.hover); err != nil {
		return runtimeDisplayError("update surface", err)
	}
	if !rt.firstFrameRendered {
		log.Info("ui: initial frame submitted", "provider_elapsed", providerElapsed, "draw_elapsed", drawElapsed, "surface_update_elapsed", time.Since(updateStarted), "elapsed", time.Since(started))
		rt.firstFrameRendered = true
	}
	return nil
}

func (rt *FrameworkRuntime) frameSize() (int, int) {
	width := rt.surface.GetWidth()
	if width <= 0 {
		width = 1920
	}
	height := rt.style.Height
	if height <= 0 || rt.backendType == runtimeBackendWayland {
		height = rt.surface.GetHeight()
	}
	return width, height
}

func (rt *FrameworkRuntime) applyWindowGeometry(tree *components.RenderTree, width, height *int) error {
	// Wayland sizes are negotiated at creation and on configure events. Reapplying
	// app geometry each frame would override compositor resizes; positioning is
	// compositor-controlled even when the app requests a centered window.
	if rt.backendType == runtimeBackendWayland {
		return nil
	}
	geom, ok := rt.provider.(runtimeWindowGeometryProvider)
	if !ok {
		return nil
	}
	w, h, center := geom.RuntimeWindowGeometry(tree)
	if w <= 0 && h <= 0 {
		return nil
	}
	if w > 0 {
		*width = w
	}
	if h > 0 {
		*height = h
	}
	if err := rt.surface.SetSize(*width, *height); err != nil {
		return err
	}
	if center {
		return rt.centerWindow(*width, *height)
	}
	return nil
}

func (rt *FrameworkRuntime) centerWindow(w, h int) error {
	ss, ok := rt.surface.(screenSizeProvider)
	if !ok {
		return nil
	}
	sw, sh := ss.GetScreenSize()
	if sw <= 0 || sh <= 0 {
		return nil
	}
	x := (sw - w) / 2
	if x < 0 {
		x = 0
	}
	y := (sh - h) / 2
	if y < 0 {
		y = 0
	}
	return rt.surface.SetPosition(x, y)
}

// CaptureScreenshot returns a screenshot of the current frame buffer.
func (rt *FrameworkRuntime) CaptureScreenshot(ctx context.Context) (image.Image, error) {
	img, err := rt.renderToImage(ctx)
	if err != nil {
		return nil, err
	}
	return img, nil
}

// LastImage returns the most recently rendered frame image.
func (rt *FrameworkRuntime) LastImage() image.Image {
	rt.mu.RLock()
	defer rt.mu.RUnlock()
	return rt.lastImage
}

func effectiveModuleGap(root dsl.Element) int {
	if root.Type != "window" || len(root.Children) == 0 {
		return 0
	}

	outer := root.Children[0]
	if outer.Type != elementTypeFlex || len(outer.Children) == 0 {
		return 0
	}

	for _, child := range outer.Children {
		if child.Type != elementTypeFlex {
			continue
		}
		return convertGap(propValue(child.Props, "gap"))
	}

	return 0
}

func moduleLeftBound(regions []renderpkg.ClickRegion, moduleName string) (int, bool) {
	found := false
	minX := 0
	for _, region := range regions {
		if region.ModuleName != moduleName {
			continue
		}
		if region.Bounds.Dx() <= 0 {
			continue
		}
		if !found || region.Bounds.Min.X < minX {
			minX = region.Bounds.Min.X
			found = true
		}
	}

	return minX, found
}

// Run starts the main event loop for the framework runtime.
func (rt *FrameworkRuntime) Run(ctx context.Context) error {
	rt.running.Store(true)
	defer rt.running.Store(false)
	if rt.renderReqCh == nil {
		rt.renderReqCh = make(chan struct{}, 1)
	}

	if err := rt.RenderFrame(ctx); err != nil {
		return err
	}
	rt.registerRuntimeComponents()
	showStarted := time.Now()
	if err := rt.surface.Show(); err != nil {
		return runtimeDisplayError("show surface", err)
	}
	log.Info("ui: surface shown", "elapsed", time.Since(showStarted))

	rt.startAutomationFromEnv(ctx)
	return rt.runEventLoop(ctx)
}

func (rt *FrameworkRuntime) runEventLoop(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	tick := time.Second / time.Duration(rt.style.MaxUpdateHz)
	ticker := time.NewTicker(tick)
	defer ticker.Stop()

	errCh := make(chan error, 1)
	go func() {
		log.Info("ui: backend event processing starting", "backend", rt.backendType)
		err := rt.backend.ProcessEvents(ctx)
		if err != nil && !shouldIgnoreProcessEventsErr(err) {
			errCh <- err
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-errCh:
			return runtimeDisplayError("process display events", err)
		case <-rt.renderReqCh:
			if err := rt.RenderFrame(ctx); err != nil {
				return err
			}
		case <-ticker.C:
			if err := rt.RenderFrame(ctx); err != nil {
				return err
			}
		}
	}
}

func shouldIgnoreProcessEventsErr(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

func (rt *FrameworkRuntime) requestRender() {
	// Never render synchronously from the Flux subscription callback.
	//
	// Rendering may call back into components (Render/Measure/Layout) while they hold
	// their internal locks during event handling/state emission, which can deadlock.
	// We only enqueue/coalesce a render request here; Run() or WaitUntilSettled() will
	// perform the actual render.
	select {
	case rt.renderReqCh <- struct{}{}:
	default:
	}
}

func (rt *FrameworkRuntime) registerRuntimeComponents() {
	registrarProvider, ok := rt.provider.(ComponentRegistrarProvider)
	if !ok {
		return
	}

	before := rt.registeredComponentIDs()
	log.Info("ui: component registration start", "registered_before", len(before))
	registrarProvider.RegisterComponents(rt)
	after := rt.registeredComponentIDs()
	log.Info("ui: component registration complete", "registered_after", len(after), "registered_added", len(after)-len(before))
	for _, id := range after {
		log.Debug("ui: registered component id", "component_id", id)
	}
}

func (rt *FrameworkRuntime) registeredComponentIDs() []string {
	rt.mu.RLock()
	defer rt.mu.RUnlock()
	ids := make([]string, 0, len(rt.componentRegistry))
	for id := range rt.componentRegistry {
		ids = append(ids, id)
	}
	return ids
}

func (rt *FrameworkRuntime) startAutomationFromEnv(ctx context.Context) {
	path := automationStepsPathFromEnv()
	if path == "" {
		return
	}
	steps, err := automation.LoadStepsFile(path)
	if err != nil {
		log.Warn("ui: failed to load automation steps", "file", path, "error", err)
		return
	}
	executor := automation.NewExecutor(rt, rt, rt)
	go func() {
		runCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		if execErr := executor.Execute(runCtx, steps); execErr != nil {
			if stepErr, ok := execErr.(*automation.ExecutionError); ok {
				log.Warn("ui: automation step failed",
					"file", path,
					"step", stepErr.Step,
					"kind", stepErr.Kind,
					"cause", stepErr.Cause,
				)
				return
			}
			log.Warn("ui: automation execution failed", "file", path, "error", execErr)
			return
		}
		log.Info("ui: automation steps completed", "file", path, "count", len(steps))
	}()
}

func automationStepsPathFromEnv() string {
	path := os.Getenv(automationStepsEnv)
	if path != "" {
		return path
	}
	return os.Getenv(automationStepsEnvUpper)
}

// Close tears down the framework runtime, closing the backend and surface.
func (rt *FrameworkRuntime) Close() error {
	for _, unsub := range rt.unsubStores {
		if unsub != nil {
			unsub()
		}
	}
	rt.unsubStores = nil
	components.SetStateChangeDispatcher(nil)

	var firstErr error
	closeIfNotNil(&firstErr, rt.surface)
	closeIfNotNil(&firstErr, rt.backend)
	closeIfNotNil(&firstErr, rt.fontManager)
	return firstErr
}

type closeable interface {
	Close() error
}

func closeIfNotNil(firstErr *error, c closeable) {
	if c == nil {
		return
	}
	err := c.Close()
	if err != nil && *firstErr == nil {
		*firstErr = err
	}
}

// Click simulates a user click on the component with the given ID.
//
// It prefers the real click-path (click regions -> payload -> handler) so that
// automation can catch regressions in focus/typing behavior.
func (rt *FrameworkRuntime) Click(id string) error {
	if id == "" {
		return fmt.Errorf("component id is empty")
	}
	if err := rt.ensureClickRegionsSnapshot(); err != nil {
		return err
	}
	regions, comp, err := rt.snapshotRegionsAndComponent(id)
	if err != nil {
		return err
	}
	if pos := automation.NewRegionLocator(regions).FindByID(id); pos != nil {
		return rt.clickWithButton(pos.X, pos.Y, 1)
	}

	// Fallback for older tests/code that relies on direct handler invocation.
	rt.invokeFallbackClick(comp)
	return nil
}

func (rt *FrameworkRuntime) ensureClickRegionsSnapshot() error {
	rt.mu.RLock()
	haveRegions := len(rt.regions) > 0
	rt.mu.RUnlock()
	if haveRegions {
		return nil
	}

	// Ensure we have a click-region snapshot when the runtime is fully constructed.
	if rt.provider == nil || rt.surface == nil || rt.canvasRenderer == nil {
		return nil
	}
	return rt.RenderFrame(context.Background())
}

func (rt *FrameworkRuntime) snapshotRegionsAndComponent(id string) ([]renderpkg.ClickRegion, components.StateComponent, error) {
	rt.mu.RLock()
	regions := make([]renderpkg.ClickRegion, len(rt.regions))
	copy(regions, rt.regions)
	comp, ok := rt.componentRegistry[id]
	rt.mu.RUnlock()
	if !ok {
		return nil, nil, fmt.Errorf("component %s not found", id)
	}
	return regions, comp, nil
}

func (rt *FrameworkRuntime) invokeFallbackClick(comp components.StateComponent) {
	if comp == nil {
		return
	}
	state := comp.GetState()
	if state.Type != "button" {
		return
	}
	if state.ID != "" && components.HasClickHandler(state.ID) {
		components.InvokeClickHandler(state.ID)
		return
	}
	if payload := fmt.Sprintf("%v", state.Value); payload != "" && components.HasClickHandler(payload) {
		components.InvokeClickHandler(payload)
		return
	}
}

// Type simulates a text input event on the component with the given ID.
func (rt *FrameworkRuntime) Type(id string, text string) error {
	rt.mu.RLock()
	comp, ok := rt.componentRegistry[id]
	rt.mu.RUnlock()
	if !ok {
		return fmt.Errorf("component %s not found", id)
	}
	if err := comp.SetState(context.Background(), components.ComponentStatePatch{Value: text}); err != nil {
		return err
	}
	if rt.store != nil {
		rt.store.Dispatch(flux.ComponentSetStateAction(id, components.ComponentStatePatch{Value: text}))
	}
	return nil
}

// Focus sets focus to the component with the given ID.
func (rt *FrameworkRuntime) Focus(id string) error {
	rt.mu.RLock()
	comp, ok := rt.componentRegistry[id]
	rt.mu.RUnlock()
	if !ok {
		return fmt.Errorf("component %s not found", id)
	}
	f := true
	if err := comp.SetState(context.Background(), components.ComponentStatePatch{Focused: &f}); err != nil {
		return err
	}
	if rt.store != nil {
		rt.store.Dispatch(flux.Action{Type: flux.ActionFocusSet, Payload: id})
	}
	return nil
}

// HandleKey dispatches a key symbol through the event bubbling chain.
func (rt *FrameworkRuntime) HandleKey(keySym uint32) error {
	return rt.handleKeyAction(keySym)
}

// Blur removes focus from the currently focused component.
func (rt *FrameworkRuntime) Blur() error {
	focused, ok := rt.focusedFromFlux()
	if !ok || focused == "" {
		return nil
	}
	rt.mu.RLock()
	comp, exists := rt.componentRegistry[focused]
	rt.mu.RUnlock()
	if exists {
		f := false
		if err := comp.SetState(context.Background(), components.ComponentStatePatch{Focused: &f}); err != nil {
			log.Error("ui: SetState (blur) failed", "err", err)
		}
	}
	if rt.store != nil {
		rt.store.Dispatch(flux.Action{Type: flux.ActionFocusClear})
	}
	return nil
}

// SetState applies a state patch to the component with the given ID.
func (rt *FrameworkRuntime) SetState(id string, patch automation.ComponentStatePatch) error {
	rt.mu.RLock()
	comp, ok := rt.componentRegistry[id]
	rt.mu.RUnlock()
	if ok {
		if err := comp.SetState(context.Background(), patch); err != nil {
			return err
		}
	}
	if rt.store != nil {
		rt.store.Dispatch(flux.ComponentSetStateAction(id, patch))
	}
	return nil
}

// GetState returns the current state for a component by ID.
func (rt *FrameworkRuntime) GetState(id string) (automation.ComponentState, bool) {
	if rt.store != nil {
		state := rt.store.GetState()
		componentsRaw, ok := state.Data["components"].(map[string]components.ComponentState)
		if ok {
			if comp, found := componentsRaw[id]; found {
				return comp, true
			}
		}
	}

	rt.mu.RLock()
	comp, ok := rt.componentRegistry[id]
	rt.mu.RUnlock()
	if !ok {
		return automation.ComponentState{}, false
	}
	return comp.GetState(), true
}

// GetAllState returns all component states from the flux store.
func (rt *FrameworkRuntime) GetAllState() map[string]automation.ComponentState {
	if rt.store == nil {
		return nil
	}
	state := rt.store.GetState()
	componentsRaw, ok := state.Data["components"].(map[string]components.ComponentState)
	if !ok {
		return nil
	}
	result := make(map[string]automation.ComponentState, len(componentsRaw))
	for k, v := range componentsRaw {
		result[k] = v
	}
	return result
}

// GetFocused returns the ID of the currently focused component.
func (rt *FrameworkRuntime) GetFocused() string {
	focused, _ := rt.focusedFromFlux()
	return focused
}

// Reset resets all component state and re-renders the frame.
func (rt *FrameworkRuntime) Reset() error {
	// Clear focused in flux
	if rt.store != nil {
		rt.store.Dispatch(flux.Action{Type: flux.ActionFocusClear})
	}
	// Reset all components via registry
	rt.mu.RLock()
	for _, comp := range rt.componentRegistry {
		if err := comp.SetState(context.Background(), components.ComponentStatePatch{}); err != nil {
			rt.mu.RUnlock()
			return err
		}
	}
	rt.mu.RUnlock()
	return rt.RenderFrame(context.Background())
}

// settleErrIfTimedOut returns a timeout error if waitCtx has exceeded its deadline.
// Returns nil if the context is still alive or was explicitly canceled.
func settleErrIfTimedOut(waitCtx context.Context, timeout time.Duration) error {
	if waitCtx.Err() == nil {
		return nil
	}
	if errors.Is(waitCtx.Err(), context.Canceled) {
		return nil
	}
	return fmt.Errorf("wait until settled timeout after %s", timeout)
}

// WaitUntilSettled waits until the UI has settled (no pending renders) or the timeout expires.
func (rt *FrameworkRuntime) WaitUntilSettled(ctx context.Context, timeout time.Duration) error {
	if timeout <= 0 {
		timeout = time.Second
	}
	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	renderOnce := false
	for {
		select {
		case <-rt.renderReqCh:
		default:
			if renderOnce {
				return nil
			}
		}

		err := rt.RenderFrame(waitCtx)
		renderOnce = true
		if err != nil {
			// Swallow render errors only when the context was explicitly cancelled.
			if waitCtx.Err() != nil && errors.Is(waitCtx.Err(), context.Canceled) {
				return nil
			}
			return fmt.Errorf("wait until settled render: %w", err)
		}
		if cerr := settleErrIfTimedOut(waitCtx, timeout); cerr != nil {
			return cerr
		}
	}
}

// VisibleTexts returns all visible text content in the current frame.
func (rt *FrameworkRuntime) VisibleTexts(ctx context.Context) ([]string, error) {
	tree, err := rt.provider.Render(ctx)
	if err != nil {
		return nil, err
	}
	if tree == nil || tree.Root == nil {
		return nil, nil
	}
	texts := make([]string, 0)
	collectVisibleTexts(tree.Root, &texts)
	return texts, nil
}

// HasText reports whether the given text is visible in the current frame.
func (rt *FrameworkRuntime) HasText(ctx context.Context, needle string) (bool, error) {
	texts, err := rt.VisibleTexts(ctx)
	if err != nil {
		return false, err
	}
	for _, text := range texts {
		if strings.Contains(text, needle) {
			return true, nil
		}
	}
	return false, nil
}

// HasComponent reports whether a component with the given ID is registered.
func (rt *FrameworkRuntime) HasComponent(id string) bool {
	rt.mu.RLock()
	_, ok := rt.componentRegistry[id]
	rt.mu.RUnlock()
	if ok {
		return true
	}
	if rt.store != nil {
		state := rt.store.GetState()
		componentsRaw, ok := state.Data["components"].(map[string]components.ComponentState)
		if ok {
			_, found := componentsRaw[id]
			return found
		}
	}
	return false
}

func collectVisibleTexts(node *components.RenderNode, texts *[]string) {
	if node == nil {
		return
	}
	if node.Type == components.RenderNodeText && node.Text != "" {
		*texts = append(*texts, node.Text)
	}
	for _, child := range node.Children {
		collectVisibleTexts(child, texts)
	}
}
