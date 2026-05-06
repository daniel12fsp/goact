package png

import (
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"

	display "toolkit/displayer"
	"toolkit/automation"
	"toolkit/render"
)

// mockRuntime is a fully controllable stub for the pngBackend.runtime interface.
type mockRuntime struct {
	clickCalled   []string
	typeCalled    []string
	typeText      []string
	focusCalled   []string
	blurCalled    bool
	setStateCalls []struct {
		id    string
		patch automation.ComponentStatePatch
	}
	getStateResult  automation.ComponentState
	getStateOK      bool
	getAllStateData map[string]automation.ComponentState
	focused         string
	resetErr        error
	renderErr       error
}

func (m *mockRuntime) Click(id string) error {
	m.clickCalled = append(m.clickCalled, id)
	return nil
}

func (m *mockRuntime) Type(id string, text string) error {
	m.typeCalled = append(m.typeCalled, id)
	m.typeText = append(m.typeText, text)
	return nil
}

func (m *mockRuntime) Focus(id string) error {
	m.focusCalled = append(m.focusCalled, id)
	return nil
}

func (m *mockRuntime) Blur() error {
	m.blurCalled = true
	return nil
}

func (m *mockRuntime) SetState(id string, patch automation.ComponentStatePatch) error {
	m.setStateCalls = append(m.setStateCalls, struct {
		id    string
		patch automation.ComponentStatePatch
	}{id, patch})
	return nil
}

func (m *mockRuntime) GetState(id string) (automation.ComponentState, bool) {
	return m.getStateResult, m.getStateOK
}

func (m *mockRuntime) GetAllState() map[string]automation.ComponentState {
	return m.getAllStateData
}

func (m *mockRuntime) GetFocused() string {
	return m.focused
}

func (m *mockRuntime) Reset() error {
	return m.resetErr
}

func (m *mockRuntime) RenderFrame(ctx context.Context) error {
	return m.renderErr
}

func TestPNGBackend_Name(t *testing.T) {
	backend := NewPNGBackend()
	if backend.Name() != "png" {
		t.Errorf("Name() = %q, want %q", backend.Name(), "png")
	}
}

func TestPNGBackend_Init(t *testing.T) {
	backend := NewPNGBackend()
	err := backend.Init(&display.DisplayConfig{
		Type:     "png",
		Position: display.PositionTop,
		Height:   30,
	})
	if err != nil {
		t.Errorf("Init() error = %v", err)
	}
	backend.Close()
}

func TestPNGBackend_CreateBar(t *testing.T) {
	backend := NewPNGBackend()
	surface, err := backend.CreateBar(display.BarOptions{
		Width:  1920,
		Height: 30,
	})
	if err != nil {
		t.Fatalf("CreateBar() error = %v", err)
	}
	if surface == nil {
		t.Fatal("CreateBar() returned nil surface")
	}
	if surface.GetWidth() != 1920 {
		t.Errorf("GetWidth() = %d, want %d", surface.GetWidth(), 1920)
	}
	if surface.GetHeight() != 30 {
		t.Errorf("GetHeight() = %d, want %d", surface.GetHeight(), 30)
	}
	surface.Close()
	backend.Close()
}

func TestPNGBackend_Update(t *testing.T) {
	tmpfile, err := os.CreateTemp("", "test_*.png")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	os.Setenv("UI_TOOLKIT_PNG_OUTPUT", tmpfile.Name())
	defer os.Unsetenv("UI_TOOLKIT_PNG_OUTPUT")

	backend := NewPNGBackend()
	surface, err := backend.CreateBar(display.BarOptions{
		Width:  100,
		Height: 100,
	})
	if err != nil {
		t.Fatalf("CreateBar() error = %v", err)
	}

	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	img.Set(50, 50, color.RGBA{R: 255, G: 0, B: 0, A: 255})

	err = surface.Update(img, nil, nil, nil)
	if err != nil {
		t.Errorf("Update() error = %v", err)
	}

	surface.Close()
	backend.Close()

	file, err := os.Open(tmpfile.Name())
	if err != nil {
		t.Errorf("Failed to open output file: %v", err)
	}
	defer file.Close()

	_, err = png.Decode(file)
	if err != nil {
		t.Errorf("Failed to decode PNG: %v", err)
	}
}

