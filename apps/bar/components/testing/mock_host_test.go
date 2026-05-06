package module_test

import (
	"io"
	"testing"
	"time"

	module "bar/components"
)

func TestMockModuleHost(t *testing.T) {
	host := NewMockModuleHost()
	if host == nil {
		t.Fatal("NewMockModuleHost() returned nil")
	}
	if host.Events == nil {
		t.Error("Events channel is nil")
	}
}

func TestMockModuleHost_OpenConfig(t *testing.T) {
	host := NewMockModuleHost()
	host.ConfigData = []byte(`{"key": "value"}`)

	rc, err := host.OpenConfig("/test/path")
	if err != nil {
		t.Errorf("OpenConfig() error = %v", err)
	}
	if rc == nil {
		t.Fatal("OpenConfig() returned nil reader")
	}
	defer rc.Close()

	data, err := io.ReadAll(rc)
	if err != nil {
		t.Errorf("ReadAll() error = %v", err)
	}
	if string(data) != `{"key": "value"}` {
		t.Errorf("config data = %q, want %q", string(data), `{"key": "value"}`)
	}
}

func TestMockModuleHost_OpenConfig_Empty(t *testing.T) {
	host := NewMockModuleHost()
	host.ConfigData = nil

	rc, err := host.OpenConfig("/test/path")
	if err != nil {
		t.Errorf("OpenConfig() error = %v", err)
	}
	defer rc.Close()

	data, err := io.ReadAll(rc)
	if err != nil {
		t.Errorf("ReadAll() error = %v", err)
	}
	if string(data) != "" {
		t.Errorf("config data = %q, want empty", string(data))
	}
}

func TestMockModuleHost_Subscribe(t *testing.T) {
	host := NewMockModuleHost()
	ch := host.Subscribe(module.EventTypeWorkspaceChange)
	if ch == nil {
		t.Error("Subscribe() returned nil channel")
	}
}

func TestMockModuleHost_Schedule(t *testing.T) {
	host := NewMockModuleHost()
	host.Schedule(time.Second, func() {})

	if len(host.ScheduledFns) != 1 {
		t.Errorf("ScheduledFns length = %d, want 1", len(host.ScheduledFns))
	}
}

func TestMockModuleHost_GetWindow(t *testing.T) {
	host := NewMockModuleHost()
	win := host.GetWindow()
	if win != nil {
		t.Errorf("GetWindow() = %v, want nil", win)
	}
}

func TestMockModuleHost_GetBarHeight(t *testing.T) {
	host := NewMockModuleHost()
	height := host.GetBarHeight()
	if height != 30 {
		t.Errorf("GetBarHeight() = %d, want 30", height)
	}
}

func TestMockModuleHost_GetBarHeight_Custom(t *testing.T) {
	host := &MockModuleHost{
		Events: make(chan module.Event, 10),
	}
	height := host.GetBarHeight()
	if height != 30 {
		t.Errorf("GetBarHeight() = %d, want 30", height)
	}
}

func TestMockModuleHost_Stop(t *testing.T) {
	host := NewMockModuleHost()
	host.Stop()

	select {
	case _, ok := <-host.Events:
		if ok {
			t.Error("Events channel should be closed after Stop()")
		}
	default:
	}
}

func TestMockModuleHost_ConfigData_Empty(t *testing.T) {
	host := &MockModuleHost{
		ConfigData: []byte{},
		Events:     make(chan module.Event, 10),
	}
	rc, err := host.OpenConfig("test.json")
	if err != nil {
		t.Errorf("OpenConfig() error = %v", err)
	}
	defer rc.Close()

	data := make([]byte, 1024)
	n, err := rc.Read(data)
	if err != nil && err != io.EOF {
		t.Errorf("Read() error = %v", err)
	}
	if n != 0 {
		t.Errorf("Read() read %d bytes, want 0", n)
	}
}

func TestMockModuleHost_MultipleEvents(t *testing.T) {
	host := NewMockModuleHost()
	ch := host.Subscribe(module.EventTypeWorkspaceChange, module.EventTypeWindowFocus)
	if ch == nil {
		t.Error("Subscribe() returned nil channel")
	}
}

func TestMockModuleHost_WithEmptyEventsChannel(t *testing.T) {
	host := &MockModuleHost{
		ConfigData: []byte("test"),
		Events:     make(chan module.Event),
	}
	ch := host.Subscribe(module.EventTypeWorkspaceChange)
	if ch == nil {
		t.Error("Subscribe() returned nil channel")
	}
}
