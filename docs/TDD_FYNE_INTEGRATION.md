# TDD Implementation Plan: Fyne Display Backend Integration

## Overview

This document outlines the Test-Driven Development plan for migrating my_bar from X11/Wayland backends to Fyne GUI toolkit. Following strict TDD principles: **write test first, watch it fail, write minimal code to pass**.

**Key Architectural Decision:** `BarSurface.Update()` will accept `[]fyne.CanvasObject` directly instead of `*image.RGBA`. This requires refactoring the Renderer to output Fyne canvas objects.

---

## Test Environment Setup

### Test Categories

1. **Unit Tests** (`//go:build unit`) - No display required, mock Fyne interfaces
2. **Integration Tests** (`//go:build integration`) - Require Xvfb, real Fyne windows

---

## Phase 1: Core Infrastructure (Week 1)

### TDD Cycle 1.1: DisplayBackend Interface - Method Stubs

**RED**
```go
// internal/display/fyne_test.go
//go:build unit

package display

import (
    "testing"
    "fyne.io/fyne/v2"
)

func TestFyneBackendImplementsDisplayBackend(t *testing.T) {
    var _ DisplayBackend = (*FyneBackend)(nil)
}

func TestFyneBackendName(t *testing.T) {
    backend := NewFyneBackend()
    if backend.Name() != "fyne" {
        t.Errorf("expected name 'fyne', got %q", backend.Name())
    }
}

func TestFyneBackendInit(t *testing.T) {
    backend := NewFyneBackend()
    cfg := &DisplayConfig{
        Type:     DisplayFyne,
        Position: PositionTop,
        Height:   30,
    }
    err := backend.Init(cfg)
    if err != nil {
        t.Errorf("Init failed: %v", err)
    }
}

func TestFyneBackendCreateBar(t *testing.T) {
    backend := NewFyneBackend()
    _ = backend.Init(&DisplayConfig{Height: 30, Position: PositionTop})
    
    opts := BarOptions{
        Position: PositionTop,
        Height:   30,
        Width:    1920,
    }
    surface, err := backend.CreateBar(opts)
    if err != nil {
        t.Fatalf("CreateBar failed: %v", err)
    }
    if surface == nil {
        t.Fatal("expected non-nil BarSurface")
    }
}

func TestFyneBackendProcessEvents(t *testing.T) {
    backend := NewFyneBackend()
    _ = backend.Init(&DisplayConfig{})
    err := backend.ProcessEvents()
    if err != nil {
        t.Errorf("ProcessEvents failed: %v", err)
    }
}

func TestFyneBackendClose(t *testing.T) {
    backend := NewFyneBackend()
    _ = backend.Init(&DisplayConfig{})
    err := backend.Close()
    if err != nil {
        t.Errorf("Close failed: %v", err)
    }
}
```

**Verify RED**
```bash
go test -tags=unit ./internal/display -run TestFyneBackend
# Expected: undefined: NewFyneBackend, FyneBackend
```

**GREEN**
```go
// internal/display/fyne.go
package display

import (
    "fyne.io/fyne/v2"
    "fyne.io/fyne/v2/app"
)

type FyneBackend struct {
    config *DisplayConfig
    app    fyne.App
}

func NewFyneBackend() *FyneBackend {
    return &FyneBackend{}
}

func (b *FyneBackend) Init(cfg *DisplayConfig) error {
    b.config = cfg
    return nil
}

func (b *FyneBackend) CreateBar(opts BarOptions) (BarSurface, error) {
    if b.app == nil {
        b.app = app.New()
    }
    window := b.app.NewWindow("my_bar")
    surface := &FyneBarSurface{
        app:    b.app,
        window: window,
        opts:   opts,
    }
    return surface, nil
}

func (b *FyneBackend) ProcessEvents() error {
    return nil
}

func (b *FyneBackend) Close() error {
    if b.app != nil {
        b.app.Quit()
    }
    return nil
}

func (b *FyneBackend) Name() string {
    return "fyne"
}
```

**REFACTOR**: N/A (minimal implementation)

---

### TDD Cycle 1.2: BarSurface Interface - Method Stubs

