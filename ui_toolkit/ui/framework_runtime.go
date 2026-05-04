package ui

import (
	"context"
	"fmt"
	"image"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"

	"ui_toolkit/automation"
	display "ui_toolkit/displayer"
	dsl "ui_toolkit/dsl"
	"ui_toolkit/flux"
	"ui_toolkit/log"
	renderpkg "ui_toolkit/render"
	"ui_toolkit/ui/components"
)

type RuntimeProvider interface {
	Render(context.Context) (*components.RenderTree, error)
	RuntimeRoot() dsl.Element
}

type FluxStoreProvider interface {
	FluxStore() *flux.Store
}

type StateHubProvider interface {
	RegisterComponents(registrar components.ComponentRegistrar)
}

type runtimeWindowSetter interface {
	SetRuntimeWindow(window any, barHeight int)
}

type runtimeEventDispatcher interface {
	DispatchModuleEvent(ctx context.Context, moduleName, payload string) bool
}

type runtimeModuleOffsetSetter interface {
	SetModuleOffset(moduleName string, x int)
}

type runtimeWindowGeometryProvider interface {
	RuntimeWindowGeometry(tree *components.RenderTree) (width int, height int, center bool)
}

type screenSizeProvider interface {
	GetScreenSize() (width int, height int)
}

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
}

const (
	positionBottom    = "bottom"
	positionLeft      = "left"
	positionRight     = "right"
	scrollPayloadUp   = "up"
	scrollPayloadDown = "down"
)

func defaultRuntimeStyle() RuntimeStyle {
	return RuntimeStyle{
		BackendTarget: display.DisplayX11,
		Position:      "top",
		Height:        30,
		MaxUpdateHz:   30,
		WindowRole:    display.WindowRoleBar,
		WindowName:    "my_bar",
		WindowClass:   "MyBar",
		InstanceName:  "my_bar",
	}
}

func runtimeStyleFromRoot(root dsl.Element) RuntimeStyle {
	rs := defaultRuntimeStyle()
	applyRootRuntimeStyle(&rs, root)

	style, _ := root.GetProp("style").(map[string]any)
	if style == nil {
		return rs
	}

	applyStyleRuntimeStyle(&rs, style)
	return rs
}

