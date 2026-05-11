package apputil

import (
	"context"
	"errors"
	"image"
	"testing"

	"golang.org/x/image/font"

	display "toolkit/displayer"
	dsl "toolkit/dsl"
	"toolkit/render"
	"toolkit/ui/components"
)

func TestContextWithSignals(t *testing.T) {
	ctx, cancel := ContextWithSignals()
	if ctx == nil {
		t.Error("ContextWithSignals() returned nil context")
	}
	cancel()
}

// stubBackend is a minimal Backend for tests.
type stubBackend struct {
	name      string
	initErr   error
	createErr error
	closed    bool
	closeErr  error
}

func (b *stubBackend) Init(_ *display.Config) error { return b.initErr }
func (b *stubBackend) CreateBar(_ display.BarOptions) (display.BarSurface, error) {
	return &stubSurface{}, b.createErr
}
func (b *stubBackend) CreateTrayWindow(_ display.BarOptions) (display.BarSurface, error) {
	return &stubSurface{}, b.createErr
}
func (b *stubBackend) ProcessEvents(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }
func (b *stubBackend) ProcessTrayEvents() error                { return nil }
func (b *stubBackend) Close() error {
	b.closed = true
	return b.closeErr
}
func (b *stubBackend) Name() string                              { return b.name }
func (b *stubBackend) SetClickHandler(_ func(interface{}) error) {}
func (b *stubBackend) SetKeyHandler(_ func(uint32) error)        {}

// stubSurface is a minimal BarSurface for tests.
type stubSurface struct{}

func (stubSurface) SetSize(int, int) error     { return nil }
func (stubSurface) SetPosition(int, int) error { return nil }
func (stubSurface) Show() error                { return nil }
func (stubSurface) Hide() error                { return nil }
func (stubSurface) Invalidate() error          { return nil }
func (stubSurface) Close() error               { return nil }
func (stubSurface) Update(image.Image, []render.ClickRegion, func(int, int) error, func(int, int, string)) error {
	return nil
}
func (stubSurface) GetWidth() int  { return 1920 }
func (stubSurface) GetHeight() int { return 30 }
func (stubSurface) GetWindow() any { return nil }

// stubFontManager is a minimal FontManager for tests.
type stubFontManager struct {
	closeErr error
	closed   bool
}

func (f *stubFontManager) GetFace(_ int) (font.Face, error) {
	return nil, errors.New("not implemented")
}
func (f *stubFontManager) MeasureText(_ string, _ int) (int, int, error) { return 0, 0, nil }
func (f *stubFontManager) Close() error {
	f.closed = true
	return f.closeErr
}

// stubCanvasRenderer is a minimal CanvasRenderer for tests.
type stubCanvasRenderer struct {
	imageErr error
}

func (r *stubCanvasRenderer) Theme() render.ThemeConfig                                 { return render.ThemeConfig{} }
func (r *stubCanvasRenderer) SetTheme(_ render.ThemeConfig)                             {}
func (r *stubCanvasRenderer) MeasureNode(_ *components.RenderNode) int                  { return 0 }
func (r *stubCanvasRenderer) MeasureNodeDimensions(_ *components.RenderNode) (int, int) { return 0, 0 }
func (r *stubCanvasRenderer) Image(_ []*components.RenderTree, _, _ int, _, _ *components.RenderColor, _ []components.LayoutUnit) (*image.RGBA, []render.ClickRegion, error) {
	if r.imageErr != nil {
		return nil, nil, r.imageErr
	}
	return image.NewRGBA(image.Rect(0, 0, 100, 30)), nil, nil
}

// stubDepsBuilder implements DepsBuilder for tests.
type stubDepsBuilder struct {
	fontManager    render.FontManager
	fontErr        error
	canvasRenderer render.CanvasRenderer
	canvasErr      error
	backend        display.Backend
	backendErr     error

	// Captured args for verification.
	capturedFont          string
	capturedBackendTarget string
}

