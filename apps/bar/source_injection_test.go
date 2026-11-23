package bar

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	module "bar/components"
	"bar/components/battery"
	"bar/components/cpu"
	"bar/components/datetime"
	"bar/components/disk"
	"bar/components/microphone"
	"bar/components/ram"
	"bar/components/volume"
	"bar/components/wm"
	"bar/components/workspace"
)

type injectedMetrics struct{ err error }

func (s injectedMetrics) ReadCPUUsage() (float64, error) { return 25, s.err }
func (s injectedMetrics) ReadMemory() (uint64, uint64, uint64, error) {
	return 32 << 30, 20 << 30, 24 << 30, s.err
}
func (s injectedMetrics) ReadDiskUsage(string) (uint64, uint64, error) {
	return 48 << 30, 128 << 30, s.err
}
func (s injectedMetrics) ReadBatteryInfo() (int, string, error) { return 75, "Discharging", s.err }
func (s injectedMetrics) ReadLevel() (int, bool, error)         { return 42, false, s.err }
func (injectedMetrics) Now() time.Time                          { return time.Date(2026, time.May, 5, 10, 6, 54, 0, time.UTC) }

func injectedComponents(source injectedMetrics) map[string]module.Component {
	return map[string]module.Component{
		"cpu":        cpu.New(nil, cpu.WithSource(source)),
		"ram":        ram.New(nil, ram.WithSource(source)),
		"disk":       disk.New(nil, disk.WithSource(source)),
		"battery":    battery.New(nil, battery.WithSource(source)),
		"volume":     volume.New(nil, volume.WithSource(source)),
		"microphone": microphone.New(nil, microphone.WithSource(source)),
		"datetime":   datetime.New(nil, datetime.WithSource(source)),
	}
}

func injectedNodeText(node *module.Node) string {
	if node == nil {
		return ""
	}
	var text strings.Builder
	text.WriteString(node.Text)
	for _, child := range node.Children {
		text.WriteString(" " + injectedNodeText(child))
	}
	return text.String()
}

func TestComponentInjectedSources(t *testing.T) {
	expected := map[string]string{
		"cpu": "25%", "ram": "25%", "disk": "37%",
		"battery": "75%", "volume": "42%", "microphone": "42%", "datetime": "Tue, May 05  10:06",
	}
	for name, component := range injectedComponents(injectedMetrics{}) {
		t.Run(name, func(t *testing.T) {
			if err := component.Start(context.Background(), nil); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := component.Stop(); err != nil {
					t.Error(err)
				}
			})
			for range 2 {
				tree, err := component.Render(context.Background())
				if err != nil || tree == nil {
					t.Fatalf("render: tree=%v, err=%v", tree, err)
				}
				assertUsageTooltip(t, name, tree.Root)
				if text := injectedNodeText(tree.Root); !strings.Contains(text, expected[name]) {
					t.Fatalf("text=%q, want %q", text, expected[name])
				}
			}
		})
	}
}

func assertUsageTooltip(t *testing.T, name string, root *module.Node) {
	t.Helper()
	want := map[string]string{"ram": "8.0 / 32.0 GiB", "disk": "48.0 / 128.0 GiB"}[name]
	if want == "" {
		return
	}
	if !strings.Contains(root.Tooltip, want) || strings.Contains(injectedNodeText(root), "GiB") {
		t.Fatalf("usage details must be in tooltip: %+v", root)
	}
}

func TestComponentInjectedSourceErrors(t *testing.T) {
	for name, component := range injectedComponents(injectedMetrics{err: fmt.Errorf("injected source failure")}) {
		if name == "datetime" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			if err := component.Start(context.Background(), nil); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := component.Stop(); err != nil {
					t.Error(err)
				}
			})
			tree, err := component.Render(context.Background())
			if err != nil || tree == nil {
				t.Fatalf("render: tree=%v, err=%v", tree, err)
			}
			expected := "Unavailable"
			if name == "battery" {
				expected = "N/A"
			}
			if text := injectedNodeText(tree.Root); !strings.Contains(text, expected) {
				t.Fatalf("text=%q, want %q", text, expected)
			}
		})
	}
}

func TestBarComponentInjectionIsInstanceLocal(t *testing.T) {
	first := injectedComponents(injectedMetrics{})
	second := injectedComponents(injectedMetrics{})
	a := NewWithComponents(&Config{Font: "DejaVuSansMono-Bold"}, first)
	b := NewWithComponents(nil, second)
	for name, component := range first {
		if a.components[name] != component || b.components[name] != second[name] || a.components[name] == b.components[name] {
			t.Fatalf("%s: injected instance was lost or shared", name)
		}
	}
	if style, ok := a.RuntimeRoot().GetProp("style").(map[string]any); !ok || style["font"] != "DejaVuSansMono-Bold" {
		t.Fatalf("font contract not propagated: %v", style)
	}
}

type injectedWindowManager struct{}

func (injectedWindowManager) Name() string { return "injected" }
func (injectedWindowManager) GetWorkspaces() ([]wm.Workspace, error) {
	return []wm.Workspace{{ID: "4", Name: "4", Focused: true, Visible: true}}, nil
}
func (injectedWindowManager) SwitchWorkspace(string) error { return nil }
func (injectedWindowManager) Subscribe() <-chan wm.Event   { return nil }
func (injectedWindowManager) Close() error                 { return nil }

func TestWorkspaceInjectedFactory(t *testing.T) {
	called := false
	component := workspace.New(nil, workspace.WithWindowManagerFactory(func(wm.Type) (wm.WindowManager, error) { called = true; return injectedWindowManager{}, nil }))
	if err := component.Start(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := component.Stop(); err != nil {
			t.Error(err)
		}
	})
	tree, err := component.Render(context.Background())
	if !called || err != nil || tree == nil || !strings.Contains(injectedNodeText(tree.Root), "4") {
		t.Fatalf("injected workspace not rendered: called=%v, tree=%v, err=%v", called, tree, err)
	}
}

func TestWorkspaceInjectedFactoryError(t *testing.T) {
	component := workspace.New(workspace.WithWindowManagerFactory(func(wm.Type) (wm.WindowManager, error) { return nil, fmt.Errorf("injected connection failure") }))
	if err := component.Start(context.Background(), nil); err == nil || !strings.Contains(err.Error(), "injected connection failure") {
		t.Fatalf("factory error not returned: %v", err)
	}
}
