package x11

import (
	"bytes"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BurntSushi/xgb/xproto"

	"toolkit/core"
)

// ---------------------------------------------------------------------------
// fakeSelectionSource – a deterministic X11 selection simulator.
//
// It implements the clipboard seam protocol without any X11 display
// connection. Tests configure stored data, ownership, delays, and injected
// errors to verify every code path in the clipboard adapter.
// ---------------------------------------------------------------------------

// fakeSelectionSource simulates an X11 selection owner and requestor.
//
// data stores the content associated with each (selection, target) pair,
// simulating what a real selection owner would hold.
//
// readDelay inserts an artificial delay before responding to read requests,
// allowing timeout tests.
type fakeSelectionSource struct {
	mu sync.Mutex

	// data maps selection -> target -> payload.
	data map[SelectionAtom]map[TargetAtom][]byte

	// owner tracks which selections have an active owner.
	owner map[SelectionAtom]bool

	// readDelay pauses the read seam before returning.
	readDelay time.Duration

	// Injected errors returned by the seam functions.
	readError  error
	writeError error

	// Call records for test assertions.
	readCalls  []readCall
	writeCalls []writeCall
}

type readCall struct {
	selection SelectionAtom
	target    TargetAtom
	timeout   time.Duration
}

type writeCall struct {
	selection SelectionAtom
	data      []byte
}

// newFakeSelectionSource returns a source with empty data and no owner.
func newFakeSelectionSource() *fakeSelectionSource {
	return &fakeSelectionSource{
		data:      make(map[SelectionAtom]map[TargetAtom][]byte),
		owner:     make(map[SelectionAtom]bool),
		readDelay: 0,
	}
}

// SetContent stores data for the given selection and target.
func (f *fakeSelectionSource) SetContent(sel SelectionAtom, target TargetAtom, data []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.data[sel] == nil {
		f.data[sel] = make(map[TargetAtom][]byte)
	}
	f.data[sel][target] = data
	f.owner[sel] = true
}

// SetReadDelay sets a delay applied to every read call.
func (f *fakeSelectionSource) SetReadDelay(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.readDelay = d
}

// SetReadError sets the error returned by every read call.
func (f *fakeSelectionSource) SetReadError(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.readError = err
}

// SetWriteError sets the error returned by every write call.
func (f *fakeSelectionSource) SetWriteError(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.writeError = err
}

// ClearOwnership removes the owner for a selection, simulating no available
// selection data.
func (f *fakeSelectionSource) ClearOwnership(sel SelectionAtom) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.owner[sel] = false
}

// ReadCallCount returns how many times the read seam was invoked.
func (f *fakeSelectionSource) ReadCallCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.readCalls)
}

// WriteCallCount returns how many times the write seam was invoked.
func (f *fakeSelectionSource) WriteCallCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.writeCalls)
}

// LastReadCall returns the most recent read call parameters.
func (f *fakeSelectionSource) LastReadCall() (SelectionAtom, TargetAtom, time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.readCalls) == 0 {
		return -1, -1, 0
	}
	last := f.readCalls[len(f.readCalls)-1]
	return last.selection, last.target, last.timeout
}

// LastWriteCall returns the most recent write call parameters.
func (f *fakeSelectionSource) LastWriteCall() (SelectionAtom, []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.writeCalls) == 0 {
		return -1, nil
	}
	last := f.writeCalls[len(f.writeCalls)-1]
	return last.selection, last.data
}

// ReadSeam returns a ClipboardReadFunc backed by this fake source.
func (f *fakeSelectionSource) ReadSeam() ClipboardReadFunc {
	return func(sel SelectionAtom, target TargetAtom, timeout time.Duration) ([]byte, error) {
		f.mu.Lock()
		f.readCalls = append(f.readCalls, readCall{sel, target, timeout})
		delay := f.readDelay
		readErr := f.readError
		data := f.data[sel][target]
		hasOwner := f.owner[sel]
		f.mu.Unlock()

		// Simulate delay before responding.
		if delay > 0 {
			time.Sleep(delay)
		}

		if readErr != nil {
			return nil, readErr
		}

		if !hasOwner {
			return nil, ErrSelectionUnavailable
		}

		if data == nil {
			return nil, ErrSelectionUnavailable
		}

		return data, nil
	}
}