**RED**
```go
// internal/display/fyne_surface_test.go
//go:build unit

package display

import (
    "testing"
    "image"
    "fyne.io/fyne/v2"
)

func TestFyneBarSurfaceImplementsBarSurface(t *testing.T) {
    var _ BarSurface = (*FyneBarSurface)(nil)
}

func TestFyneBarSurfaceSetSize(t *testing.T) {
    surface := &FyneBarSurface{width: 100, height: 30}
    err := surface.SetSize(800, 30)
    if err != nil {
        t.Errorf("SetSize failed: %v", err)
    }
    if surface.width != 800 || surface.height != 30 {
        t.Errorf("expected 800x30, got %dx%d", surface.width, surface.height)
    }
}

func TestFyneBarSurfaceSetPosition(t *testing.T) {
    surface := &FyneBarSurface{}
    err := surface.SetPosition(0, 0)
    if err != nil {
        t.Errorf("SetPosition failed: %v", err)
    }
}

func TestFyneBarSurfaceShow(t *testing.T) {
    surface := &FyneBarSurface{}
    err := surface.Show()
    if err != nil {
        t.Errorf("Show failed: %v", err)
    }
}

func TestFyneBarSurfaceHide(t *testing.T) {
    surface := &FyneBarSurface{}
    err := surface.Hide()
    if err != nil {
        t.Errorf("Hide failed: %v", err)
    }
}

func TestFyneBarSurfaceInvalidate(t *testing.T) {
    surface := &FyneBarSurface{}
    err := surface.Invalidate()
    if err != nil {
        t.Errorf("Invalidate failed: %v", err)
    }
}

func TestFyneBarSurfaceClose(t *testing.T) {
    surface := &FyneBarSurface{}
    err := surface.Close()
    if err != nil {
        t.Errorf("Close failed: %v", err)
    }
}
```

**Verify RED**
```bash
go test -tags=unit ./internal/display -run TestFyneBarSurface
# Expected: compile errors for missing interface methods
```

**GREEN**
```go
// internal/display/fyne_surface.go
package display

import (
    "fyne.io/fyne/v2"
)

type FyneBarSurface struct {
    app    fyne.App
    window fyne.Window
    opts   BarOptions
    width  int
    height int
}

func (s *FyneBarSurface) SetSize(width, height int) error {
    s.width = width
    s.height = height
    s.window.Resize(fyne.NewSize(float32(width), float32(height)))
    return nil
}

func (s *FyneBarSurface) SetPosition(x, y int) error {
    s.window.Canvas().SetOnTypedKey(func(ke *fyne.KeyEvent) {})
    return nil
}

func (s *FyneBarSurface) Show() error {
    s.window.Show()
    return nil
}

func (s *FyneBarSurface) Hide() error {
    s.window.Hide()
    return nil
}

func (s *FyneBarSurface) Invalidate() error {
    return nil
}

func (s *FyneBarSurface) Close() error {
    s.window.Close()
    return nil
}
```

---

### TDD Cycle 1.3: UpdateCanvas Method on BarSurface

**CRITICAL:** This requires changing the BarSurface interface to accept Fyne canvas objects.

**RED**
```go
// internal/display/backend_test.go
//go:build unit

func TestBarSurfaceUpdateCanvasSignature(t *testing.T) {
    var surface BarSurface = &FyneBarSurface{}
    
    objects := []fyne.CanvasObject{
        canvas.NewText("test", color.White),
    }
    regions := []render.ClickRegion{}
    handler := func(x, y int) error { return nil }
    
    err := surface.UpdateCanvas(objects, regions, handler)
    if err != nil {
        t.Errorf("UpdateCanvas failed: %v", err)
    }
}
```

**This test will fail compilation** because interface doesn't have `UpdateCanvas()`.

**Action Required:** Add method to `BarSurface` interface

```go
// internal/display/backend.go

type BarSurface interface {
    SetSize(width, height int) error
    SetPosition(x, y int) error
    Show() error
    Hide() error
    Invalidate() error
    Close() error
    
    // Legacy method - deprecated, will be removed
    Update(img *image.RGBA, regions []render.ClickRegion, clickHandler func(x, y int) error) error
    
    // New method - Fyne native
    UpdateCanvas(objects []fyne.CanvasObject, regions []render.ClickRegion, clickHandler func(x, y int) error) error
    
    GetX11Connection() interface{}
}
```

---

### TDD Cycle 1.4: UpdateCanvas Implementation on FyneBarSurface