func applyRootRuntimeStyle(rs *RuntimeStyle, root dsl.Element) {
	if h, ok := toInt(root.GetProp("height")); ok && h > 0 {
		rs.Height = h
	}
	if v, ok := root.GetProp("backendTarget").(string); ok && v != "" {
		rs.BackendTarget = v
	}
	if v, ok := root.GetProp("position").(string); ok && v != "" {
		rs.Position = v
	}
	if v, ok := root.GetProp("font").(string); ok && v != "" {
		rs.Font = v
	}
	if hz, ok := toInt(root.GetProp("maxUpdateHz")); ok && hz > 0 {
		rs.MaxUpdateHz = hz
	}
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
		if v, ok := role["role"].(string); ok && v != "" && rs.WindowRole == "" {
			rs.WindowRole = display.WindowRole(v)
		}
		if v, ok := role["name"].(string); ok && v != "" && rs.WindowName == "" {
			rs.WindowName = v
		}
		if v, ok := role["class"].(string); ok && v != "" && rs.WindowClass == "" {
			rs.WindowClass = v
		}
		if v, ok := role["instance"].(string); ok && v != "" && rs.InstanceName == "" {
			rs.InstanceName = v
		}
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

type FrameworkRuntime struct {
	provider       RuntimeProvider
	root           dsl.Element
	style          RuntimeStyle
	backendType    string
	backend        display.DisplayBackend
	surface        display.BarSurface
	canvasRenderer renderpkg.CanvasRenderer
	fontManager    renderpkg.FontManager

	mu          sync.RWMutex
	regions     []renderpkg.ClickRegion
	lastImage   *image.RGBA
	stateHub    *automation.StateHub
	dispatcher  *automation.Dispatcher
	store       *flux.Store
	unsubStores []func()
}

type FrameworkDeps struct {
	Backend      display.DisplayBackend
	FontManager  renderpkg.FontManager
	CanvasRender renderpkg.CanvasRenderer
}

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
	backendType, err := resolveBackendType(style.BackendTarget)
	if err != nil {
		_ = fonts.Close()
		return nil, fmt.Errorf("resolve backend type: %w", err)
	}

	backend := deps.Backend

	position := toDisplayPosition(style.Position)
	if err := backend.Init(&display.DisplayConfig{Type: backendType, Position: position, Height: style.Height}); err != nil {
		_ = backend.Close()
		_ = fonts.Close()
		return nil, fmt.Errorf("initialize display backend: %w", err)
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
		MonitorID:    style.MonitorID,
		MonitorX:     style.MonitorX,
		MonitorY:     style.MonitorY,
	})
	if err != nil {
		_ = backend.Close()
		_ = fonts.Close()
		return nil, fmt.Errorf("create bar surface: %w", err)
	}

	rt := &FrameworkRuntime{
		provider:       provider,
		root:           root,
		style:          style,
		backendType:    backendType,
		backend:        backend,
		surface:        surface,
		canvasRenderer: canvasRenderer,
		fontManager:    fonts,
		stateHub:       automation.NewStateHub(),
	}

	rt.dispatcher = automation.NewDispatcher(&automation.FrameworkRuntimeRef{
		StateHub: rt.stateHub,
		Mu:       &rt.mu,
		RenderFn: rt.RenderFrame,
	})

	if storeProvider, ok := provider.(FluxStoreProvider); ok {
		rt.store = storeProvider.FluxStore()
		if rt.store != nil {
			rt.dispatcher.SetDispatchFn(func(action automation.Action) {
				rt.store.Dispatch(flux.Action{Type: string(action.Type), Payload: action})
			})
			unsub := rt.store.SubscribeSelector(
				func(state flux.StateSnapshot) any { return state.LastAction },
				func(prev, next any) bool {
					nextAction, _ := next.(flux.Action)
					if !isFluxRenderRelevant(nextAction) {
						return true
					}
					return reflect.DeepEqual(prev, next)
				},
				func(_ any, _ flux.StateSnapshot) {
					rt.applyFluxAction()
					if err := rt.RenderFrame(context.Background()); err != nil {
						log.Warn("ui: flux-triggered render failed", "error", err)
					}
				},
			)
			rt.unsubStores = append(rt.unsubStores, unsub)
		}
	}

	if shProvider, ok := provider.(StateHubProvider); ok {
		shProvider.RegisterComponents(rt.stateHub)
	}

	if windowSetter, ok := provider.(runtimeWindowSetter); ok {
		windowSetter.SetRuntimeWindow(surface.GetWindow(), style.Height)
	}

	backend.SetClickHandler(rt.handleClickAction)
	backend.SetKeyHandler(rt.handleKeyAction)
	components.SetStateChangeDispatcher(func(id string, patch components.ComponentStatePatch) bool {
		if rt.store != nil {
			rt.store.Dispatch(flux.ComponentSetStateAction(id, patch))
			return true
		}
		if err := rt.SetState(id, patch); err != nil {
			log.Warn("ui: state dispatch failed", "component_id", id, "error", err)
			return false
		}
		return true
	})
	return rt, nil
}

func isFluxRenderRelevant(action flux.Action) bool {
	switch action.Type {
	case flux.ActionComponentSetState, flux.ActionInputSetState, flux.ActionDropdownSetState, flux.ActionSearchTowerSetState,
		string(automation.ActionSetState), string(automation.ActionFocus), string(automation.ActionBlur):
		return true
	default:
		return false
	}
}

