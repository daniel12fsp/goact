package datetime

import (
	"context"
	"io"
	"testing"
	"time"

	module "bar/components"
	"bar/components/shared"

	module_test "bar/components/testing"
)

func TestDateTimeModuleOutput(t *testing.T) {
	m := New()
	ctx := context.Background()

	tree, err := m.Render(ctx)
	if err != nil {
		t.Fatalf("Output() returned error: %v", err)
	}

	if tree.Root == nil {
		t.Fatal("Root node is nil")
	}

	if tree.Root.Type != module.NodeContainer {
		t.Errorf("expected root type NodeContainer, got %d", tree.Root.Type)
	}

	if len(tree.Root.Children) != 1 {
		t.Fatalf("expected 1 child, got %d", len(tree.Root.Children))
	}

	child := tree.Root.Children[0]
	if child.Type != module.NodeText {
		t.Errorf("expected child type NodeText, got %d", child.Type)
	}

	if child.Text == "" {
		t.Error("expected non-empty text")
	}

	if child.Style.Color == nil {
		t.Error("expected color to be set")
	}
}

func TestDateTimeModuleLifecycle(t *testing.T) {
	m := New().(*DateTimeModule)
	ctx := context.Background()

	mockHost := &mockModuleHost{}

	err := m.Start(ctx, mockHost)
	if err != nil {
		t.Fatalf("Start() returned error: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	err = m.Stop()
	if err != nil {
		t.Fatalf("Stop() returned error: %v", err)
	}
}

func TestDateTimeModuleStartStopsAndRestartsPolling(t *testing.T) {
	m := New().(*DateTimeModule)
	host := &mockModuleHost{}

	if err := m.Start(context.Background(), host); err != nil {
		t.Fatalf("Start() returned error: %v", err)
	}

	if err := m.Stop(); err != nil {
		t.Fatalf("Stop() returned error: %v", err)
	}

	if err := m.Start(context.Background(), host); err != nil {
		t.Fatalf("second Start() returned error: %v", err)
	}

	if err := m.Stop(); err != nil {
		t.Fatalf("final Stop() returned error: %v", err)
	}
}

func TestDateTimeModuleSetFormat(t *testing.T) {
	m := New().(*DateTimeModule)

	m.SetFormat("15:04:05")

	if m.format != "15:04:05" {
		t.Errorf("expected format '15:04:05', got '%s'", m.format)
	}
}

func TestDateTimeModuleCustomFormat(t *testing.T) {
	m := New().(*DateTimeModule)
	m.SetFormat("2006-01-02")

	ctx := context.Background()
	tree, err := m.Render(ctx)
	if err != nil {
		t.Fatalf("Output() returned error: %v", err)
	}

	child := tree.Root.Children[0]
	now := time.Now()
	expected := now.Format("2006-01-02")

	if child.Text != expected {
		t.Errorf("expected text '%s', got '%s'", expected, child.Text)
	}
}

func TestDateTimeModuleRegistration(t *testing.T) {
	mod := New()
	if mod == nil {
		t.Errorf("datetime module should be constructible")
	}
}

func TestDateTimeModuleWithConfigOption(t *testing.T) {
	m := New(WithConfig(componentConfig{Format: "2006", UpdateInterval: 2 * time.Second})).(*DateTimeModule)

	if m.format != "2006" {
		t.Fatalf("expected format to be set by option")
	}
	if m.updateInterval != 2*time.Second {
		t.Fatalf("expected update interval to be set by option")
	}
}

// --- Configure (wrong type) ---

func TestDateTimeModuleConfigureWrongType(t *testing.T) {
	m := New().(*DateTimeModule)
	err := m.Configure("not a config")
	// Configure returns nil for wrong type (non-breaking)
	if err != nil {
		t.Errorf("Configure(wrong type) should return nil, got: %v", err)
	}
}

func TestDateTimeModuleConfigureNil(t *testing.T) {
	m := New().(*DateTimeModule)
	err := m.Configure(nil)
	if err != nil {
		t.Errorf("Configure(nil) should return nil, got: %v", err)
	}
}

func TestDateTimeModuleConfigure(t *testing.T) {
	m := New().(*DateTimeModule)
	cfg := componentConfig{
		Format:         "15:04",
		UpdateInterval: 5 * time.Second,
		Padding:        [4]int{1, 2, 3, 4},
		Segment:        shared.DefaultSegmentConfigHex("#111111ff", "#eeeeeeff"),
	}
	err := m.Configure(cfg)
	if err != nil {
		t.Fatalf("Configure() error: %v", err)
	}
	if m.format != "15:04" {
		t.Errorf("expected format '15:04', got %q", m.format)
	}
	if m.updateInterval != 5*time.Second {
		t.Errorf("expected 5s, got %v", m.updateInterval)
	}
	if m.padding != [4]int{1, 2, 3, 4} {
		t.Errorf("expected [1,2,3,4], got %v", m.padding)
	}
}

func TestDateTimeModuleConfigureEmptyFormat(t *testing.T) {
	m := New().(*DateTimeModule)
	origFormat := m.format
	cfg := componentConfig{
		Format:         "",
		UpdateInterval: 0,
	}
	err := m.Configure(cfg)
	if err != nil {
		t.Fatalf("Configure() error: %v", err)
	}
	// Empty format should not override
	if m.format != origFormat {
		t.Errorf("empty format should not override, got %q", m.format)
	}
	// Zero update interval should not override
	if m.updateInterval == 0 {
		t.Errorf("zero update interval should not override")
	}
}

// --- HandleEvent ---

func TestDateTimeModuleHandleEvent(t *testing.T) {
	m := New().(*DateTimeModule)
	for _, ev := range []module.UIEvent{
		{Type: module.UIEventButtonPress, Payload: "up"},
		{Type: module.UIEventMotion, Payload: ""},
	} {
		if m.HandleEvent(context.Background(), ev) {
			t.Error("HandleEvent should always return false")
		}
	}
}

// --- ComponentName / NewComponent ---

func TestDateTimeComponentName(t *testing.T) {
	if Datetime.ComponentName() != "datetime" {
		t.Errorf("expected 'datetime', got %q", Datetime.ComponentName())
	}
}

func TestDateTimeNewComponent(t *testing.T) {
	c := Datetime.NewComponent()
	if c == nil {
		t.Fatal("expected non-nil component")
	}
}

// --- Render with nil foreground (segment has no foreground configured) ---

func TestDateTimeModuleRenderNilForeground(t *testing.T) {
	m := New().(*DateTimeModule)
	m.mu.Lock()
	m.segment = shared.SegmentConfig{}
	m.mu.Unlock()
	tree, err := m.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	if tree.Root.Children[0].Style.Color == nil {
		t.Error("expected color to be set even with nil foreground")
	}
}

// --- Start with mock host ---

func TestDateTimeModuleStart(t *testing.T) {
	m := New().(*DateTimeModule)
	host := module_test.NewMockModuleHost()
	err := m.Start(context.Background(), host)
	if err != nil {
		t.Fatalf("Start() error: %v", err)
	}
	err = m.Stop()
	if err != nil {
		t.Fatalf("Stop() error: %v", err)
	}
}

type mockModuleHost struct{}

func (m *mockModuleHost) OpenConfig(path string) (io.ReadCloser, error) {
	return nil, nil
}

func (m *mockModuleHost) Subscribe(events ...module.EventType) <-chan module.Event {
	ch := make(chan module.Event, 100)
	return ch
}

func (m *mockModuleHost) Schedule(d time.Duration, fn func()) {
	go func() {
		time.Sleep(d)
		fn()
	}()
}

func (m *mockModuleHost) GetWindow() module.WindowHandle {
	return nil
}

func (m *mockModuleHost) GetBarHeight() int {
	return 30
}