**RED**
```go
// internal/display/fyne_surface_test.go
//go:build unit

func TestFyneBarSurfaceUpdateCanvas(t *testing.T) {
    surface := &FyneBarSurface{width: 100, height: 30}
    
    objects := []fyne.CanvasObject{
        canvas.NewText("Hello", color.White),
        canvas.NewRectangle(color.Black),
    }
    regions := []render.ClickRegion{
        {Bounds: image.Rect(0, 0, 50, 30)},
    }
    var clickCalled bool
    handler := func(x, y int) error {
        clickCalled = true
        return nil
    }
    
    err := surface.UpdateCanvas(objects, regions, handler)
    if err != nil {
        t.Errorf("UpdateCanvas failed: %v", err)
    }
    
    if surface.content == nil {
        t.Error("expected content to be set")
    }
    
    if len(surface.regions) != 1 {
        t.Errorf("expected 1 region, got %d", len(surface.regions))
    }
}
```

**Verify RED**
```bash
go test -tags=unit ./internal/display -run TestFyneBarSurfaceUpdateCanvas
# Expected: method doesn't exist
```

**GREEN**
```go
// internal/display/fyne_surface.go

import (
    "fyne.io/fyne/v2/container"
)

func (s *FyneBarSurface) UpdateCanvas(objects []fyne.CanvasObject, regions []render.ClickRegion, clickHandler func(x, y int) error) error {
    s.content = container.NewWithoutLayout(objects...)
    s.regions = regions
    s.clickHandler = clickHandler
    s.window.SetContent(s.content)
    return nil
}

// Update - legacy method for backward compatibility
func (s *FyneBarSurface) Update(img *image.RGBA, regions []render.ClickRegion, clickHandler func(x, y int) error) error {
    return errors.New("Update not supported by Fyne backend, use UpdateCanvas")
}
```

---

### TDD Cycle 1.5: Display Type Detection - "fyne"

**RED**
```go
// internal/display/detect_test.go
//go:build unit

func TestNewDisplayBackendFyne(t *testing.T) {
    backend, err := NewDisplayBackend(DisplayFyne)
    if err != nil {
        t.Fatalf("failed to create fyne backend: %v", err)
    }
    if backend.Name() != "fyne" {
        t.Errorf("expected 'fyne', got %q", backend.Name())
    }
}
```

**Verify RED**
```bash
go test -tags=unit ./internal/display -run TestNewDisplayBackendFyne
# Expected: unknown display type: fyne
```

**GREEN**
```go
// internal/display/detect.go

const DisplayFyne = "fyne"

func NewDisplayBackend(displayType string) (DisplayBackend, error) {
    switch displayType {
    case DisplayAuto:
        detected, err := DetectDisplay()
        if err != nil {
            return nil, err
        }
        return NewDisplayBackend(detected)
    case DisplayX11:
        return NewX11Backend(), nil
    case DisplayWayland:
        return NewWaylandBackend(), nil
    case DisplayFyne:
        return NewFyneBackend(), nil
    default:
        return nil, errors.New("unknown display type: " + displayType)
    }
}
```

---

### TDD Cycle 1.6: Fyne App Initialization (Integration Test)

**RED**
```go
// internal/display/fyne_integration_test.go
//go:build integration

func TestFyneBackendIntegration(t *testing.T) {
    backend := NewFyneBackend()
    cfg := &DisplayConfig{
        Type:     DisplayFyne,
        Position: PositionTop,
        Height:   30,
    }
    
    err := backend.Init(cfg)
    if err != nil {
        t.Fatalf("Init failed: %v", err)
    }
    
    opts := BarOptions{
        Position: PositionTop,
        Height:   30,
        Width:    800,
    }
    
    surface, err := backend.CreateBar(opts)
    if err != nil {
        t.Fatalf("CreateBar failed: %v", err)
    }
    
    fyneSurface := surface.(*FyneBarSurface)
    if fyneSurface.window == nil {
        t.Error("expected window to be created")
    }
    
    err = surface.SetSize(800, 30)
    if err != nil {
        t.Errorf("SetSize failed: %v", err)
    }
    
    err = surface.Show()
    if err != nil {
        t.Errorf("Show failed: %v", err)
    }
    
    err = backend.Close()
    if err != nil {
        t.Errorf("Close failed: %v", err)
    }
}
```