func (b *stubDepsBuilder) BuildFontManager(font string) (render.FontManager, error) {
	b.capturedFont = font
	return b.fontManager, b.fontErr
}

func (b *stubDepsBuilder) BuildCanvasRenderer(_ render.FontManager, _ render.ImageProvider) (render.CanvasRenderer, error) {
	return b.canvasRenderer, b.canvasErr
}

func (b *stubDepsBuilder) BuildBackend(target string) (display.Backend, error) {
	b.capturedBackendTarget = target
	return b.backend, b.backendErr
}

// nilImageProvider implements render.ImageProvider by returning errors.
type nilImageProvider struct{}

func (nilImageProvider) GetImage(_ string, _ int) (render.DrawableImage, error) {
	return nil, errors.New("no images")
}

// testRuntimeProvider is a minimal RuntimeProvider for tests.
type testRuntimeProvider struct {
	root dsl.Element
}

func (p *testRuntimeProvider) RuntimeRoot() dsl.Element { return p.root }
func (p *testRuntimeProvider) Render(_ context.Context) (*components.RenderTree, error) {
	return &components.RenderTree{Root: &components.RenderNode{Type: components.RenderNodeContainer}}, nil
}

func TestBuildFrameworkDepsNilProvider(t *testing.T) {
	builder := &stubDepsBuilder{}
	_, err := BuildFrameworkDeps(nil, nil, RuntimeConfig{}, builder)
	if err == nil {
		t.Error("BuildFrameworkDeps(nil provider) should error")
	}
}

func TestBuildFrameworkDepsNilBuilder(t *testing.T) {
	prov := &testRuntimeProvider{root: dsl.Window(nil)}
	_, err := BuildFrameworkDeps(prov, nil, RuntimeConfig{}, nil)
	if err == nil {
		t.Error("BuildFrameworkDeps(nil builder) should error")
	}
}

func TestParseLogLevel_Debug(t *testing.T) {
	level, err := ParseLogLevel("debug")
	if err != nil {
		t.Errorf("ParseLogLevel(%q) error = %v", "debug", err)
	}
	if level != -8 && level != -4 {
		t.Errorf("ParseLogLevel(%q) = %d, want -8 or -4", "debug", level)
	}
}

func TestParseLogLevel_Info(t *testing.T) {
	level, err := ParseLogLevel("info")
	if err != nil {
		t.Errorf("ParseLogLevel(%q) error = %v", "info", err)
	}
	if level != 0 {
		t.Errorf("ParseLogLevel(%q) = %d, want 0", "info", level)
	}
}

func TestParseLogLevel_Empty(t *testing.T) {
	level, err := ParseLogLevel("")
	if err != nil {
		t.Errorf("ParseLogLevel(%q) error = %v", "", err)
	}
	if level != 0 {
		t.Errorf("ParseLogLevel(%q) = %d, want 0", "", level)
	}
}

func TestParseLogLevel_Warn(t *testing.T) {
	level, err := ParseLogLevel("warn")
	if err != nil {
		t.Errorf("ParseLogLevel(%q) error = %v", "warn", err)
	}
	if level != 4 {
		t.Errorf("ParseLogLevel(%q) = %d, want 4", "warn", level)
	}
}

func TestParseLogLevel_Error(t *testing.T) {
	level, err := ParseLogLevel("error")
	if err != nil {
		t.Errorf("ParseLogLevel(%q) error = %v", "error", err)
	}
	if level != 8 {
		t.Errorf("ParseLogLevel(%q) = %d, want 8", "error", level)
	}
}

func TestParseLogLevel_Invalid(t *testing.T) {
	_, err := ParseLogLevel("invalid")
	if err == nil {
		t.Error("ParseLogLevel(\"invalid\") want error, got nil")
	}
}