func TestPNGBackend_LegacyEnvFallback(t *testing.T) {
	os.Unsetenv("UI_TOOLKIT_PNG_OUTPUT")
	defer os.Unsetenv("UI_TOOLKIT_PNG_OUTPUT")

	tmpfile, err := os.CreateTemp("", "legacy_*.png")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	os.Setenv("MY_BAR_PNG_OUTPUT", tmpfile.Name())
	defer os.Unsetenv("MY_BAR_PNG_OUTPUT")

	backend := NewPNGBackend()
	surface, err := backend.CreateBar(display.BarOptions{Width: 100, Height: 100})
	if err != nil {
		t.Fatalf("CreateBar() error = %v", err)
	}

	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	img.Set(50, 50, color.RGBA{R: 0, G: 255, B: 0, A: 255})

	err = surface.Update(img, nil, nil, nil)
	if err != nil {
		t.Errorf("Update() error = %v", err)
	}

	surface.Close()
	backend.Close()

	file, err := os.Open(tmpfile.Name())
	if err != nil {
		t.Errorf("Failed to open output file: %v", err)
	}
	defer file.Close()

	_, err = png.Decode(file)
	if err != nil {
		t.Errorf("Failed to decode PNG: %v", err)
	}
}

func TestPNGBackend_GenericEnvPrecedence(t *testing.T) {
	tmpfileGeneric, err := os.CreateTemp("", "generic_*.png")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfileGeneric.Name())
	tmpfileGeneric.Close()

	tmpfileLegacy, err := os.CreateTemp("", "legacy_*.png")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfileLegacy.Name())
	tmpfileLegacy.Close()

	os.Setenv("UI_TOOLKIT_PNG_OUTPUT", tmpfileGeneric.Name())
	os.Setenv("MY_BAR_PNG_OUTPUT", tmpfileLegacy.Name())
	defer os.Unsetenv("UI_TOOLKIT_PNG_OUTPUT")
	defer os.Unsetenv("MY_BAR_PNG_OUTPUT")

	backend := NewPNGBackend()
	surface, err := backend.CreateBar(display.BarOptions{Width: 100, Height: 100})
	if err != nil {
		t.Fatalf("CreateBar() error = %v", err)
	}

	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	img.Set(50, 50, color.RGBA{R: 0, G: 0, B: 255, A: 255})

	err = surface.Update(img, nil, nil, nil)
	if err != nil {
		t.Errorf("Update() error = %v", err)
	}

	surface.Close()
	backend.Close()

	genericWritten := false
	if info, err := os.Stat(tmpfileGeneric.Name()); err == nil && info.Size() > 0 {
		genericWritten = true
	}

	legacyWritten := false
	if info, err := os.Stat(tmpfileLegacy.Name()); err == nil && info.Size() > 0 {
		legacyWritten = true
	}

	if !genericWritten {
		t.Error("Expected generic UI_TOOLKIT_PNG_OUTPUT file to be written")
	}
	if legacyWritten {
		t.Error("Expected legacy MY_BAR_PNG_OUTPUT file to NOT be written when generic is set")
	}
}

func TestPNGBackend_SurfaceSetSize(t *testing.T) {
	backend := NewPNGBackend()
	surface, err := backend.CreateBar(display.BarOptions{Width: 100, Height: 30})
	if err != nil {
		t.Fatal(err)
	}

	err = surface.SetSize(200, 60)
	if err != nil {
		t.Error(err)
	}
	if surface.GetWidth() != 200 {
		t.Errorf("GetWidth() = %d, want %d", surface.GetWidth(), 200)
	}
	if surface.GetHeight() != 60 {
		t.Errorf("GetHeight() = %d, want %d", surface.GetHeight(), 60)
	}

	surface.Close()
	backend.Close()
}

func TestPNGBackend_SurfaceSetPosition(t *testing.T) {
	backend := NewPNGBackend()
	surface, err := backend.CreateBar(display.BarOptions{Width: 100, Height: 30})
	if err != nil {
		t.Fatal(err)
	}

	err = surface.SetPosition(10, 20)
	if err != nil {
		t.Error(err)
	}

	surface.Close()
	backend.Close()
}

func TestPNGBackend_ShowHide(t *testing.T) {
	backend := NewPNGBackend()
	surface, err := backend.CreateBar(display.BarOptions{Width: 100, Height: 30})
	if err != nil {
		t.Fatal(err)
	}

	err = surface.Show()
	if err != nil {
		t.Error(err)
	}

	err = surface.Hide()
	if err != nil {
		t.Error(err)
	}

	surface.Close()
	backend.Close()
}