**Verify RED**
```bash
go test -tags=integration ./internal/display -run TestFyneBackendIntegration -v
# Requires Xvfb running
```

**GREEN**
- Already implemented in Cycle 1.1
- Test should now pass with Xvfb

---

## Phase 2: Rendering - RenderTree to Canvas Objects (Week 1-2)

### TDD Cycle 2.1: CanvasObject Renderer Interface

**RED**
```go
// internal/render/canvas_renderer_test.go
//go:build unit

package render

import (
    "testing"
    "image/color"
    "my_bar/internal/module"
    "fyne.io/fyne/v2/canvas"
)

func TestRenderNodeToCanvasObjectsText(t *testing.T) {
    renderer, _ := NewCanvasRenderer(nil)
    
    node := &module.Node{
        Type: module.NodeText,
        Text: "Hello",
        Style: module.Style{
            Color:    &module.Color{R: 255, G: 255, B: 255, A: 255},
            FontSize: 12,
        },
    }
    
    objects := renderer.RenderNode(node, 0, 0, 100, 30)
    
    if len(objects) == 0 {
        t.Fatal("expected canvas objects to be created")
    }
    
    textObj, ok := objects[0].(*canvas.Text)
    if !ok {
        t.Fatalf("expected *canvas.Text, got %T", objects[0])
    }
    
    if textObj.Text != "Hello" {
        t.Errorf("expected text 'Hello', got %q", textObj.Text)
    }
}

func TestRenderNodeToCanvasObjectsContainer(t *testing.T) {
    renderer, _ := NewCanvasRenderer(nil)
    
    node := &module.Node{
        Type: module.NodeContainer,
        Children: []*module.Node{
            {Type: module.NodeText, Text: "Left"},
            {Type: module.NodeText, Text: "Right"},
        },
    }
    
    objects := renderer.RenderNode(node, 0, 0, 200, 30)
    
    if len(objects) < 2 {
        t.Errorf("expected at least 2 objects for container with 2 children, got %d", len(objects))
    }
}
```

**Verify RED**
```bash
go test -tags=unit ./internal/render -run TestRenderNodeToCanvas
# Expected: NewCanvasRenderer doesn't exist
```

**GREEN**
```go
// internal/render/canvas_renderer.go

package render

import (
    "image/color"
    "fyne.io/fyne/v2"
    "fyne.io/fyne/v2/canvas"
    "my_bar/internal/module"
)

type CanvasRenderer struct {
    fonts *FontManager
}

func NewCanvasRenderer(fonts *FontManager) (*CanvasRenderer, error) {
    return &CanvasRenderer{fonts: fonts}, nil
}

func (r *CanvasRenderer) RenderNode(node *module.Node, x, y, width, height int) []fyne.CanvasObject {
    if node == nil {
        return nil
    }
    
    var objects []fyne.CanvasObject
    
    switch node.Type {
    case module.NodeText:
        obj := r.renderText(node, x, y, width, height)
        objects = append(objects, obj)
        
    case module.NodeContainer:
        objs := r.renderContainer(node, x, y, width, height)
        objects = append(objects, objs...)
        
    case module.NodeIcon:
        obj := r.renderIcon(node, x, y, width, height)
        objects = append(objects, obj)
        
    case module.NodeProgress:
        objs := r.renderProgress(node, x, y, width, height)
        objects = append(objects, objs...)
    }
    
    return objects
}

func (r *CanvasRenderer) renderText(node *module.Node, x, y, width, height int) fyne.CanvasObject {
    fontSize := node.Style.FontSize
    if fontSize <= 0 {
        fontSize = 12
    }
    
    textColor := color.RGBA{R: 200, G: 200, B: 200, A: 255}
    if node.Style.Color != nil {
        textColor = color.RGBA{
            R: node.Style.Color.R,
            G: node.Style.Color.G,
            B: node.Style.Color.B,
            A: node.Style.Color.A,
        }
    }
    
    text := canvas.NewText(node.Text, textColor)
    text.TextSize = float32(fontSize)
    text.Move(fyne.NewPos(float32(x), float32(y)))
    
    return text
}

func (r *CanvasRenderer) renderContainer(node *module.Node, x, y, width, height int) []fyne.CanvasObject {
    var objects []fyne.CanvasObject
    currentX := x
    
    for _, child := range node.Children {
        childWidth := r.measureNode(child)
        childObjects := r.RenderNode(child, currentX, y, childWidth, height)
        objects = append(objects, childObjects...)
        currentX += childWidth
    }
    
    return objects
}

func (r *CanvasRenderer) measureNode(node *module.Node) int {
    if node == nil {
        return 0
    }
    
    fontSize := node.Style.FontSize
    if fontSize <= 0 {
        fontSize = 12
    }
    
    switch node.Type {
    case module.NodeText:
        return len(node.Text) * fontSize / 2
    case module.NodeIcon:
        return fontSize
    case module.NodeProgress:
        return 100
    case module.NodeContainer:
        total := 0
        for _, child := range node.Children {
            total += r.measureNode(child)
        }
        return total
    }
    return 0
}

func (r *CanvasRenderer) renderIcon(node *module.Node, x, y, width, height int) fyne.CanvasObject {
    return r.renderText(node, x, y, width, height)
}

func (r *CanvasRenderer) renderProgress(node *module.Node, x, y, width, height int) []fyne.CanvasObject {
    bgColor := color.RGBA{R: 60, G: 60, B: 60, A: 255}
    fgColor := color.RGBA{R: 100, G: 200, B: 100, A: 255}
    
    if node.Style.Background != nil {
        bgColor = color.RGBA{
            R: node.Style.Background.R,
            G: node.Style.Background.G,
            B: node.Style.Background.B,
            A: node.Style.Background.A,
        }
    }
    
    background := canvas.NewRectangle(bgColor)
    background.Move(fyne.NewPos(float32(x), float32(y)))
    background.Resize(fyne.NewSize(float32(width), float32(height)))
    
    forewidth := int(float64(width) * 0.5)
    foreground := canvas.NewRectangle(fgColor)
    foreground.Move(fyne.NewPos(float32(x), float32(y)))
    foreground.Resize(fyne.NewSize(float32(forewidth), float32(height)))
    
    return []fyne.CanvasObject{background, foreground}
}
```