func TestRuntimeConfig(t *testing.T) {
	cfg := RuntimeConfig{
		BackendTarget: "x11",
		Font:          "DejaVu Sans",
		MonitorID:     "DP-1",
	}
	if cfg.BackendTarget != "x11" {
		t.Errorf("BackendTarget = %q, want %q", cfg.BackendTarget, "x11")
	}
	if cfg.Font != "DejaVu Sans" {
		t.Errorf("Font = %q, want %q", cfg.Font, "DejaVu Sans")
	}
	if cfg.MonitorID != "DP-1" {
		t.Errorf("MonitorID = %q, want %q", cfg.MonitorID, "DP-1")
	}
}

func TestEnsureBackendsRegistered(t *testing.T) {
	EnsureBackendsRegistered()
}

type testRoot struct {
	props map[string]any
}

func (r *testRoot) GetProp(key string) any {
	return r.props[key]
}

func TestFirstNonEmpty(t *testing.T) {
	tests := []struct {
		name     string
		values   []string
		expected string
	}{
		{"all empty", []string{"", "", ""}, ""},
		{"first non-empty", []string{"a", "b", "c"}, "a"},
		{"first empty", []string{"", "b", "c"}, "b"},
		{"first two empty", []string{"", "", "c"}, "c"},
		{"single value", []string{"only"}, "only"},
		{"single empty", []string{""}, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := firstNonEmpty(tt.values...)
			if result != tt.expected {
				t.Errorf("firstNonEmpty(%v) = %q, want %q", tt.values, result, tt.expected)
			}
		})
	}
}