func TestPNGBackend_CreateTrayWindow(t *testing.T) {
	backend := NewPNGBackend()
	surface, err := backend.CreateTrayWindow(display.BarOptions{})
	if err == nil {
		t.Error("expected error for tray window in PNG backend")
	}
	if surface != nil {
		t.Error("expected nil surface")
	}
}

func TestPNGBackend_ProcessEvents_Cancelled(t *testing.T) {
	backend := NewPNGBackend()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := backend.ProcessEvents(ctx)
	if err == nil {
		t.Fatal("expected context.Canceled error")
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got %v", err)
	}
}

func TestPNGBackend_ProcessTrayEvents(t *testing.T) {
	backend := NewPNGBackend()
	if err := backend.ProcessTrayEvents(); err != nil {
		t.Errorf("ProcessTrayEvents error: %v", err)
	}
}

func TestPNGBackend_Close(t *testing.T) {
	backend := NewPNGBackend()
	if err := backend.Close(); err != nil {
		t.Errorf("first Close: %v", err)
	}
	// Double close should be idempotent
	if err := backend.Close(); err != nil {
		t.Errorf("second Close: %v", err)
	}
}

func TestPNGBackend_SetClickHandler(t *testing.T) {
	backend := NewPNGBackend()
	called := false
	backend.SetClickHandler(func(interface{}) error {
		called = true
		return nil
	})
	if backend.clickHandler == nil {
		t.Error("clickHandler should be set")
	}
	_ = backend.clickHandler(nil)
	if !called {
		t.Error("handler should have been called")
	}
}

func TestPNGBackend_SetKeyHandler(t *testing.T) {
	backend := NewPNGBackend()
	called := false
	backend.SetKeyHandler(func(uint32) error {
		called = true
		return nil
	})
	if backend.keyHandler == nil {
		t.Error("keyHandler should be set")
	}
	_ = backend.keyHandler(0)
	if !called {
		t.Error("handler should have been called")
	}
}

func TestPNGBackend_SetRuntime(t *testing.T) {
	backend := NewPNGBackend()
	rt := &mockRuntime{}
	backend.SetRuntime(rt)
	if backend.runtime == nil {
		t.Error("runtime should be set")
	}
}

func TestPNGBackend_InjectAction_Click(t *testing.T) {
	backend := NewPNGBackend()
	rt := &mockRuntime{}
	backend.SetRuntime(rt)

	err := backend.InjectAction(automation.Action{Type: automation.ActionClick, ComponentID: "btn1"})
	if err != nil {
		t.Errorf("InjectAction(click): %v", err)
	}
	if len(rt.clickCalled) != 1 || rt.clickCalled[0] != "btn1" {
		t.Errorf("expected click on 'btn1', got %v", rt.clickCalled)
	}
}

func TestPNGBackend_InjectAction_TypeText(t *testing.T) {
	backend := NewPNGBackend()
	rt := &mockRuntime{}
	backend.SetRuntime(rt)

	err := backend.InjectAction(automation.Action{Type: automation.ActionTypeText, ComponentID: "input1", Payload: "hello"})
	if err != nil {
		t.Errorf("InjectAction(type): %v", err)
	}
	if len(rt.typeCalled) != 1 || rt.typeCalled[0] != "input1" {
		t.Errorf("expected type on 'input1', got %v", rt.typeCalled)
	}
	if len(rt.typeText) != 1 || rt.typeText[0] != "hello" {
		t.Errorf("expected text 'hello', got %v", rt.typeText)
	}
}

func TestPNGBackend_InjectAction_TypeText_NonStringPayload(t *testing.T) {
	backend := NewPNGBackend()
	rt := &mockRuntime{}
	backend.SetRuntime(rt)

	err := backend.InjectAction(automation.Action{Type: automation.ActionTypeText, ComponentID: "input1", Payload: 123})
	if err != nil {
		t.Errorf("InjectAction(type, non-string): %v", err)
	}
	if len(rt.typeText) != 1 || rt.typeText[0] != "" {
		t.Errorf("expected empty text, got %q", rt.typeText[0])
	}
}

func TestPNGBackend_InjectAction_Focus(t *testing.T) {
	backend := NewPNGBackend()
	rt := &mockRuntime{}
	backend.SetRuntime(rt)

	err := backend.InjectAction(automation.Action{Type: automation.ActionFocus, ComponentID: "input1"})
	if err != nil {
		t.Errorf("InjectAction(focus): %v", err)
	}
	if len(rt.focusCalled) != 1 || rt.focusCalled[0] != "input1" {
		t.Errorf("expected focus on 'input1', got %v", rt.focusCalled)
	}
}