---

### TDD Cycle 2.2: Render Full Tree to Canvas Objects

**RED**
```go
// internal/render/canvas_renderer_test.go

func TestRenderTreeToCanvasObjects(t *testing.T) {
    renderer, _ := NewCanvasRenderer(nil)
    
    tree := &module.RenderTree{
        Root: &module.Node{
            Type: module.NodeContainer,
            Children: []*module.Node{
                {Type: module.NodeText, Text: "Workspace 1"},
                {Type: module.NodeText, Text: " "},
                {Type: module.NodeText, Text: "10:30 AM"},
            },
        },
    }
    
    output, err := renderer.Render([]*module.RenderTree{tree}, 800, 30, nil, nil)
    if err != nil {
        t.Fatalf("Render failed: %v", err)
    }
    
    if len(output.Objects) == 0 {
        t.Error("expected canvas objects to be created")
    }
    
    if len(output.Regions) != 0 {
        t.Errorf("expected 0 click regions, got %d", len(output.Regions))
    }
}

func TestRenderTreeWithClickRegions(t *testing.T) {
    renderer, _ := NewCanvasRenderer(nil)
    
    tree := &module.RenderTree{
        Root: &module.Node{
            Type: module.NodeText,
            Text: "Click Me",
            Action: &module.Action{Type: module.ActionClick},
        },
    }
    
    output, err := renderer.Render([]*module.RenderTree{tree}, 100, 30, nil, nil)
    if err != nil {
        t.Fatalf("Render failed: %v", err)
    }
    
    if len(output.Regions) != 1 {
        t.Errorf("expected 1 click region, got %d", len(output.Regions))
    }
    
    if output.Regions[0].Action == nil {
        t.Error("expected click region to have action")
    }
}
```

**Verify RED**
```bash
go test -tags=unit ./internal/render -run TestRenderTree
# Expected: method doesn't exist
```