func (rt *FrameworkRuntime) applyFluxAction() {
	if rt.store == nil || rt.stateHub == nil {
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

	comp, exists := rt.stateHub.Get(action.ComponentID)
	if !exists {
		return
	}

	switch action.Type {
	case automation.ActionSetState:
		if patch, ok := action.Payload.(components.ComponentStatePatch); ok {
			_ = comp.SetState(context.Background(), patch)
		}
	case automation.ActionFocus:
		f := true
		_ = comp.SetState(context.Background(), components.ComponentStatePatch{Focused: &f})
		rt.stateHub.SetFocused(action.ComponentID)
	case automation.ActionBlur:
		f := false
		_ = comp.SetState(context.Background(), components.ComponentStatePatch{Focused: &f})
		rt.stateHub.ClearFocused()
	}
}

func (rt *FrameworkRuntime) applyFluxComponentState(state flux.State) bool {
	payload, ok := state.LastAction.Payload.(flux.ComponentStateActionPayload)
	if !ok || payload.ComponentID == "" {
		return false
	}
	if rt.stateHub == nil {
		return false
	}
	comp, exists := rt.stateHub.Get(payload.ComponentID)
	if !exists {
		return false
	}
	_ = comp.SetState(context.Background(), payload.Patch)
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
	rt.mu.RLock()
	defer rt.mu.RUnlock()
	point := image.Pt(x, y)
	for i := len(rt.regions) - 1; i >= 0; i-- {
		region := rt.regions[i]
		if !point.In(region.Bounds) || region.EventPayload == "" {
			continue
		}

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
	return nil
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
	if rt.stateHub != nil {
		focused := rt.stateHub.GetFocused()
		if focused != "" {
			if comp, ok := rt.stateHub.Get(focused); ok {
				if keyed, ok := comp.(components.FocusedKeyComponent); ok {
					_ = keyed.HandleFocusedKey(keySym)
				}
			}
		}
	}
	return nil
}

func (rt *FrameworkRuntime) renderTreeToImage(trees []*components.RenderTree, width, height int) (*image.RGBA, []renderpkg.ClickRegion, error) {
	bgColor := mustParseHexRenderColor("#1e1e1eff")
	fgColor := mustParseHexRenderColor("#c8c8c8ff")
	bg := &bgColor
	fg := &fgColor
	renderTheme := rt.canvasRenderer.Theme()
	renderTheme.ModuleGap = effectiveModuleGap(rt.root)
	rt.canvasRenderer.SetTheme(renderTheme)

	layoutUnits := ComputeTopLevelLayoutUnits(rt.root, trees, width, height, rt.canvasRenderer.MeasureNode)
	img, newRegions, err := rt.canvasRenderer.Image(trees, width, height, bg, fg, layoutUnits)
	if err != nil {
		return nil, nil, err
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

func (rt *FrameworkRuntime) renderToImage(ctx context.Context) (*image.RGBA, []renderpkg.ClickRegion, error) {
	tree, err := rt.provider.Render(ctx)
	if err != nil {
		return nil, nil, err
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

	return rt.renderTreeToImage(trees, width, height)
}

func (rt *FrameworkRuntime) RenderFrame(ctx context.Context) error {
	tree, err := rt.provider.Render(ctx)
	if err != nil {
		return err
	}
	trees := FlattenRenderTree(tree)

	width := rt.surface.GetWidth()
	if width <= 0 {
		width = 1920
	}
	height := rt.style.Height
	if height <= 0 {
		height = rt.surface.GetHeight()
	}
	if geom, ok := rt.provider.(runtimeWindowGeometryProvider); ok {
		if w, h, center := geom.RuntimeWindowGeometry(tree); w > 0 || h > 0 {
			if w > 0 {
				width = w
			}
			if h > 0 {
				height = h
			}
			if err := rt.surface.SetSize(width, height); err != nil {
				return err
			}
			if center {
				if ss, ok := rt.surface.(screenSizeProvider); ok {
					sw, sh := ss.GetScreenSize()
					if sw > 0 && sh > 0 {
						x := (sw - width) / 2
						y := (sh - height) / 2
						if x < 0 {
							x = 0
						}
						if y < 0 {
							y = 0
						}
						if err := rt.surface.SetPosition(x, y); err != nil {
							return err
						}
					}
				}
			}
		}
	}

	img, newRegions, err := rt.renderTreeToImage(trees, width, height)
	if err != nil {
		return err
	}

	return rt.surface.Update(img, newRegions, rt.click, func(int, int, string) {})
}

func (rt *FrameworkRuntime) CaptureScreenshot(ctx context.Context) (image.Image, error) {
	img, _, err := rt.renderToImage(ctx)
	if err != nil {
		return nil, err
	}
	return img, nil
}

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
	if outer.Type != "flex" || len(outer.Children) == 0 {
		return 0
	}

	for _, child := range outer.Children {
		if child.Type != "flex" {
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

func (rt *FrameworkRuntime) Run(ctx context.Context) error {
	if err := rt.RenderFrame(ctx); err != nil {
		return err
	}
	if err := rt.surface.Show(); err != nil {
		return err
	}

	tick := time.Second / time.Duration(rt.style.MaxUpdateHz)
	ticker := time.NewTicker(tick)
	defer ticker.Stop()

	errCh := make(chan error, 1)
	go func() {
		err := rt.backend.ProcessEvents(ctx)
		if err != nil && err != context.Canceled {
			errCh <- err
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-errCh:
			return err
		case <-ticker.C:
			if err := rt.RenderFrame(ctx); err != nil {
				return err
			}
		}
	}
}

func (rt *FrameworkRuntime) Close() error {
	for _, unsub := range rt.unsubStores {
		if unsub != nil {
			unsub()
		}
	}
	rt.unsubStores = nil
	components.SetStateChangeDispatcher(nil)
	var firstErr error
	if rt.surface != nil {
		if err := rt.surface.Close(); err != nil {
			firstErr = err
		}
	}
	if rt.backend != nil {
		if err := rt.backend.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if rt.fontManager != nil {
		if err := rt.fontManager.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (rt *FrameworkRuntime) Click(id string) error {
	return rt.dispatcher.Dispatch(context.Background(), automation.Action{
		Type:        automation.ActionClick,
		ComponentID: id,
	})
}

func (rt *FrameworkRuntime) Type(id string, text string) error {
	return rt.dispatcher.Dispatch(context.Background(), automation.Action{
		Type:        automation.ActionTypeText,
		ComponentID: id,
		Payload:     text,
	})
}

func (rt *FrameworkRuntime) Focus(id string) error {
	return rt.dispatcher.Dispatch(context.Background(), automation.Action{
		Type:        automation.ActionFocus,
		ComponentID: id,
	})
}

func (rt *FrameworkRuntime) Blur() error {
	focused := rt.stateHub.GetFocused()
	if focused == "" {
		return nil
	}
	return rt.dispatcher.Dispatch(context.Background(), automation.Action{
		Type:        automation.ActionBlur,
		ComponentID: focused,
	})
}

func (rt *FrameworkRuntime) SetState(id string, patch automation.ComponentStatePatch) error {
	return rt.dispatcher.Dispatch(context.Background(), automation.Action{
		Type:        automation.ActionSetState,
		ComponentID: id,
		Payload:     patch,
	})
}

func (rt *FrameworkRuntime) GetState(id string) (automation.ComponentState, bool) {
	comp, ok := rt.stateHub.Get(id)
	if !ok {
		return automation.ComponentState{}, false
	}
	return comp.GetState(), true
}

func (rt *FrameworkRuntime) GetAllState() map[string]automation.ComponentState {
	return rt.stateHub.GetAllState()
}

func (rt *FrameworkRuntime) GetFocused() string {
	return rt.stateHub.GetFocused()
}

func (rt *FrameworkRuntime) Reset() error {
	rt.stateHub.ClearFocused()
	for _, comp := range rt.stateHub.GetAll() {
		if err := comp.SetState(context.Background(), components.ComponentStatePatch{}); err != nil {
			return err
		}
	}
	return rt.RenderFrame(context.Background())
}