func TestPNGBackend_InjectAction_Blur(t *testing.T) {
	backend := NewPNGBackend()
	rt := &mockRuntime{}
	backend.SetRuntime(rt)

	err := backend.InjectAction(automation.Action{Type: automation.ActionBlur, ComponentID: "input1"})
	if err != nil {
		t.Errorf("InjectAction(blur): %v", err)
	}
	if !rt.blurCalled {
		t.Error("Blur should have been called")
	}
}

func TestPNGBackend_InjectAction_SetState(t *testing.T) {
	backend := NewPNGBackend()
	rt := &mockRuntime{}
	backend.SetRuntime(rt)

	patch := automation.ComponentStatePatch{Focused: boolPtr(true)}
	err := backend.InjectAction(automation.Action{Type: automation.ActionSetState, ComponentID: "comp1", Payload: patch})
	if err != nil {
		t.Errorf("InjectAction(setState): %v", err)
	}
	if len(rt.setStateCalls) != 1 || rt.setStateCalls[0].id != "comp1" {
		t.Errorf("expected setState on 'comp1', got %v", rt.setStateCalls)
	}
}

func TestPNGBackend_InjectAction_SetState_BadPayload(t *testing.T) {
	backend := NewPNGBackend()
	rt := &mockRuntime{}
	backend.SetRuntime(rt)

	// Non-patch payload -> returns nil, no call to runtime
	err := backend.InjectAction(automation.Action{Type: automation.ActionSetState, ComponentID: "comp1", Payload: "not-a-patch"})
	if err != nil {
		t.Errorf("InjectAction(setState, bad payload): %v", err)
	}
	if len(rt.setStateCalls) != 0 {
		t.Error("should not call SetState with bad payload")
	}
}

func TestPNGBackend_InjectAction_UnknownType(t *testing.T) {
	backend := NewPNGBackend()
	rt := &mockRuntime{}
	backend.SetRuntime(rt)

	err := backend.InjectAction(automation.Action{Type: "unknown", ComponentID: "x"})
	if err != nil {
		t.Errorf("InjectAction(unknown): %v", err)
	}
}

func TestPNGBackend_InjectAction_NoRuntime(t *testing.T) {
	backend := NewPNGBackend()
	err := backend.InjectAction(automation.Action{Type: automation.ActionClick, ComponentID: "btn1"})
	if err == nil {
		t.Error("expected error when no runtime")
	}
}

func TestPNGBackend_GetState(t *testing.T) {
	backend := NewPNGBackend()

	// No runtime
	state, ok := backend.GetState("x")
	if ok {
		t.Error("expected false without runtime")
	}
	if state.ID != "" {
		t.Error("expected zero state")
	}

	// With runtime
	rt := &mockRuntime{
		getStateResult: automation.ComponentState{ID: "x"},
		getStateOK:     true,
	}
	backend.SetRuntime(rt)
	state, ok = backend.GetState("x")
	if !ok {
		t.Error("expected true")
	}
	if state.ID != "x" {
		t.Errorf("expected ID 'x', got %q", state.ID)
	}
}

func TestPNGBackend_GetAllState(t *testing.T) {
	backend := NewPNGBackend()

	// No runtime
	got := backend.GetAllState()
	if got != nil {
		t.Error("expected nil without runtime")
	}

	// With runtime
	rt := &mockRuntime{
		getAllStateData: map[string]automation.ComponentState{"a": {ID: "a"}},
	}
	backend.SetRuntime(rt)
	got = backend.GetAllState()
	if len(got) != 1 || got["a"].ID != "a" {
		t.Errorf("unexpected GetAllState: %v", got)
	}
}

func TestPNGBackend_GetFocused(t *testing.T) {
	backend := NewPNGBackend()

	// No runtime
	if got := backend.GetFocused(); got != "" {
		t.Errorf("expected empty without runtime, got %q", got)
	}

	// With runtime
	rt := &mockRuntime{focused: "input1"}
	backend.SetRuntime(rt)
	if got := backend.GetFocused(); got != "input1" {
		t.Errorf("expected 'input1', got %q", got)
	}
}

func TestPNGBackend_Reset(t *testing.T) {
	backend := NewPNGBackend()

	// No runtime
	if err := backend.Reset(); err != nil {
		t.Errorf("Reset() without runtime: %v", err)
	}

	// With runtime (success)
	rt := &mockRuntime{}
	backend.SetRuntime(rt)
	if err := backend.Reset(); err != nil {
		t.Errorf("Reset() with runtime: %v", err)
	}

	// With runtime (error)
	rt2 := &mockRuntime{resetErr: errors.New("boom")}
	backend.SetRuntime(rt2)
	if err := backend.Reset(); err == nil {
		t.Error("expected error from Reset")
	}
}