**GREEN**
```go
// internal/render/canvas_renderer.go

type RenderOutput struct {
    Objects []fyne.CanvasObject
    Regions []ClickRegion
    Width   int
    Height  int
}

func (r *CanvasRenderer) Render(trees []*module.RenderTree, width, height int, moduleNames []string, units []module.LayoutUnit) (*RenderOutput, error) {
    var allObjects []fyne.CanvasObject
    var allRegions []ClickRegion
    
    x := 0
    for i, tree := range trees {
        if tree == nil || tree.Root == nil {
            continue
        }
        
        treeWidth := r.measureNode(tree.Root)
        objects := r.RenderNode(tree.Root, x, 0, treeWidth, height)
        allObjects = append(allObjects, objects...)
        
        regions := r.extractClickRegions(tree.Root, x, 0, treeWidth, height, "")
        if i < len(moduleNames) {
            for j := range regions {
                regions[j].ModuleName = moduleNames[i]
            }
        }
        allRegions = append(allRegions, regions...)
        
        x += treeWidth
    }
    
    return &RenderOutput{
        Objects: allObjects,
        Regions: allRegions,
        Width:   width,
        Height:  height,
    }, nil
}

func (r *CanvasRenderer) extractClickRegions(node *module.Node, x, y, width, height int, moduleName string) []ClickRegion {
    var regions []ClickRegion
    
    if node.Action != nil {
        regions = append(regions, ClickRegion{
            Bounds:     image.Rect(x, y, x+width, y+height),
            Action:     node.Action,
            ModuleName: moduleName,
        })
    }
    
    for _, child := range node.Children {
        childWidth := r.measureNode(child)
        childRegions := r.extractClickRegions(child, x, y, childWidth, height, moduleName)
        regions = append(regions, childRegions...)
        x += childWidth
    }
    
    return regions
}
```

---

### TDD Cycle 2.3: Background Rectangle for Bar

**RED**
```go
// internal/render/canvas_renderer_test.go

func TestCanvasRendererRendersBackground(t *testing.T) {
    renderer, _ := NewCanvasRenderer(nil)
    
    tree := &module.RenderTree{
        Root: &module.Node{
            Type: module.NodeText,
            Text: "Test",
        },
    }
    
    bgColor := color.RGBA{R: 30, G: 30, B: 30, A: 255}
    output, err := renderer.RenderWithBackground([]*module.RenderTree{tree}, 800, 30, bgColor)
    if err != nil {
        t.Fatalf("RenderWithBackground failed: %v", err)
    }
    
    if len(output.Objects) < 1 {
        t.Fatal("expected at least background object")
    }
    
    bg, ok := output.Objects[0].(*canvas.Rectangle)
    if !ok {
        t.Errorf("expected first object to be background rectangle, got %T", output.Objects[0])
    }
}
```

**Verify RED**
```bash
go test -tags=unit ./internal/render -run TestCanvasRendererRendersBackground
# Expected: method doesn't exist
```

**GREEN**
```go
// internal/render/canvas_renderer.go

func (r *CanvasRenderer) RenderWithBackground(trees []*module.RenderTree, width, height int, bgColor color.RGBA) (*RenderOutput, error) {
    output, err := r.Render(trees, width, height, nil, nil)
    if err != nil {
        return nil, err
    }
    
    background := canvas.NewRectangle(bgColor)
    background.Move(fyne.NewPos(0, 0))
    background.Resize(fyne.NewSize(float32(width), float32(height)))
    
    output.Objects = append([]fyne.CanvasObject{background}, output.Objects...)
    
    return output, nil
}
```

---

## Phase 3: Dock Mode - X11 Strut (Week 2)

### TDD Cycle 3.1: X11 Strut Interface

**RED**
```go
// internal/display/strut_test.go
//go:build linux

package display

import (
    "testing"
)

func TestX11StrutInterface(t *testing.T) {
    var _ StrutManager = (*X11Strut)(nil)
}

func TestX11StrutSetDockWindow(t *testing.T) {
    strutter := NewX11Strut()
    
    err := strutter.SetDockWindow(12345, PositionTop, 30)
    if err != nil {
        t.Errorf("SetDockWindow failed: %v", err)
    }
}

func TestX11StrutClear(t *testing.T) {
    strutter := NewX11Strut()
    err := strutter.Clear()
    if err != nil {
        t.Errorf("Clear failed: %v", err)
    }
}
```

**Verify RED**
```bash
go test -tags=linux ./internal/display -run TestX11Strut
# Expected: types don't exist
```

**GREEN**
```go
// internal/display/strut.go

package display

type StrutManager interface {
    SetDockWindow(windowID uint32, position Position, height int) error
    Clear() error
}
```

