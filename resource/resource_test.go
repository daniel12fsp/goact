package resource

import (
	"errors"
	"testing"
)

func TestHandleString(t *testing.T) {
	t.Parallel()
	h := Handle{Path: "fonts/regular.ttf"}
	if got := h.String(); got != "fonts/regular.ttf" {
		t.Fatalf("Handle.String() = %q, want %q", got, "fonts/regular.ttf")
	}
}

func TestHandleZeroValue(t *testing.T) {
	t.Parallel()
	var h Handle
	if h.Path != "" {
		t.Fatalf("expected zero Handle to have empty Path, got %q", h.Path)
	}
}

func TestErrorNotFound(t *testing.T) {
	t.Parallel()
	err := Error{
		Handle:  Handle{Path: "missing.png"},
		Kind:    ErrorKindNotFound,
		Message: "file not found",
	}
	if !errors.Is(err, err) {
		t.Fatal("Error should be an error")
	}
	if err.Kind != ErrorKindNotFound {
		t.Fatalf("expected ErrorKindNotFound, got %v", err.Kind)
	}
	got := err.Error()
	if got != "resource missing.png: file not found" {
		t.Fatalf("Error() = %q", got)
	}
}

func TestErrorWithCause(t *testing.T) {
	t.Parallel()
	cause := errors.New("permission denied")
	err := Error{
		Handle:  Handle{Path: "config.yaml"},
		Kind:    ErrorKindIO,
		Message: "read failed",
		Cause:   cause,
	}
	if !errors.Is(err, cause) {
		t.Fatal("errors.Is should unwrap to cause")
	}
	got := err.Error()
	if got != "resource config.yaml: read failed: permission denied" {
		t.Fatalf("Error() = %q, want suffix 'permission denied'", got)
	}
}

func TestErrorKindZeroValue(t *testing.T) {
	t.Parallel()
	var e Error
	if e.Kind != ErrorKindUnknown {
		t.Fatalf("expected zero ErrorKind to be ErrorKindUnknown (0), got %v", e.Kind)
	}
}

func TestLoaderInterface(t *testing.T) {
	t.Parallel()
	// Ensure Loader is structurally sound at compile time.
	var _ Loader[[]byte] = &mockLoader{}
}

type mockLoader struct{}

func (m *mockLoader) Load(handle Handle) ([]byte, error) {
	if handle.Path == "" {
		return nil, Error{
			Handle:  handle,
			Kind:    ErrorKindInvalid,
			Message: "empty path",
		}
	}
	return []byte("data"), nil
}

func TestMockLoaderSuccess(t *testing.T) {
	t.Parallel()
	l := &mockLoader{}
	data, err := l.Load(Handle{Path: "test.bin"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(data) != "data" {
		t.Fatalf("expected 'data', got %q", string(data))
	}
}

func TestMockLoaderFailure(t *testing.T) {
	t.Parallel()
	l := &mockLoader{}
	_, err := l.Load(Handle{})
	if err == nil {
		t.Fatal("expected error for empty path")
	}
	var rErr Error
	if !errors.As(err, &rErr) {
		t.Fatalf("expected resource.Error, got %T", err)
	}
	if rErr.Kind != ErrorKindInvalid {
		t.Fatalf("expected ErrorKindInvalid, got %v", rErr.Kind)
	}
}