func TestPNGBackend_Render(t *testing.T) {
	backend := NewPNGBackend()

	// No runtime
	if err := backend.Render(); err != nil {
		t.Errorf("Render() without runtime: %v", err)
	}

	// With runtime
	rt := &mockRuntime{}
	backend.SetRuntime(rt)
	if err := backend.Render(); err != nil {
		t.Errorf("Render() with runtime: %v", err)
	}

	// With runtime error
	rt2 := &mockRuntime{renderErr: errors.New("render fail")}
	backend.SetRuntime(rt2)
	if err := backend.Render(); err == nil {
		t.Error("expected error from Render")
	}
}

func TestPNGBackend_SurfaceInvalidate(t *testing.T) {
	backend := NewPNGBackend()
	surface, err := backend.CreateBar(display.BarOptions{Width: 100, Height: 30})
	if err != nil {
		t.Fatal(err)
	}
	if err := surface.Invalidate(); err != nil {
		t.Errorf("Invalidate error: %v", err)
	}
}

func TestPNGBackend_SurfaceGetWindow(t *testing.T) {
	backend := NewPNGBackend()
	surface, err := backend.CreateBar(display.BarOptions{Width: 100, Height: 30})
	if err != nil {
		t.Fatal(err)
	}
	if w := surface.GetWindow(); w != nil {
		t.Errorf("expected nil window, got %v", w)
	}
}

func TestPNGBackend_SurfaceUpdate_NilImage(t *testing.T) {
	backend := NewPNGBackend()
	surface, err := backend.CreateBar(display.BarOptions{Width: 100, Height: 30})
	if err != nil {
		t.Fatal(err)
	}
	if err := surface.Update(nil, nil, nil, nil); err != nil {
		t.Errorf("Update(nil): %v", err)
	}
}

func TestPNGBackend_SurfaceUpdate_DefaultOutput(t *testing.T) {
	os.Unsetenv("UI_TOOLKIT_PNG_OUTPUT")
	os.Unsetenv("MY_BAR_PNG_OUTPUT")
	defer os.Unsetenv("UI_TOOLKIT_PNG_OUTPUT")
	defer os.Unsetenv("MY_BAR_PNG_OUTPUT")

	// Remove any existing output.png before test
	os.Remove("output.png")
	defer os.Remove("output.png")

	backend := NewPNGBackend()
	surface, err := backend.CreateBar(display.BarOptions{Width: 50, Height: 50})
	if err != nil {
		t.Fatal(err)
	}

	img := image.NewRGBA(image.Rect(0, 0, 50, 50))
	img.Set(25, 25, color.RGBA{R: 255, G: 0, B: 0, A: 255})

	if err := surface.Update(img, []render.ClickRegion{}, nil, nil); err != nil {
		t.Errorf("Update: %v", err)
	}

	if _, err := os.Stat("output.png"); os.IsNotExist(err) {
		t.Error("expected output.png to be created")
	}
}

func TestPNGBackend_CreateBar_DefaultDimensions(t *testing.T) {
	backend := NewPNGBackend()
	surface, err := backend.CreateBar(display.BarOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if surface.GetWidth() != 1920 {
		t.Errorf("default width = %d, want 1920", surface.GetWidth())
	}
	if surface.GetHeight() != 30 {
		t.Errorf("default height = %d, want 30", surface.GetHeight())
	}
}

func boolPtr(b bool) *bool {
	return &b
}

func TestPNGBackend_SurfaceUpdate_CreateError(t *testing.T) {
	// Set output path to an invalid location to trigger os.Create error
	os.Setenv("UI_TOOLKIT_PNG_OUTPUT", "/invalid/path/that/does/not/exist/output.png")
	defer os.Unsetenv("UI_TOOLKIT_PNG_OUTPUT")

	backend := NewPNGBackend()
	surface, err := backend.CreateBar(display.BarOptions{Width: 50, Height: 50})
	if err != nil {
		t.Fatal(err)
	}

	img := image.NewRGBA(image.Rect(0, 0, 50, 50))
	err = surface.Update(img, nil, nil, nil)
	if err == nil {
		t.Error("expected error from os.Create on invalid path")
	}
}
