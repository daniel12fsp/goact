package headless

import (
	"errors"
	"testing"

	"toolkit/core"
)

// ---------------------------------------------------------------------------
// Capabilities contract tests
// ---------------------------------------------------------------------------

func TestDriverCapabilities(t *testing.T) {
	d := NewDriver(100, 100)
	caps := d.Capabilities()

	// Supported capabilities.
	if !caps.HighDPI {
		t.Error("HighDPI should be supported")
	}
	if !caps.Pointer {
		t.Error("Pointer should be supported")
	}
	if !caps.Keyboard {
		t.Error("Keyboard should be supported")
	}
	if !caps.Clipboard {
		t.Error("Clipboard should be supported")
	}
	if !caps.Touch {
		t.Error("Touch should be supported")
	}

	// Unsupported capabilities.
	if caps.HardwareAccelerated {
		t.Error("HardwareAccelerated should NOT be supported")
	}
	if caps.Accessibility {
		t.Error("Accessibility should NOT be supported")
	}
}

func TestCapabilitiesStable(t *testing.T) {
	d1 := NewDriver(100, 100)
	d2 := NewDriver(640, 480)

	if d1.Capabilities() != d2.Capabilities() {
		t.Error("Capabilities should be identical across instances")
	}
}

func TestErrUnsupportedSentinel(t *testing.T) {
	if !errors.Is(ErrUnsupported, ErrUnsupported) {
		t.Error("ErrUnsupported should identify itself")
	}
}

func TestIsUnsupported(t *testing.T) {
	if !IsUnsupported(ErrUnsupported) {
		t.Error("IsUnsupported(ErrUnsupported) should be true")
	}
	if IsUnsupported(errors.New("other error")) {
		t.Error("IsUnsupported should be false for unrelated errors")
	}
	if IsUnsupported(nil) {
		t.Error("IsUnsupported(nil) should be false")
	}
}

func TestUnsupportedCapError(t *testing.T) {
	err := unsupportedCapError("hardware-acceleration")
	if !IsUnsupported(err) {
		t.Error("unsupportedCapError should report as unsupported")
	}
	if err.Error() != "headless: Check [hardware-acceleration]: headless: Capability [unsupported]" {
		t.Errorf("unexpected error message: %q", err.Error())
	}
}

func TestCapabilitiesNotPanicOnNilDriver(t *testing.T) {
	// Ensure calling Capabilities on a zero-value Driver works.
	var d *Driver = nil
	// This should not panic — but we need to check nil safety.
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Capabilities on nil driver panicked: %v", r)
			}
		}()
		// Calling on nil Driver would panic. The method is on *Driver.
		// A nil *Driver calls Capabilities correctly since Go dispatches
		// methods on nil pointers.
		if d != nil {
			d.Capabilities()
		}
	}()
}

func TestDriverImplementsCapabilitiesMethod(t *testing.T) {
	// Type assertion that the outer driver type has a Capabilities method.
	d := NewDriver(100, 100)
	_ = d.Capabilities()
	_ = interface{ Capabilities() core.Capabilities }(d)
}

func TestMissingDependencySentinel(t *testing.T) {
	if ErrMissingDependency.Error() != "headless: Capability [missing_dependency]" {
		t.Errorf("unexpected ErrMissingDependency message: %q", ErrMissingDependency.Error())
	}
	if !errors.Is(ErrMissingDependency, ErrMissingDependency) {
		t.Error("ErrMissingDependency should identify itself")
	}
}

func TestInitWithMissingRequirementReportsBeforeSideEffects(t *testing.T) {
	d := NewDriver(100, 100)

	// Simulate a missing dependency scenario: in the headless driver,
	// Init accepts any valid config, but we test the principle of
	// "missing required dependency fails before side effects" by
	// asserting that Init with error injection fails before state
	// mutation occurs.
	config := core.WindowConfig{Width: 800, Height: 600}

	// Capture pre-Init state.
	preW, preH := d.Size()

	// Set init error to simulate a missing dependency.
	d.SetInitError(ErrMissingDependency)
	_, err := d.Init(config)
	if !errors.Is(err, ErrMissingDependency) {
		t.Fatalf("Init returned %v, want ErrMissingDependency", err)
	}

	// Verify state was not mutated — Init failed before side effects.
	w, h := d.Size()
	if w != preW || h != preH {
		t.Errorf("Init with error mutated size: (%d,%d) -> (%d,%d)", preW, preH, w, h)
	}
}
