package module

import (
	"io"
	"sync"
	"testing"
	"time"
)

type mockModuleHost struct {
	configData     string
	configErr      error
	subscribeErr   error
	scheduleCalled bool
}

func (m *mockModuleHost) OpenConfig(path string) (io.ReadCloser, error) {
	if m.configErr != nil {
		return nil, m.configErr
	}
	return &mockReadCloser{data: m.configData}, nil
}

func (m *mockModuleHost) Subscribe(events ...EventType) <-chan Event {
	ch := make(chan Event, 1)
	return ch
}

func (m *mockModuleHost) Schedule(d time.Duration, fn func()) {
	m.scheduleCalled = true
	go func() {
		time.Sleep(d)
		fn()
	}()
}

func (m *mockModuleHost) GetWindow() WindowHandle {
	return nil
}

func (m *mockModuleHost) GetX11Connection() X11Connection {
	return nil
}

func (m *mockModuleHost) GetBarHeight() int {
	return 30
}

type mockReadCloser struct {
	data   string
	offset int
}

func (m *mockReadCloser) Read(p []byte) (n int, err error) {
	if m.offset >= len(m.data) {
		return 0, io.EOF
	}
	n = copy(p, m.data[m.offset:])
	m.offset += n
	return n, nil
}

func (m *mockReadCloser) Close() error {
	return nil
}

func TestCapabilityHost_OpenConfig_Denied(t *testing.T) {
	testCaps := []Capability{}
	host := &mockModuleHost{}
	capHost := newCapabilityHost(testCaps, host)

	_, err := capHost.OpenConfig("test.conf")
	if err == nil {
		t.Error("OpenConfig should deny access without CapFilesystem")
	}
	if err.Error() != "capability denied: filesystem access required" {
		t.Errorf("OpenConfig error = %v, want capability denied error", err)
	}
}

func TestCapabilityHost_OpenConfig_Allowed(t *testing.T) {
	testCaps := []Capability{CapFilesystem}
	host := &mockModuleHost{configData: "test data"}
	capHost := newCapabilityHost(testCaps, host)

	reader, err := capHost.OpenConfig("test.conf")
	if err != nil {
		t.Errorf("OpenConfig error = %v", err)
	}
	if reader == nil {
		t.Error("OpenConfig should return reader")
	}
	reader.Close()
}

func TestCapabilityHost_OpenConfig_NilHost(t *testing.T) {
	testCaps := []Capability{CapFilesystem}
	capHost := newCapabilityHost(testCaps, nil)

	_, err := capHost.OpenConfig("test.conf")
	if err == nil {
		t.Error("OpenConfig should error with nil host")
	}
}

func TestCapabilityHost_OpenConfig_AllCaps(t *testing.T) {
	tests := []struct {
		name    string
		caps    []Capability
		wantErr bool
	}{
		{
			name:    "filesystem cap allows access",
			caps:    []Capability{CapFilesystem},
			wantErr: false,
		},
		{
			name:    "network cap denies filesystem",
			caps:    []Capability{CapNetwork},
			wantErr: true,
		},
		{
			name:    "ipc cap denies filesystem",
			caps:    []Capability{CapIPC},
			wantErr: true,
		},
		{
			name:    "exec cap denies filesystem",
			caps:    []Capability{CapExec},
			wantErr: true,
		},
		{
			name:    "multiple caps includes filesystem",
			caps:    []Capability{CapFilesystem, CapNetwork, CapIPC},
			wantErr: false,
		},
		{
			name:    "no caps denies access",
			caps:    []Capability{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			host := &mockModuleHost{configData: "test"}
			capHost := newCapabilityHost(tt.caps, host)

			_, err := capHost.OpenConfig("test.conf")
			if (err != nil) != tt.wantErr {
				t.Errorf("OpenConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCapabilityHost_Subscribe_Allways(t *testing.T) {
	testCaps := []Capability{}
	host := &mockModuleHost{}
	capHost := newCapabilityHost(testCaps, host)

	ch := capHost.Subscribe(EventTypeWorkspaceChange, EventTypeWindowFocus)
	if ch == nil {
		t.Error("Subscribe should return channel even without capabilities")
	}
}

func TestCapabilityHost_Schedule_Allways(t *testing.T) {
	testCaps := []Capability{}
	host := &mockModuleHost{scheduleCalled: false}
	capHost := newCapabilityHost(testCaps, host)

	var mu sync.Mutex
	called := false
	capHost.Schedule(1*time.Millisecond, func() {
		mu.Lock()
		called = true
		mu.Unlock()
	})

	time.Sleep(10 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if !called {
		t.Error("Schedule should execute function even without capabilities")
	}
}

func TestWrapModuleWithCaps_BasicWrap(t *testing.T) {
	mod := &testModule{name: "test", caps: []Capability{CapFilesystem}}
	sandbox := NewSandbox(Limits{})
	wrapped := WrapModuleWithCaps(mod, mod.Capabilities(), sandbox)

	if wrapped.Name() != "test" {
		t.Errorf("Name() = %s, want test", wrapped.Name())
	}

	caps := wrapped.Capabilities()
	if len(caps) != 1 || caps[0] != CapFilesystem {
		t.Errorf("Capabilities() = %v, want [filesystem]", caps)
	}
}

func TestWrapModuleWithCaps_NilSandbox(t *testing.T) {
	mod := &testModule{name: "test"}
	wrapped := WrapModuleWithCaps(mod, []Capability{}, nil)

	if wrapped == nil {
		t.Error("WrapModuleWithCaps should create default sandbox if nil")
	}
}

func TestWrapModuleWithCaps_DifferentCaps(t *testing.T) {
	mod := &testModule{name: "test", caps: []Capability{CapFilesystem}}
	sandbox := NewSandbox(Limits{})
	overrideCaps := []Capability{CapNetwork, CapIPC}
	wrapped := WrapModuleWithCaps(mod, overrideCaps, sandbox)

	caps := wrapped.Capabilities()
	if len(caps) != 2 {
		t.Errorf("Capabilities() returned %d caps, want 2", len(caps))
	}
}