func TestExtractFont(t *testing.T) {
	tests := []struct {
		name     string
		props    map[string]any
		expected string
	}{
		{
			name:     "direct prop",
			props:    map[string]any{"font": "DirectFont"},
			expected: "DirectFont",
		},
		{
			name:     "style prop",
			props:    map[string]any{"style": map[string]any{"font": "StyleFont"}},
			expected: "StyleFont",
		},
		{
			name:     "style.font family",
			props:    map[string]any{"style": map[string]any{"font": map[string]any{"family": "FamilyFont"}}},
			expected: "FamilyFont",
		},
		{
			name:     "no props",
			props:    nil,
			expected: "",
		},
		{
			name:     "empty style",
			props:    map[string]any{"style": nil},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := &testRoot{props: tt.props}
			result := extractFont(root)
			if result != tt.expected {
				t.Errorf("extractFont() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestExtractBackendTarget(t *testing.T) {
	tests := []struct {
		name     string
		props    map[string]any
		expected string
	}{
		{
			name:     "direct prop",
			props:    map[string]any{"backendTarget": "x11"},
			expected: "x11",
		},
		{
			name:     "style prop",
			props:    map[string]any{"style": map[string]any{"backendTarget": "png"}},
			expected: "png",
		},
		{
			name:     "style.backend target",
			props:    map[string]any{"style": map[string]any{"backend": map[string]any{"target": "auto"}}},
			expected: "auto",
		},
		{
			name:     "no props",
			props:    nil,
			expected: "",
		},
		{
			name:     "nil props",
			props:    nil,
			expected: "",
		},
		{
			name:     "empty props map",
			props:    map[string]any{},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.name == "nil root" {
				var root *testRoot
				result := extractBackendTarget(root)
				if result != "" {
					t.Errorf("extractBackendTarget(nil) = %q, want empty", result)
				}
				return
			}
			root := &testRoot{props: tt.props}
			result := extractBackendTarget(root)
			if result != tt.expected {
				t.Errorf("extractBackendTarget() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestFirstProp(t *testing.T) {
	tests := []struct {
		name string
		root *testRoot
		key  string
		want string
	}{
		{"empty props", &testRoot{nil}, "key", ""},
		{"not found", &testRoot{props: map[string]any{}}, "key", ""},
		{"found", &testRoot{props: map[string]any{"key": "value"}}, "key", "value"},
		{"empty value", &testRoot{props: map[string]any{"key": ""}}, "key", ""},
		{"non-string", &testRoot{props: map[string]any{"key": 123}}, "key", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := firstProp(tt.root, tt.key)
			if got != tt.want {
				t.Errorf("firstProp() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStyleStrVal(t *testing.T) {
	tests := []struct {
		name  string
		style map[string]any
		key   string
		want  string
	}{
		{"found", map[string]any{"font": "Arial"}, "font", "Arial"},
		{"not found", map[string]any{}, "font", ""},
		{"empty", map[string]any{"font": ""}, "font", ""},
		{"nil map", nil, "font", ""},
		{"non-string", map[string]any{"font": 42}, "font", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := styleStrVal(tt.style, tt.key)
			if got != tt.want {
				t.Errorf("styleStrVal() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFirstPropNilRoot(t *testing.T) {
	got := firstProp(nil, "key")
	if got != "" {
		t.Errorf("firstProp(nil) = %q, want empty", got)
	}
}

// --- BuildFrameworkDeps error/success paths ---

func TestBuildFrameworkDepsFontManagerError(t *testing.T) {
	prov := &testRuntimeProvider{root: dsl.Window(nil)}
	builder := &stubDepsBuilder{
		fontErr:        errors.New("font load failed"),
		backend:        &stubBackend{name: "test"},
		canvasRenderer: &stubCanvasRenderer{},
	}
	_, err := BuildFrameworkDeps(prov, nilImageProvider{}, RuntimeConfig{}, builder)
	if err == nil {
		t.Error("expected font manager error")
	}
}

func TestBuildFrameworkDepsCanvasRendererError(t *testing.T) {
	prov := &testRuntimeProvider{root: dsl.Window(nil)}
	builder := &stubDepsBuilder{
		fontManager: &stubFontManager{},
		canvasErr:   errors.New("canvas failed"),
	}
	_, err := BuildFrameworkDeps(prov, nilImageProvider{}, RuntimeConfig{}, builder)
	if err == nil {
		t.Error("expected canvas renderer error")
	}
}

func TestBuildFrameworkDepsCanvasRendererErrorWithFontCloseError(t *testing.T) {
	prov := &testRuntimeProvider{root: dsl.Window(nil)}
	builder := &stubDepsBuilder{
		fontManager: &stubFontManager{closeErr: errors.New("font close failed")},
		canvasErr:   errors.New("canvas failed"),
	}
	_, err := BuildFrameworkDeps(prov, nilImageProvider{}, RuntimeConfig{}, builder)
	if err == nil {
		t.Error("expected canvas renderer error")
	}
}

func TestBuildFrameworkDepsBackendError(t *testing.T) {
	prov := &testRuntimeProvider{root: dsl.Window(nil)}
	builder := &stubDepsBuilder{
		fontManager:    &stubFontManager{},
		canvasRenderer: &stubCanvasRenderer{},
		backendErr:     errors.New("backend failed"),
	}
	_, err := BuildFrameworkDeps(prov, nilImageProvider{}, RuntimeConfig{}, builder)
	if err == nil {
		t.Error("expected backend error")
	}
}

func TestBuildFrameworkDepsBackendErrorWithFontCloseError(t *testing.T) {
	prov := &testRuntimeProvider{root: dsl.Window(nil)}
	builder := &stubDepsBuilder{
		fontManager:    &stubFontManager{closeErr: errors.New("font close failed")},
		canvasRenderer: &stubCanvasRenderer{},
		backendErr:     errors.New("backend failed"),
	}
	_, err := BuildFrameworkDeps(prov, nilImageProvider{}, RuntimeConfig{}, builder)
	if err == nil {
		t.Error("expected backend error")
	}
}

func TestBuildFrameworkDepsSuccess(t *testing.T) {
	prov := &testRuntimeProvider{root: dsl.Window(nil)}
	builder := &stubDepsBuilder{
		fontManager:    &stubFontManager{},
		canvasRenderer: &stubCanvasRenderer{},
		backend:        &stubBackend{name: "test"},
	}
	deps, err := BuildFrameworkDeps(prov, nilImageProvider{}, RuntimeConfig{}, builder)
	if err != nil {
		t.Fatalf("BuildFrameworkDeps() error = %v", err)
	}
	if deps.Backend == nil {
		t.Error("deps.Backend is nil")
	}
	if deps.FontManager == nil {
		t.Error("deps.FontManager is nil")
	}
	if deps.CanvasRender == nil {
		t.Error("deps.CanvasRender is nil")
	}
}

func TestBuildFrameworkDepsFontAndBackendTargetFromCfg(t *testing.T) {
	prov := &testRuntimeProvider{root: dsl.Window(nil)}
	builder := &stubDepsBuilder{
		fontManager:    &stubFontManager{},
		canvasRenderer: &stubCanvasRenderer{},
		backend:        &stubBackend{name: "png"},
	}

	_, err := BuildFrameworkDeps(prov, nilImageProvider{}, RuntimeConfig{
		Font:          "TestFont",
		BackendTarget: "png",
	}, builder)
	if err != nil {
		t.Fatalf("BuildFrameworkDeps() error = %v", err)
	}
	if builder.capturedFont != "TestFont" {
		t.Errorf("font = %q, want TestFont", builder.capturedFont)
	}
	if builder.capturedBackendTarget != "png" {
		t.Errorf("backendTarget = %q, want png", builder.capturedBackendTarget)
	}
}

func TestBuildFrameworkDepsFontFromRootStyle(t *testing.T) {
	root := dsl.Window(map[string]any{
		"style": map[string]any{"font": "RootFont"},
	})
	prov := &testRuntimeProvider{root: root}
	builder := &stubDepsBuilder{
		fontManager:    &stubFontManager{},
		canvasRenderer: &stubCanvasRenderer{},
		backend:        &stubBackend{name: "test"},
	}
	_, err := BuildFrameworkDeps(prov, nilImageProvider{}, RuntimeConfig{}, builder)
	if err != nil {
		t.Fatalf("BuildFrameworkDeps() error = %v", err)
	}
	if builder.capturedFont != "RootFont" {
		t.Errorf("font = %q, want RootFont", builder.capturedFont)
	}
}

// --- NewFrameworkRuntime error paths ---

func TestNewFrameworkRuntimeBuildDepsError(t *testing.T) {
	builder := &stubDepsBuilder{
		fontErr: errors.New("font load failed"),
	}
	prov := &testRuntimeProvider{root: dsl.Window(nil)}
	_, err := NewFrameworkRuntimeWithBuilder(prov, nilImageProvider{}, RuntimeConfig{}, builder)
	if err == nil {
		t.Error("expected error from BuildFrameworkDeps")
	}
}

func TestNewFrameworkRuntimeWithBuilderSuccess(t *testing.T) {
	prov := &testRuntimeProvider{root: dsl.Window(nil)}
	builder := &stubDepsBuilder{
		fontManager:    &stubFontManager{},
		canvasRenderer: &stubCanvasRenderer{},
		backend:        &stubBackend{name: "x11"},
	}
	rt, err := NewFrameworkRuntimeWithBuilder(prov, nilImageProvider{}, RuntimeConfig{}, builder)
	if err != nil {
		t.Fatalf("NewFrameworkRuntimeWithBuilder() error = %v", err)
	}
	if rt == nil {
		t.Fatal("NewFrameworkRuntimeWithBuilder() returned nil")
	}
}

func TestNewFrameworkRuntimeBackendInitError(t *testing.T) {
	prov := &testRuntimeProvider{root: dsl.Window(nil)}
	builder := &stubDepsBuilder{
		fontManager:    &stubFontManager{},
		canvasRenderer: &stubCanvasRenderer{},
		backend:        &stubBackend{name: "x11", initErr: errors.New("init failed")},
	}
	_, err := NewFrameworkRuntimeWithBuilder(prov, nilImageProvider{}, RuntimeConfig{}, builder)
	if err == nil {
		t.Error("expected init error")
	}
}

func TestNewFrameworkRuntimeBackendInitErrorWithCloseErrors(t *testing.T) {
	prov := &testRuntimeProvider{root: dsl.Window(nil)}
	builder := &stubDepsBuilder{
		fontManager:    &stubFontManager{closeErr: errors.New("font close err")},
		canvasRenderer: &stubCanvasRenderer{},
		backend:        &stubBackend{name: "x11", initErr: errors.New("init failed"), closeErr: errors.New("backend close err")},
	}
	_, err := NewFrameworkRuntimeWithBuilder(prov, nilImageProvider{}, RuntimeConfig{}, builder)
	if err == nil {
		t.Error("expected init error")
	}
}

func TestNewFrameworkRuntimeWrapper(t *testing.T) {
	// NewFrameworkRuntime is a thin wrapper; verify it compiles and calls down correctly.
	// We use a nil provider to force an error through the code path.
	_, err := NewFrameworkRuntime(nil, nilImageProvider{}, RuntimeConfig{})
	if err == nil {
		t.Error("expected error from NewFrameworkRuntime with nil provider")
	}
}

func TestDefaultDepsBuilderBuildFontManager(t *testing.T) {
	b := defaultDepsBuilder{}
	// This tries to load real fonts; expect success if fonts are available.
	fm, err := b.BuildFontManager("DejaVu Sans Mono")
	if err != nil {
		t.Logf("BuildFontManager error (may be ok if no fonts): %v", err)
		return
	}
	if fm == nil {
		t.Error("BuildFontManager returned nil FontManager")
	}
	if cerr := fm.Close(); cerr != nil {
		t.Logf("font manager close error: %v", cerr)
	}
}

func TestDefaultDepsBuilderBuildBackend(t *testing.T) {
	b := defaultDepsBuilder{}
	backend, err := b.BuildBackend("png")
	if err != nil {
		t.Fatalf("BuildBackend(png) error: %v", err)
	}
	if backend == nil {
		t.Error("BuildBackend returned nil")
	}
	if cerr := backend.Close(); cerr != nil {
		t.Logf("backend close error: %v", cerr)
	}
}

func TestDefaultDepsBuilderBuildCanvasRenderer(t *testing.T) {
	b := defaultDepsBuilder{}
	fm, err := b.BuildFontManager("DejaVu Sans Mono")
	if err != nil {
		t.Skipf("skipping: font manager failed: %v", err)
	}
	cr, err := b.BuildCanvasRenderer(fm, nilImageProvider{})
	// Close font manager regardless.
	if cerr := fm.Close(); cerr != nil {
		t.Logf("font manager close error: %v", cerr)
	}
	if err != nil {
		t.Fatalf("BuildCanvasRenderer error: %v", err)
	}
	if cr == nil {
		t.Error("BuildCanvasRenderer returned nil")
	}
}

func TestExtractFontStyleFontEmptyFamily(t *testing.T) {
	// fontCfg["family"] exists but is empty string.
	root := &testRoot{props: map[string]any{
		"style": map[string]any{
			"font": map[string]any{"family": ""},
		},
	}}
	result := extractFont(root)
	if result != "" {
		t.Errorf("extractFont() = %q, want empty", result)
	}
}

func TestExtractFontStyleFontNotMap(t *testing.T) {
	// style["font"] is not a string and not a map.
	root := &testRoot{props: map[string]any{
		"style": map[string]any{"font": 42},
	}}
	result := extractFont(root)
	if result != "" {
		t.Errorf("extractFont() = %q, want empty", result)
	}
}

func TestExtractFontDirectPropEmpty(t *testing.T) {
	root := &testRoot{props: map[string]any{"font": ""}}
	result := extractFont(root)
	if result != "" {
		t.Errorf("extractFont() = %q, want empty (falls through to default)", result)
	}
}

func TestExtractFontStyleStrValEmpty(t *testing.T) {
	root := &testRoot{props: map[string]any{
		"style": map[string]any{"font": ""},
	}}
	result := extractFont(root)
	if result != "" {
		t.Errorf("extractFont() = %q, want empty", result)
	}
}