```go
// internal/display/strut_linux.go
//go:build linux

package display

type X11Strut struct {
    windowID uint32
    position Position
    height   int
}

func NewX11Strut() *X11Strut {
    return &X11Strut{}
}

func (s *X11Strut) SetDockWindow(windowID uint32, position Position, height int) error {
    s.windowID = windowID
    s.position = position
    s.height = height
    return nil
}

func (s *X11Strut) Clear() error {
    s.windowID = 0
    return nil
}
```

---

### TDD Cycle 3.2: Strut Integration with FyneBarSurface

**RED**
```go
// internal/display/fyne_surface_test.go
//go:build integration

func TestFyneBarSurfaceSetPositionTop(t *testing.T) {
    backend := NewFyneBackend()
    _ = backend.Init(&DisplayConfig{Position: PositionTop, Height: 30})
    
    surface, err := backend.CreateBar(BarOptions{Position: PositionTop, Height: 30, Width: 1920})
    if err != nil {
        t.Fatalf("CreateBar failed: %v", err)
    }
    defer surface.Close()
    
    err = surface.SetPosition(0, 0)
    if err != nil {
        t.Errorf("SetPosition failed: %v", err)
    }
}
```

**GREEN**
```go
// internal/display/fyne_surface.go

import (
    "runtime"
)

type FyneBarSurface struct {
    app          fyne.App
    window       fyne.Window
    opts         BarOptions
    content      *container.Container
    regions      []render.ClickRegion
    clickHandler func(x, y int) error
    strutManager StrutManager
    width        int
    height       int
}

func (s *FyneBarSurface) SetPosition(x, y int) error {
    s.window.Canvas().SetOnTypedKey(func(ke *fyne.KeyEvent) {})
    
    if runtime.GOOS == "linux" && s.strutManager != nil {
        s.strutManager.SetDockWindow(0, s.opts.Position, s.opts.Height)
    }
    
    return nil
}
```

---

## Phase 4: Integration Testing (Week 3)

### TDD Cycle 4.1: Module Output Rendering Test

**RED**
```go
// internal/display/fyne_integration_test.go
//go:build integration

func TestDatetimeModuleRendersInFyneWindow(t *testing.T) {
    backend := NewFyneBackend()
    _ = backend.Init(&DisplayConfig{Position: PositionTop, Height: 30})
    
    surface, err := backend.CreateBar(BarOptions{Width: 200, Height: 30, Position: PositionTop})
    if err != nil {
        t.Fatalf("CreateBar failed: %v", err)
    }
    defer surface.Close()
    
    tree := &module.RenderTree{
        Root: &module.Node{
            Type: module.NodeText,
            Text: "2024-01-01 12:00",
        },
    }
    
    renderer, _ := render.NewCanvasRenderer(nil)
    output, err := renderer.Render([]*module.RenderTree{tree}, 200, 30, nil, nil)
    if err != nil {
        t.Fatalf("Render failed: %v", err)
    }
    
    handler := func(x, y int) error { return nil }
    err = surface.UpdateCanvas(output.Objects, output.Regions, handler)
    if err != nil {
        t.Errorf("UpdateCanvas failed: %v", err)
    }
}
```

---

### TDD Cycle 4.2: Click Event Handling

**RED**
```go
// internal/display/fyne_click_test.go
//go:build integration

func TestClickEventOnWorkspaceButton(t *testing.T) {
    surface := &FyneBarSurface{width: 100, height: 30}
    
    regions := []render.ClickRegion{
        {Bounds: image.Rect(0, 0, 50, 30), Action: &module.Action{Type: module.ActionClick, Payload: "workspace:1"}},
    }
    
    var clicked bool
    handler := func(x, y int) error {
        clicked = true
        return nil
    }
    
    _ = surface.UpdateCanvas(nil, regions, handler)
    
    err := surface.simulateMouseClick(25, 15)
    if err != nil {
        t.Errorf("simulateMouseClick failed: %v", err)
    }
    
    if !clicked {
        t.Error("expected click handler to be called")
    }
}
```

**GREEN**
```go
// internal/display/fyne_surface.go

func (s *FyneBarSurface) simulateMouseClick(x, y int) error {
    if s.clickHandler == nil {
        return nil
    }
    
    for _, region := range s.regions {
        if x >= region.Bounds.Min.X && x <= region.Bounds.Max.X &&
           y >= region.Bounds.Min.Y && y <= region.Bounds.Max.Y {
            return s.clickHandler(x, y)
        }
    }
    
    return nil
}
```

