package testkit

import (
	"testing"
	"toolkit/core"
)

func TestInjectPointer(t *testing.T) {
	d := NewDriver(800, 600)
	d.InjectPointer(100, 200, 1)

	events, err := d.Poll()
	if err != nil {
		t.Fatalf("Poll returned error: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	e := events[0]
	if e.Type != core.EventClick {
		t.Errorf("event type = %q, want %q", e.Type, core.EventClick)
	}
	pd, ok := e.Data.(core.PointerEventData)
	if !ok {
		t.Fatalf("event data type = %T, want core.PointerEventData", e.Data)
	}
	if pd.X != 100 || pd.Y != 200 {
		t.Errorf("PointerEventData position = (%f,%f), want (100,200)", pd.X, pd.Y)
	}
	if pd.Button != 1 {
		t.Errorf("PointerEventData button = %d, want 1", pd.Button)
	}
	if pd.Source != "testkit" {
		t.Errorf("PointerEventData source = %q, want %q", pd.Source, "testkit")
	}
}

func TestInjectPointerMove(t *testing.T) {
	d := NewDriver(800, 600)
	d.InjectPointerMove(50, 75)

	events, err := d.Poll()
	if err != nil {
		t.Fatalf("Poll returned error: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	e := events[0]
	if e.Type != core.EventPointer {
		t.Errorf("event type = %q, want %q", e.Type, core.EventPointer)
	}
	pd, ok := e.Data.(core.PointerEventData)
	if !ok {
		t.Fatalf("event data type = %T, want core.PointerEventData", e.Data)
	}
	if pd.X != 50 || pd.Y != 75 {
		t.Errorf("PointerEventData position = (%f,%f), want (50,75)", pd.X, pd.Y)
	}
	if pd.Button != 0 {
		t.Errorf("PointerEventData button = %d, want 0", pd.Button)
	}
}

func TestInjectPointerUp(t *testing.T) {
	d := NewDriver(800, 600)
	// Set last known position via InjectPointer
	d.InjectPointer(100, 200, 1)
	d.Poll() // drain

	d.InjectPointerUp(1)

	events, err := d.Poll()
	if err != nil {
		t.Fatalf("Poll returned error: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	e := events[0]
	if e.Type != core.EventPointer {
		t.Errorf("event type = %q, want %q", e.Type, core.EventPointer)
	}
	pd, ok := e.Data.(core.PointerEventData)
	if !ok {
		t.Fatalf("event data type = %T, want core.PointerEventData", e.Data)
	}
	// Should use last known position
	if pd.X != 100 || pd.Y != 200 {
		t.Errorf("PointerEventData position = (%f,%f), want (100,200) from last known", pd.X, pd.Y)
	}
	if pd.Button != 1 {
		t.Errorf("PointerEventData button = %d, want 1", pd.Button)
	}
}

func TestInjectPointerUpTracksPosition(t *testing.T) {
	d := NewDriver(800, 600)
	d.InjectPointer(10, 20, 1)     // sets lastX=10, lastY=20
	d.InjectPointerMove(30, 40)    // updates lastX=30, lastY=40
	d.Poll()                       // drain both

	d.InjectPointerUp(2)

	events, _ := d.Poll()
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	pd := events[0].Data.(core.PointerEventData)
	if pd.X != 30 || pd.Y != 40 {
		t.Errorf("PointerEventData position = (%f,%f), want (30,40) — should use last pointer move", pd.X, pd.Y)
	}
}

func TestInjectKeyDown(t *testing.T) {
	d := NewDriver(800, 600)
	d.InjectKeyDown("a", core.ShiftMask)

	events, err := d.Poll()
	if err != nil {
		t.Fatalf("Poll returned error: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	e := events[0]
	if e.Type != core.EventKeyDown {
		t.Errorf("event type = %q, want %q", e.Type, core.EventKeyDown)
	}
	kd, ok := e.Data.(core.KeyEventData)
	if !ok {
		t.Fatalf("event data type = %T, want core.KeyEventData", e.Data)
	}
	if kd.Key != "a" {
		t.Errorf("KeyEventData Key = %q, want %q", kd.Key, "a")
	}
	if kd.Rune != 0 {
		t.Errorf("KeyEventData Rune = %q, want 0", kd.Rune)
	}
	if kd.Modifiers != core.ShiftMask {
		t.Errorf("KeyEventData Modifiers = %d, want %d", kd.Modifiers, core.ShiftMask)
	}
	if kd.Source != "testkit" {
		t.Errorf("KeyEventData source = %q, want %q", kd.Source, "testkit")
	}
}

func TestInjectKeyUp(t *testing.T) {
	d := NewDriver(800, 600)
	d.InjectKeyUp("Enter", core.CtrlMask)

	events, err := d.Poll()
	if err != nil {
		t.Fatalf("Poll returned error: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	e := events[0]
	if e.Type != core.EventKeyUp {
		t.Errorf("event type = %q, want %q", e.Type, core.EventKeyUp)
	}
	kd, ok := e.Data.(core.KeyEventData)
	if !ok {
		t.Fatalf("event data type = %T, want core.KeyEventData", e.Data)
	}
	if kd.Key != "Enter" {
		t.Errorf("KeyEventData Key = %q, want %q", kd.Key, "Enter")
	}
}

func TestInjectRune(t *testing.T) {
	d := NewDriver(800, 600)
	d.InjectRune('a', 0)

	events, err := d.Poll()
	if err != nil {
		t.Fatalf("Poll returned error: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	e := events[0]
	if e.Type != core.EventKeyDown {
		t.Errorf("event type = %q, want %q", e.Type, core.EventKeyDown)
	}
	kd, ok := e.Data.(core.KeyEventData)
	if !ok {
		t.Fatalf("event data type = %T, want core.KeyEventData", e.Data)
	}
	if kd.Rune != 'a' {
		t.Errorf("KeyEventData Rune = %q, want 'a'", kd.Rune)
	}
	if kd.Key != "a" {
		t.Errorf("KeyEventData Key = %q, want %q", kd.Key, "a")
	}
	if kd.Modifiers != 0 {
		t.Errorf("KeyEventData Modifiers = %d, want 0", kd.Modifiers)
	}
}

func TestInjectRuneNonPrintable(t *testing.T) {
	d := NewDriver(800, 600)
	d.InjectRune(0x00, 0) // null byte

	events, _ := d.Poll()
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	e := events[0]
	if e.Type != core.EventKeyDown {
		t.Errorf("event type = %q, want %q", e.Type, core.EventKeyDown)
	}
	kd := e.Data.(core.KeyEventData)
	if kd.Rune != 0x00 {
		t.Errorf("KeyEventData Rune = %q, want 0x00", kd.Rune)
	}
	if kd.Key != "Unknown" {
		t.Errorf("KeyEventData Key = %q, want %q for non-printable rune", kd.Key, "Unknown")
	}
}

func TestInjectScroll(t *testing.T) {
	d := NewDriver(800, 600)
	d.InjectScroll(0, -1)

	events, err := d.Poll()
	if err != nil {
		t.Fatalf("Poll returned error: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	e := events[0]
	if e.Type != core.EventScroll {
		t.Errorf("event type = %q, want %q", e.Type, core.EventScroll)
	}
	sd, ok := e.Data.(core.DragEventData)
	if !ok {
		t.Fatalf("event data type = %T, want core.DragEventData", e.Data)
	}
	if sd.DX != 0 || sd.DY != -1 {
		t.Errorf("scroll delta = (%f,%f), want (0,-1)", sd.DX, sd.DY)
	}
}

func TestMultipleInjectionsQueueInOrder(t *testing.T) {
	d := NewDriver(800, 600)
	d.InjectPointer(10, 20, 1)
	d.InjectPointerMove(30, 40)
	d.InjectKeyDown("a", 0)

	events, err := d.Poll()
	if err != nil {
		t.Fatalf("Poll returned error: %v", err)
	}
	if len(events) != 3 {
		t.Fatalf("expected 3 events, got %d", len(events))
	}
	if events[0].Type != core.EventClick {
		t.Errorf("events[0].Type = %q, want %q", events[0].Type, core.EventClick)
	}
	if events[1].Type != core.EventPointer {
		t.Errorf("events[1].Type = %q, want %q", events[1].Type, core.EventPointer)
	}
	if events[2].Type != core.EventKeyDown {
		t.Errorf("events[2].Type = %q, want %q", events[2].Type, core.EventKeyDown)
	}
}

func TestPollReturnsNilWhenQueueEmpty(t *testing.T) {
	d := NewDriver(800, 600)
	events, err := d.Poll()
	if err != nil {
		t.Fatalf("Poll returned error: %v", err)
	}
	if len(events) != 0 {
		t.Errorf("expected empty events, got %d", len(events))
	}
}

func TestPollClearsQueue(t *testing.T) {
	d := NewDriver(800, 600)
	d.InjectPointer(0, 0, 1)

	// First Poll drains the queue
	events1, _ := d.Poll()
	if len(events1) != 1 {
		t.Fatalf("first Poll: expected 1 event, got %d", len(events1))
	}

	// Second Poll returns empty
	events2, _ := d.Poll()
	if len(events2) != 0 {
		t.Errorf("second Poll: expected 0 events, got %d", len(events2))
	}
}

func TestInjectWithZeroCoordinates(t *testing.T) {
	d := NewDriver(800, 600)
	d.InjectPointer(0, 0, 1)

	events, _ := d.Poll()
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	pd := events[0].Data.(core.PointerEventData)
	if pd.X != 0 || pd.Y != 0 {
		t.Errorf("zero coordinates: got (%f,%f)", pd.X, pd.Y)
	}
}

func TestInjectWithNegativeCoordinates(t *testing.T) {
	d := NewDriver(800, 600)
	d.InjectPointer(-5, -10, 1)

	events, _ := d.Poll()
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	pd := events[0].Data.(core.PointerEventData)
	if pd.X != -5 || pd.Y != -10 {
		t.Errorf("negative coordinates: got (%f,%f), want (-5,-10)", pd.X, pd.Y)
	}
}