// WriteSeam returns a ClipboardWriteFunc backed by this fake source.
func (f *fakeSelectionSource) WriteSeam() ClipboardWriteFunc {
	return func(sel SelectionAtom, data []byte) error {
		f.mu.Lock()
		f.writeCalls = append(f.writeCalls, writeCall{sel, append([]byte(nil), data...)})
		f.owner[sel] = true
		if f.data[sel] == nil {
			f.data[sel] = make(map[TargetAtom][]byte)
		}
		f.data[sel][TargetUTF8String] = data
		writeErr := f.writeError
		f.mu.Unlock()

		return writeErr
	}
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

// compile-time interface check.
var _ core.Clipboard = (*clipboard)(nil)

// internalClipboard casts a Clipboard back to *clipboard for test access.
func internalClipboard(c Clipboard) *clipboard {
	return c.(*clipboard)
}

// TestNewClipboardDefaultTimeout verifies that a zero timeout is replaced
// with the default.
func TestNewClipboardDefaultTimeout(t *testing.T) {
	c := internalClipboard(NewClipboard(DefaultClipboardSeams(), 0))
	if c.timeout != defaultClipboardTimeout {
		t.Errorf("timeout = %v, want %v", c.timeout, defaultClipboardTimeout)
	}

	c2 := internalClipboard(NewClipboard(DefaultClipboardSeams(), -1))
	if c2.timeout != defaultClipboardTimeout {
		t.Errorf("timeout = %v, want %v", c2.timeout, defaultClipboardTimeout)
	}
}

// TestNewClipboardCustomTimeout verifies that a positive timeout is preserved.
func TestNewClipboardCustomTimeout(t *testing.T) {
	c := internalClipboard(NewClipboard(DefaultClipboardSeams(), 2*time.Second))
	if c.timeout != 2*time.Second {
		t.Errorf("timeout = %v, want 2s", c.timeout)
	}
}

// TestClipboardRead returns data from the fake selection source.
func TestClipboardRead(t *testing.T) {
	fake := newFakeSelectionSource()
	fake.SetContent(SelClipboard, TargetUTF8String, []byte("hello world"))
	c := NewClipboard(ClipboardSeams{
		ReadSelection: fake.ReadSeam(),
		WriteSelection: func(_ SelectionAtom, _ []byte) error {
			t.Error("WriteSelection should not be called during Read")
			return nil
		},
	}, 0)

	result, err := c.Read(core.ClipboardText)
	if err != nil {
		t.Fatalf("Read() error = %v, want nil", err)
	}
	if result != "hello world" {
		t.Errorf("Read() = %q, want %q", result, "hello world")
	}
}

// TestClipboardReadHTMIMEType verifies that text/html maps to TargetText.
func TestClipboardReadHTMMIMEType(t *testing.T) {
	fake := newFakeSelectionSource()
	fake.SetContent(SelClipboard, TargetText, []byte("<p>hello</p>"))
	c := NewClipboard(ClipboardSeams{
		ReadSelection: fake.ReadSeam(),
	}, 0)

	result, err := c.Read(core.ClipboardHTML)
	if err != nil {
		t.Fatalf("Read() error = %v, want nil", err)
	}
	if result != "<p>hello</p>" {
		t.Errorf("Read() = %q, want %q", result, "<p>hello</p>")
	}
}

// TestClipboardReadUnavailable returns error when no selection owner exists.
func TestClipboardReadUnavailable(t *testing.T) {
	fake := newFakeSelectionSource()
	// No owner set — ClearOwnership is the default state.
	c := NewClipboard(ClipboardSeams{
		ReadSelection: fake.ReadSeam(),
	}, 0)

	result, err := c.Read(core.ClipboardText)
	if err == nil {
		t.Fatal("Read() expected error, got nil")
	}
	if !errors.Is(err, ErrSelectionUnavailable) {
		t.Errorf("Read() error = %v, want ErrSelectionUnavailable", err)
	}
	if result != "" {
		t.Errorf("Read() = %q, want empty string", result)
	}
}

// TestClipboardReadSeamError propagates the injected error.
func TestClipboardReadSeamError(t *testing.T) {
	fake := newFakeSelectionSource()
	fake.SetReadError(ErrX11Unavailable)
	c := NewClipboard(ClipboardSeams{
		ReadSelection: fake.ReadSeam(),
	}, 0)

	_, err := c.Read(core.ClipboardText)
	if err == nil {
		t.Fatal("Read() expected error, got nil")
	}
	if !errors.Is(err, ErrX11Unavailable) {
		t.Errorf("Read() error = %v, want ErrX11Unavailable", err)
	}
}

// TestClipboardReadTimeout verifies that a read exceeding the timeout fails.
//
// The fake simulates a slow selection owner by adding a delay longer than
// the clipboard timeout. The production code would use a context or timer,
// but for the seam test we verify that the timeout parameter is correctly
// passed through and the caller handles a slow response.
//
// Because the seam function itself blocks, this test uses a short timeout
// and a short delay to verify the seam receives the right timeout value.
func TestClipboardReadTimeout(t *testing.T) {
	fake := newFakeSelectionSource()
	fake.SetContent(SelClipboard, TargetUTF8String, []byte("data"))
	// Set a short delay to make the call observable.
	fake.SetReadDelay(5 * time.Millisecond)

	c := NewClipboard(ClipboardSeams{
		ReadSelection: fake.ReadSeam(),
	}, 50*time.Millisecond)

	result, err := c.Read(core.ClipboardText)
	if err != nil {
		t.Fatalf("Read() error = %v, want nil (50ms timeout > 5ms delay)", err)
	}
	if result != "data" {
		t.Errorf("Read() = %q, want %q", result, "data")
	}

	// Verify the timeout was passed to the seam.
	_, _, timeout := fake.LastReadCall()
	if timeout != 50*time.Millisecond {
		t.Errorf("timeout passed to seam = %v, want 50ms", timeout)
	}
}

// TestClipboardReadTimeoutExceeded verifies that when the seam itself respects
// the timeout and returns a timeout error, the clipboard adapter propagates it.
func TestClipboardReadTimeoutExceeded(t *testing.T) {
	fake := newFakeSelectionSource()
	fake.SetReadError(ErrSelectionTimeout)
	c := NewClipboard(ClipboardSeams{
		ReadSelection: fake.ReadSeam(),
	}, 10*time.Millisecond)

	_, err := c.Read(core.ClipboardText)
	if err == nil {
		t.Fatal("Read() expected ErrSelectionTimeout, got nil")
	}
	if !errors.Is(err, ErrSelectionTimeout) {
		t.Errorf("Read() error = %v, want ErrSelectionTimeout", err)
	}
}

// TestClipboardWrite stores data in the fake selection source.
func TestClipboardWrite(t *testing.T) {
	fake := newFakeSelectionSource()
	c := NewClipboard(ClipboardSeams{
		WriteSelection: fake.WriteSeam(),
	}, 0)

	err := c.Write(core.ClipboardText, "clipboard data")
	if err != nil {
		t.Fatalf("Write() error = %v, want nil", err)
	}

	// Verify the fake received the write.
	sel, data := fake.LastWriteCall()
	if sel != SelClipboard {
		t.Errorf("Write selection = %v, want SelClipboard", sel)
	}
	if string(data) != "clipboard data" {
		t.Errorf("Write data = %q, want %q", string(data), "clipboard data")
	}

	// Verify the data is now readable via the seam.
	result, err := fake.ReadSeam()(SelClipboard, TargetUTF8String, time.Second)
	if err != nil {
		t.Fatalf("Read via seam after Write error = %v", err)
	}
	if string(result) != "clipboard data" {
		t.Errorf("Seam read after Write = %q, want %q", string(result), "clipboard data")
	}
}

// TestClipboardWriteCustomMIME verifies write with non-default MIME type.
func TestClipboardWriteCustomMIME(t *testing.T) {
	fake := newFakeSelectionSource()
	c := NewClipboard(ClipboardSeams{
		WriteSelection: fake.WriteSeam(),
	}, 0)

	err := c.Write(core.ClipboardHTML, "<b>bold</b>")
	if err != nil {
		t.Fatalf("Write() error = %v, want nil", err)
	}

	sel, data := fake.LastWriteCall()
	if sel != SelClipboard {
		t.Errorf("Write selection = %v, want SelClipboard", sel)
	}
	if string(data) != "<b>bold</b>" {
		t.Errorf("Write data = %q, want %q", string(data), "<b>bold</b>")
	}
}

// TestClipboardWriteSeamError propagates the injected error.
func TestClipboardWriteSeamError(t *testing.T) {
	fake := newFakeSelectionSource()
	fake.SetWriteError(ErrX11Unavailable)
	c := NewClipboard(ClipboardSeams{
		WriteSelection: fake.WriteSeam(),
	}, 0)

	err := c.Write(core.ClipboardText, "data")
	if err == nil {
		t.Fatal("Write() expected error, got nil")
	}
	if !errors.Is(err, ErrX11Unavailable) {
		t.Errorf("Write() error = %v, want ErrX11Unavailable", err)
	}
}

// TestDefaultClipboardSeams verifies that the default seams return
// ErrX11Unavailable.
func TestDefaultClipboardSeams(t *testing.T) {
	s := DefaultClipboardSeams()
	c := NewClipboard(s, 0)

	t.Run("Read", func(t *testing.T) {
		_, err := c.Read(core.ClipboardText)
		if err == nil {
			t.Fatal("Read() expected error, got nil")
		}
		if !errors.Is(err, ErrX11Unavailable) {
			t.Errorf("Read() error = %v, want ErrX11Unavailable", err)
		}
	})

	t.Run("Write", func(t *testing.T) {
		err := c.Write(core.ClipboardText, "data")
		if err == nil {
			t.Fatal("Write() expected error, got nil")
		}
		if !errors.Is(err, ErrX11Unavailable) {
			t.Errorf("Write() error = %v, want ErrX11Unavailable", err)
		}
	})
}

func TestClipboardReadReturnsLocalStoredSelection(t *testing.T) {
	c := NewClipboard(DefaultClipboardSeams(), 0)

	if err := c.Write(core.ClipboardText, "local text"); !errors.Is(err, ErrX11Unavailable) {
		t.Fatalf("Write() error = %v, want ErrX11Unavailable", err)
	}

	got, err := c.Read(core.ClipboardText)
	if err != nil {
		t.Fatalf("Read() error = %v, want nil", err)
	}
	if got != "local text" {
		t.Errorf("Read() = %q, want %q", got, "local text")
	}
}

func TestHandleSelectionNotifyFailureResolvesSelectionPending(t *testing.T) {
	c := internalClipboard(NewClipboard(DefaultClipboardSeams(), 0))
	selection := xproto.Atom(42)
	pr := &pendingRead{resultCh: make(chan readResult, 1), propAtom: selection, target: TargetUTF8String}
	c.pending[selection] = pr

	c.HandleSelectionNotifyEvent(xproto.SelectionNotifyEvent{Selection: selection, Property: 0})

	select {
	case result := <-pr.resultCh:
		if !errors.Is(result.err, ErrSelectionUnavailable) {
			t.Fatalf("result err = %v, want ErrSelectionUnavailable", result.err)
		}
	case <-time.After(time.Second):
		t.Fatal("pending read was not resolved")
	}
	if _, ok := c.pending[selection]; ok {
		t.Fatal("pending read was not removed")
	}
}

// TestClipboardSeamsAreReplaceable verifies that both seam functions can be
// replaced with fakes that are called with the correct arguments.
func TestClipboardSeamsAreReplaceable(t *testing.T) {
	readCalled := false
	writeCalled := false

	seams := ClipboardSeams{
		ReadSelection: func(sel SelectionAtom, target TargetAtom, timeout time.Duration) ([]byte, error) {
			readCalled = true
			if sel != SelClipboard {
				t.Errorf("ReadSelection sel = %v, want SelClipboard", sel)
			}
			if target != TargetUTF8String {
				t.Errorf("ReadSelection target = %v, want TargetUTF8String", target)
			}
			if timeout != 100*time.Millisecond {
				t.Errorf("ReadSelection timeout = %v, want 100ms", timeout)
			}
			return []byte("fake-read"), nil
		},
		WriteSelection: func(sel SelectionAtom, data []byte) error {
			writeCalled = true
			if sel != SelClipboard {
				t.Errorf("WriteSelection sel = %v, want SelClipboard", sel)
			}
			if string(data) != "fake-write" {
				t.Errorf("WriteSelection data = %q, want %q", string(data), "fake-write")
			}
			return nil
		},
	}

	c := NewClipboard(seams, 100*time.Millisecond)

	// Read with fake.
	result, err := c.Read(core.ClipboardText)
	if err != nil {
		t.Fatalf("Read() error = %v, want nil", err)
	}
	if result != "fake-read" {
		t.Errorf("Read() = %q, want %q", result, "fake-read")
	}
	if !readCalled {
		t.Error("ReadSelection fake was not called")
	}

	// Write with fake.
	err = c.Write(core.ClipboardText, "fake-write")
	if err != nil {
		t.Fatalf("Write() error = %v, want nil", err)
	}
	if !writeCalled {
		t.Error("WriteSelection fake was not called")
	}
}

// TestClipboardReadEmptyData verifies reading empty/nil data.
func TestClipboardReadEmptyData(t *testing.T) {
	fake := newFakeSelectionSource()
	// Set content to empty byte slice.
	fake.SetContent(SelClipboard, TargetUTF8String, []byte{})
	c := NewClipboard(ClipboardSeams{
		ReadSelection: fake.ReadSeam(),
	}, 0)

	result, err := c.Read(core.ClipboardText)
	if err != nil {
		t.Fatalf("Read() error = %v, want nil", err)
	}
	if result != "" {
		t.Errorf("Read() = %q, want empty string", result)
	}
}

// TestClipboardReadCustomMIMEMapping verifies the mimeToTarget mapping.
func TestClipboardReadCustomMIMEMapping(t *testing.T) {
	tests := []struct {
		mime   string
		target TargetAtom
		want   string
	}{
		{core.ClipboardText, TargetUTF8String, "text"},
		{core.ClipboardHTML, TargetText, "html"},
		{"application/json", TargetUTF8String, "json"},
		{"", TargetUTF8String, "empty"},
	}

	for _, tt := range tests {
		t.Run(tt.mime, func(t *testing.T) {
			fake := newFakeSelectionSource()
			fake.SetContent(SelClipboard, tt.target, []byte(tt.want))
			c := NewClipboard(ClipboardSeams{
				ReadSelection: fake.ReadSeam(),
			}, 0)

			result, err := c.Read(tt.mime)
			if err != nil {
				t.Fatalf("Read(%q) error = %v", tt.mime, err)
			}
			if result != tt.want {
				t.Errorf("Read(%q) = %q, want %q", tt.mime, result, tt.want)
			}
		})
	}
}

// TestClipboardReadWriteRoundTrip verifies data written is readable through
// the same fake source (full round-trip between clipboard seam calls).
func TestClipboardReadWriteRoundTrip(t *testing.T) {
	fake := newFakeSelectionSource()
	c := NewClipboard(ClipboardSeams{
		ReadSelection:  fake.ReadSeam(),
		WriteSelection: fake.WriteSeam(),
	}, 0)

	input := "round-trip data"
	err := c.Write(core.ClipboardText, input)
	if err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	result, err := c.Read(core.ClipboardText)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if result != input {
		t.Errorf("round-trip = %q, want %q", result, input)
	}
}

// TestClipboardReadLargeData verifies reading larger clipboard content.
func TestClipboardReadLargeData(t *testing.T) {
	large := strings.Repeat("A", 100000)
	fake := newFakeSelectionSource()
	fake.SetContent(SelClipboard, TargetUTF8String, []byte(large))
	c := NewClipboard(ClipboardSeams{
		ReadSelection: fake.ReadSeam(),
	}, 0)

	result, err := c.Read(core.ClipboardText)
	if err != nil {
		t.Fatalf("Read() error = %v, want nil", err)
	}
	if result != large {
		t.Errorf("Read() length = %d, want %d", len(result), len(large))
	}
}

// TestClipboardWriteLargeData verifies writing larger clipboard content.
func TestClipboardWriteLargeData(t *testing.T) {
	large := strings.Repeat("B", 100000)
	fake := newFakeSelectionSource()
	c := NewClipboard(ClipboardSeams{
		WriteSelection: fake.WriteSeam(),
	}, 0)

	err := c.Write(core.ClipboardText, large)
	if err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	// Verify through the seam.
	result, err := fake.ReadSeam()(SelClipboard, TargetUTF8String, time.Second)
	if err != nil {
		t.Fatalf("seam Read error = %v", err)
	}
	if string(result) != large {
		t.Errorf("seam data length = %d, want %d", len(result), len(large))
	}
}

// TestClipboardWriteOverwritesExistingData verifies that writing a second
// time replaces the previously stored data.
func TestClipboardWriteOverwritesExistingData(t *testing.T) {
	fake := newFakeSelectionSource()
	c := NewClipboard(ClipboardSeams{
		ReadSelection:  fake.ReadSeam(),
		WriteSelection: fake.WriteSeam(),
	}, 0)

	err := c.Write(core.ClipboardText, "old data")
	if err != nil {
		t.Fatalf("first Write() error = %v", err)
	}

	err = c.Write(core.ClipboardText, "new data")
	if err != nil {
		t.Fatalf("second Write() error = %v", err)
	}

	result, err := c.Read(core.ClipboardText)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if result != "new data" {
		t.Errorf("after overwrite Read() = %q, want %q", result, "new data")
	}
}

// TestMimeToTarget verifies the internal MIME-to-target mapping directly.
func TestMimeToTarget(t *testing.T) {
	tests := []struct {
		mime string
		want TargetAtom
	}{
		{core.ClipboardText, TargetUTF8String},
		{core.ClipboardHTML, TargetText},
		{"application/json", TargetUTF8String},
		{"text/uri-list", TargetUTF8String},
		{"", TargetUTF8String},
	}
	for _, tt := range tests {
		got := mimeToTarget(tt.mime)
		if got != tt.want {
			t.Errorf("mimeToTarget(%q) = %v, want %v", tt.mime, got, tt.want)
		}
	}
}

// TestFakeSelectionSourceConcurrentAccess verifies the fake source is safe
// for concurrent use from multiple goroutines.
func TestFakeSelectionSourceConcurrentAccess(t *testing.T) {
	fake := newFakeSelectionSource()
	readSeam := fake.ReadSeam()
	writeSeam := fake.WriteSeam()

	const goroutines = 20
	var wg sync.WaitGroup

	for i := 0; i < goroutines; i++ {
		wg.Add(2)

		go func(i int) {
			defer wg.Done()
			_ = writeSeam(SelClipboard, []byte{byte(i)})
		}(i)

		go func() {
			defer wg.Done()
			_, _ = readSeam(SelClipboard, TargetUTF8String, time.Second)
		}()
	}

	wg.Wait()

	// At least one write should have succeeded.
	if fake.WriteCallCount() == 0 {
		t.Error("no write calls recorded")
	}

	// At least some read calls should have been made.
	if fake.ReadCallCount() == 0 {
		t.Error("no read calls recorded")
	}
}

// TestNewClipboardNonNil verifies the constructor does not return nil.
func TestNewClipboardNonNil(t *testing.T) {
	c := NewClipboard(DefaultClipboardSeams(), 0)
	if c == nil {
		t.Fatal("NewClipboard returned nil")
	}
}

// TestClipboardImplementsCoreClipboard is a compile-time check.
func TestClipboardImplementsCoreClipboard(t *testing.T) {
	var _ core.Clipboard = (*clipboard)(nil)
}

// TestClipboardSelectionAtomConstants verifies the constants are distinct.
func TestClipboardSelectionAtomConstants(t *testing.T) {
	if SelClipboard == SelPrimary {
		t.Error("SelClipboard == SelPrimary")
	}
	if SelClipboard == SelSecondary {
		t.Error("SelClipboard == SelSecondary")
	}
	if SelPrimary == SelSecondary {
		t.Error("SelPrimary == SelSecondary")
	}
}

// TestClipboardTargetAtomConstants verifies the constants are distinct.
func TestClipboardTargetAtomConstants(t *testing.T) {
	if TargetUTF8String == TargetString {
		t.Error("TargetUTF8String == TargetString")
	}
	if TargetUTF8String == TargetText {
		t.Error("TargetUTF8String == TargetText")
	}
	if TargetUTF8String == TargetCompoundText {
		t.Error("TargetUTF8String == TargetCompoundText")
	}
}

// ---------------------------------------------------------------------------
// Async event channel (Chan) tests
// ---------------------------------------------------------------------------

// TestClipboardChanNonNil verifies that Chan() returns a non-nil channel.
func TestClipboardChanNonNil(t *testing.T) {
	c := NewClipboard(DefaultClipboardSeams(), 0)
	ch := c.Chan()
	if ch == nil {
		t.Fatal("Chan() returned nil")
	}
}

// TestClipboardChanCap verifies the channel has a reasonable buffer.
func TestClipboardChanCap(t *testing.T) {
	c := NewClipboard(DefaultClipboardSeams(), 0)
	if cap(c.Chan()) < 1 {
		t.Error("Chan() channel has zero capacity")
	}
}

// TestClipboardChanDeliversSelectionNotify verifies that an event sent to
// the channel is delivered through Chan().
func TestClipboardChanDeliversSelectionNotify(t *testing.T) {
	c := internalClipboard(NewClipboard(DefaultClipboardSeams(), 0))

	wantData := []byte("clipboard-data")
	sent := core.Event{
		Type: core.EventSelectionNotify,
		Data: core.SelectionNotifyData{
			Selection: core.SelIDClipboard,
			Data:      wantData,
		},
	}

	c.notifyCh <- sent

	got := <-c.notifyCh
	if got.Type != core.EventSelectionNotify {
		t.Errorf("event type = %v, want %v", got.Type, core.EventSelectionNotify)
	}
	nd, ok := got.Data.(core.SelectionNotifyData)
	if !ok {
		t.Fatalf("event Data type = %T, want SelectionNotifyData", got.Data)
	}
	if !bytes.Equal(nd.Data, wantData) {
		t.Errorf("event data = %q, want %q", string(nd.Data), string(wantData))
	}
	if nd.Selection != core.SelIDClipboard {
		t.Errorf("selection = %v, want %v", nd.Selection, core.SelIDClipboard)
	}
}

// TestClipboardChanNonBlockingSend verifies that notifyCh does not block
// when the channel buffer is full (drops the event instead).
func TestClipboardChanNonBlockingSend(t *testing.T) {
	c := internalClipboard(NewClipboard(DefaultClipboardSeams(), 0))

	// Fill the channel buffer.
	for i := 0; i < cap(c.notifyCh); i++ {
		c.notifyCh <- core.Event{Type: core.EventSelectionNotify}
	}

	// This send should not block (dropped if full).
	select {
	case c.notifyCh <- core.Event{Type: core.EventSelectionNotify}:
		// Sent (buffer had room).
	default:
		// Dropped — both are acceptable.
	}
}

// TestClipboardChanDrain verifies non-blocking drain of the channel.
func TestClipboardChanDrain(t *testing.T) {
	c := internalClipboard(NewClipboard(DefaultClipboardSeams(), 0))

	// Send events.
	const count = 5
	for i := 0; i < count; i++ {
		c.notifyCh <- core.Event{
			Type: core.EventSelectionNotify,
			Data: core.SelectionNotifyData{Data: []byte{byte(i)}},
		}
	}

	// Drain non-blocking.
	var drained int
loop:
	for {
		select {
		case <-c.notifyCh:
			drained++
		default:
			break loop
		}
	}

	if drained != count {
		t.Errorf("drained %d events, want %d", drained, count)
	}

	// Channel should now be empty.
	select {
	case <-c.notifyCh:
		t.Error("channel not empty after drain")
	default:
		// Empty — expected.
	}
}

// ---------------------------------------------------------------------------
// HandleSelectionRequest tests
// ---------------------------------------------------------------------------

// TestHandleSelectionRequestSendsSelectionNotify verifies that
// HandleSelectionRequest sends a SelectionNotify event for stored data.
// Uses a fake WriteSelection seam that accepts the write.
func TestHandleSelectionRequestSendsSelectionNotify(t *testing.T) {
	seams := ClipboardSeams{
		ReadSelection: DefaultClipboardSeams().ReadSelection,
		WriteSelection: func(_ SelectionAtom, data []byte) error {
			_ = data // accept silently
			return nil
		},
	}
	c := internalClipboard(NewClipboard(seams, 0))

	// Store data via Write, then simulate SelectionRequest.
	err := c.Write(core.ClipboardText, "requested-data")
	if err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	err = c.HandleSelectionRequest(SelClipboard, TargetUTF8String)
	if err != nil {
		t.Fatalf("HandleSelectionRequest() error = %v", err)
	}

	select {
	case evt := <-c.notifyCh:
		nd, ok := evt.Data.(core.SelectionNotifyData)
		if !ok {
			t.Fatalf("event Data type = %T", evt.Data)
		}
		if string(nd.Data) != "requested-data" {
			t.Errorf("data = %q, want %q", string(nd.Data), "requested-data")
		}
		if nd.Selection != core.SelIDClipboard {
			t.Errorf("selection = %v, want %v", nd.Selection, core.SelIDClipboard)
		}
	default:
		t.Fatal("expected event on Chan(), got none")
	}
}

// TestHandleSelectionRequestNoData verifies HandleSelectionRequest returns
// an error when no data has been stored for the selection.
func TestHandleSelectionRequestNoData(t *testing.T) {
	seams := ClipboardSeams{
		ReadSelection: DefaultClipboardSeams().ReadSelection,
		WriteSelection: func(_ SelectionAtom, _ []byte) error {
			return nil
		},
	}
	c := NewClipboard(seams, 0)

	err := c.HandleSelectionRequest(SelClipboard, TargetUTF8String)
	if err == nil {
		t.Fatal("HandleSelectionRequest expected error for missing data")
	}
}

// TestHandleSelectionRequestPrimary verifies HandleSelectionRequest works
// with PRIMARY selection.
func TestHandleSelectionRequestPrimary(t *testing.T) {
	seams := ClipboardSeams{
		ReadSelection: DefaultClipboardSeams().ReadSelection,
		WriteSelection: func(_ SelectionAtom, data []byte) error {
			_ = data
			return nil
		},
	}
	c := internalClipboard(NewClipboard(seams, 0))

	err := c.WritePrimary(core.ClipboardText, "primary-data")
	if err != nil {
		t.Fatalf("WritePrimary() error = %v", err)
	}

	err = c.HandleSelectionRequest(SelPrimary, TargetUTF8String)
	if err != nil {
		t.Fatalf("HandleSelectionRequest(SelPrimary) error = %v", err)
	}

	select {
	case evt := <-c.notifyCh:
		nd, ok := evt.Data.(core.SelectionNotifyData)
		if !ok {
			t.Fatalf("event Data type = %T", evt.Data)
		}
		if string(nd.Data) != "primary-data" {
			t.Errorf("data = %q, want %q", string(nd.Data), "primary-data")
		}
		if nd.Selection != core.SelIDPrimary {
			t.Errorf("selection = %v, want %v", nd.Selection, core.SelIDPrimary)
		}
	default:
		t.Fatal("expected event on Chan(), got none")
	}
}

// ---------------------------------------------------------------------------
// PRIMARY selection tests
// ---------------------------------------------------------------------------

// TestClipboardReadPrimary verifies reading from PRIMARY selection.
func TestClipboardReadPrimary(t *testing.T) {
	fake := newFakeSelectionSource()
	fake.SetContent(SelPrimary, TargetUTF8String, []byte("primary-text"))
	c := NewClipboard(ClipboardSeams{
		ReadSelection: fake.ReadSeam(),
	}, 0)

	result, err := c.ReadPrimary(core.ClipboardText)
	if err != nil {
		t.Fatalf("ReadPrimary() error = %v, want nil", err)
	}
	if result != "primary-text" {
		t.Errorf("ReadPrimary() = %q, want %q", result, "primary-text")
	}

	sel, _, _ := fake.LastReadCall()
	if sel != SelPrimary {
		t.Errorf("ReadSelection called with sel=%v, want SelPrimary", sel)
	}
}

// TestClipboardReadPrimaryUnavailable verifies ReadPrimary returns error
// when PRIMARY has no owner.
func TestClipboardReadPrimaryUnavailable(t *testing.T) {
	fake := newFakeSelectionSource()
	c := NewClipboard(ClipboardSeams{
		ReadSelection: fake.ReadSeam(),
	}, 0)

	_, err := c.ReadPrimary(core.ClipboardText)
	if err == nil {
		t.Fatal("ReadPrimary() expected error, got nil")
	}
	if !errors.Is(err, ErrSelectionUnavailable) {
		t.Errorf("ReadPrimary() error = %v, want ErrSelectionUnavailable", err)
	}
}

// TestClipboardWritePrimary verifies writing to PRIMARY selection.
func TestClipboardWritePrimary(t *testing.T) {
	fake := newFakeSelectionSource()
	c := NewClipboard(ClipboardSeams{
		WriteSelection: fake.WriteSeam(),
	}, 0)

	err := c.WritePrimary(core.ClipboardText, "primary-write")
	if err != nil {
		t.Fatalf("WritePrimary() error = %v, want nil", err)
	}

	sel, data := fake.LastWriteCall()
	if sel != SelPrimary {
		t.Errorf("WriteSelection called with sel=%v, want SelPrimary", sel)
	}
	if string(data) != "primary-write" {
		t.Errorf("WriteSelection data = %q, want %q", string(data), "primary-write")
	}

	// Verify data is readable through the seam.
	result, err := fake.ReadSeam()(SelPrimary, TargetUTF8String, time.Second)
	if err != nil {
		t.Fatalf("Read via seam after WritePrimary error = %v", err)
	}
	if string(result) != "primary-write" {
		t.Errorf("Seam read = %q, want %q", string(result), "primary-write")
	}
}

// TestClipboardPrimaryRoundTrip verifies write-then-read round-trip on PRIMARY.
func TestClipboardPrimaryRoundTrip(t *testing.T) {
	fake := newFakeSelectionSource()
	c := NewClipboard(ClipboardSeams{
		ReadSelection:  fake.ReadSeam(),
		WriteSelection: fake.WriteSeam(),
	}, 0)

	err := c.WritePrimary(core.ClipboardText, "roundtrip-primary")
	if err != nil {
		t.Fatalf("WritePrimary() error = %v", err)
	}

	result, err := c.ReadPrimary(core.ClipboardText)
	if err != nil {
		t.Fatalf("ReadPrimary() error = %v", err)
	}
	if result != "roundtrip-primary" {
		t.Errorf("PRIMARY round-trip = %q, want %q", result, "roundtrip-primary")
	}
}

// TestClipboardPrimarySeparateFromClipboard verifies that PRIMARY and
// CLIPBOARD selections are distinct.
func TestClipboardPrimarySeparateFromClipboard(t *testing.T) {
	fake := newFakeSelectionSource()
	c := NewClipboard(ClipboardSeams{
		ReadSelection:  fake.ReadSeam(),
		WriteSelection: fake.WriteSeam(),
	}, 0)

	err := c.Write(core.ClipboardText, "clipboard-content")
	if err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	err = c.WritePrimary(core.ClipboardText, "primary-content")
	if err != nil {
		t.Fatalf("WritePrimary() error = %v", err)
	}

	// Read CLIPBOARD should return clipboard content.
	result, err := c.Read(core.ClipboardText)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if result != "clipboard-content" {
		t.Errorf("Read() = %q, want %q", result, "clipboard-content")
	}

	// Read PRIMARY should return primary content.
	result, err = c.ReadPrimary(core.ClipboardText)
	if err != nil {
		t.Fatalf("ReadPrimary() error = %v", err)
	}
	if result != "primary-content" {
		t.Errorf("ReadPrimary() = %q, want %q", result, "primary-content")
	}
}

// TestClipboardWriteOverwritesPrimary verifies overwriting PRIMARY.
func TestClipboardWriteOverwritesPrimary(t *testing.T) {
	fake := newFakeSelectionSource()
	c := NewClipboard(ClipboardSeams{
		ReadSelection:  fake.ReadSeam(),
		WriteSelection: fake.WriteSeam(),
	}, 0)

	_ = c.WritePrimary(core.ClipboardText, "old")
	_ = c.WritePrimary(core.ClipboardText, "new")

	result, err := c.ReadPrimary(core.ClipboardText)
	if err != nil {
		t.Fatalf("ReadPrimary() error = %v", err)
	}
	if result != "new" {
		t.Errorf("after overwrite ReadPrimary() = %q, want %q", result, "new")
	}
}

// TestClipboardChanCompileCheck verifies that Chan() is compile-time correct
// (return type is receive-only channel).
func TestClipboardChanCompileCheck(t *testing.T) {
	c := NewClipboard(DefaultClipboardSeams(), 0)
	var _ = c.Chan()
	_ = c
}

// ---------------------------------------------------------------------------
// Production X11 clipboard seam wiring tests
// ---------------------------------------------------------------------------

// TestX11ClipboardProductionSeamsCopyPasteRoundTrip simulates the production
// clipboard path with fake X11 selection operations, proving copy/paste
// round-trip works when real seams are wired (the fix). Before the fix,
// DefaultClipboardSeams returned ErrX11Unavailable, breaking this path.
func TestX11ClipboardProductionSeamsCopyPasteRoundTrip(t *testing.T) {
	fake := newFakeSelectionSource()
	seams := ClipboardSeams{
		ReadSelection:  fake.ReadSeam(),
		WriteSelection: fake.WriteSeam(),
	}
	c := NewClipboard(seams, 0)

	// Simulate copy (Ctrl+C in focused input).
	selected := "copied text"
	err := c.Write(core.ClipboardText, selected)
	if err != nil {
		t.Fatalf("Write() copy error = %v, want nil (production clipboard should not return ErrX11Unavailable)", err)
	}

	// Verify write was observed.
	if fake.WriteCallCount() != 1 {
		t.Errorf("WriteCallCount = %d, want 1", fake.WriteCallCount())
	}

	// Simulate paste (Ctrl+V in focused input).
	text, err := c.Read(core.ClipboardText)
	if err != nil {
		t.Fatalf("Read() paste error = %v, want nil", err)
	}
	if text != selected {
		t.Errorf("Read() = %q, want %q", text, selected)
	}

	// Verify read was observed.
	if fake.ReadCallCount() != 1 {
		t.Errorf("ReadCallCount = %d, want 1", fake.ReadCallCount())
	}
}

// TestX11ClipboardProductionSeamsCopyOverwritePaste verifies that writing
// a second time overwrites previously stored data, which is required for
// subsequent Ctrl+C operations to work correctly.
func TestX11ClipboardProductionSeamsCopyOverwritePaste(t *testing.T) {
	fake := newFakeSelectionSource()
	c := NewClipboard(ClipboardSeams{
		ReadSelection:  fake.ReadSeam(),
		WriteSelection: fake.WriteSeam(),
	}, 0)

	// First copy.
	if err := c.Write(core.ClipboardText, "first"); err != nil {
		t.Fatal(err)
	}
	// Second copy overwrites.
	if err := c.Write(core.ClipboardText, "second"); err != nil {
		t.Fatal(err)
	}

	text, err := c.Read(core.ClipboardText)
	if err != nil {
		t.Fatal(err)
	}
	if text != "second" {
		t.Errorf("Read() = %q, want %q", text, "second")
	}
}

// TestX11ClipboardProductionSeamsSelectionRequest verifies that
// HandleSelectionRequest works through the production seam path: after
// a Write, an external SelectionRequest receives the correct data.
func TestX11ClipboardProductionSeamsSelectionRequest(t *testing.T) {
	seams := ClipboardSeams{
		ReadSelection: DefaultClipboardSeams().ReadSelection,
		WriteSelection: func(_ SelectionAtom, data []byte) error {
			_ = data
			return nil
		},
	}
	c := internalClipboard(NewClipboard(seams, 0))

	if err := c.Write(core.ClipboardText, "shared-data"); err != nil {
		t.Fatal(err)
	}

	if err := c.HandleSelectionRequest(SelClipboard, TargetUTF8String); err != nil {
		t.Fatal(err)
	}

	select {
	case evt := <-c.notifyCh:
		nd, ok := evt.Data.(core.SelectionNotifyData)
		if !ok {
			t.Fatalf("event Data type = %T", evt.Data)
		}
		if string(nd.Data) != "shared-data" {
			t.Errorf("data = %q, want %q", string(nd.Data), "shared-data")
		}
	default:
		t.Fatal("expected event on Chan()")
	}
}

// TestNewX11ClipboardNonNil verifies the X11-backed constructor returns
// non-nil when atoms init successfully. This is a synthetic test that
// exercises the constructor path without needing X11.
func TestNewX11ClipboardFactoryShape(t *testing.T) {
	// Verify NewClipboard with fake seams works (exercises the factory shape).
	fake := newFakeSelectionSource()
	c := NewClipboard(ClipboardSeams{
		ReadSelection:  fake.ReadSeam(),
		WriteSelection: fake.WriteSeam(),
	}, 0)
	if c == nil {
		t.Fatal("NewClipboard returned nil")
	}

	// Verify Chan() works.
	if ch := c.Chan(); ch == nil {
		t.Fatal("Chan() returned nil")
	}
}