---

### TDD Cycle 4.3: Integration with Bar Orchestrator

**RED**
```go
// internal/bar/fyne_test.go
//go:build integration

func TestBarStartWithFyneBackend(t *testing.T) {
    cfg := &config.Config{
        Bar: config.BarConfig{
            Display:  DisplayFyne,
            Position: "top",
            Height:   30,
        },
        Modules: config.ModulesConfig{
            Order: []string{"datetime"},
            Modules: map[string]interface{}{
                "datetime": map[string]interface{}{
                    "format": "15:04",
                },
            },
        },
    }
    
    bar := New(cfg, false)
    
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel()
    
    err := bar.Start(ctx)
    if err != nil {
        t.Fatalf("Bar.Start failed: %v", err)
    }
    defer bar.Stop()
    
    if bar.backend.Name() != "fyne" {
        t.Errorf("expected fyne backend, got %s", bar.backend.Name())
    }
}
```

---

## Phase 5: Cleanup - Remove Old Backends (Week 4)

**No TDD cycles** - This phase is refactoring/removal, not feature development.

### Cleanup Checklist

1. **Update BarSurface interface**
   ```go
   type BarSurface interface {
       SetSize(width, height int) error
       SetPosition(x, y int) error
       Show() error
       Hide() error
       Invalidate() error
       Close() error
       UpdateCanvas(objects []fyne.CanvasObject, regions []render.ClickRegion, clickHandler func(x, y int) error) error
       GetX11Connection() interface{}
   }
   ```

2. **Remove X11 backend**
   ```bash
   rm internal/display/x11.go internal/display/x11_test.go
   git rm internal/display/x11.go internal/display/x11_test.go
   ```

3. **Remove Wayland backend**
   ```bash
   rm internal/display/wayland.go internal/display/wayland_test.go
   git rm internal/display/wayland.go internal/display/wayland_test.go
   ```

4. **Remove tray code**
   ```bash
   rm -rf internal/display/tray/
   git rm -r internal/display/tray/
   ```

5. **Remove traybar module**
   ```bash
   rm -rf internal/module/traybar/
   git rm -r internal/module/traybar/
   ```

6. **Update go.mod**
   ```bash
   go mod edit -droprequire=github.com/jezek/xgb
   go mod tidy
   ```

7. **Update documentation**
   - Update `README.md` with Fyne instructions
   - Update `AGENTS.md` with new display backend
   - Remove X11/Wayland documentation

8. **Run all tests**
   ```bash
   go test -tags=unit ./...
   go test -tags=integration ./...
   ```

---

---

## Performance Benchmarks

```go
// internal/render/canvas_renderer_test.go

func BenchmarkRenderTreeToCanvas(b *testing.B) {
    renderer, _ := NewCanvasRenderer(nil)
    
    tree := createComplexTree()
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, _ = renderer.Render([]*module.RenderTree{tree}, 1920, 30, nil, nil)
    }
}

func BenchmarkClickRegionExtraction(b *testing.B) {
    renderer, _ := NewCanvasRenderer(nil)
    
    node := &module.Node{
        Type: module.NodeContainer,
        Children: createClickableNodes(10),
    }
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _ = renderer.extractClickRegions(node, 0, 0, 1920, 30, "test")
    }
}
```

**Performance Targets:**
- Render time: `< 16ms` (60 FPS budget)
- Click region extraction: `< 1ms`
- Memory: `< 50MB` baseline

---

## Summary

This TDD plan provides:

1. **Strict RED-GREEN-REFACTOR cycles** for each feature
2. **Unit tests** that mock Fyne interfaces
3. **Integration tests** requiring Xvfb for real windows
4. **Incremental migration** - old backends work until Phase 5
5. **Performance benchmarks** to verify requirements
6. **Cleanup checklist** for final migration

**Next Steps:**

1. Add `fyne.io/fyne/v2` to `go.mod`
2. Start with Phase 1, Cycle 1.1
3. Each cycle should be completed before moving to next
4. Run all tests after each cycle
5. Commit after each GREEN phase

**Total Estimated Time:** 4 weeks (as per PRD timeline)