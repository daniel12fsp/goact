package monitor

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
	display "toolkit/displayer"
)

type outputQueryFunc func(context.Context) ([]SwayOutput, error)

func (f outputQueryFunc) Outputs(ctx context.Context) ([]SwayOutput, error) { return f(ctx) }

func outputServer(t *testing.T, payload string, magic string, kind uint32) string {
	t.Helper()
	socket := filepath.Join(t.TempDir(), "sway.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		_ = conn.SetDeadline(time.Now().Add(time.Second))
		header := make([]byte, 14)
		if _, err := io.ReadFull(conn, header); err != nil {
			t.Error(err)
			return
		}
		if string(header[:6]) != "i3-ipc" || binary.LittleEndian.Uint32(header[6:10]) != 0 || binary.LittleEndian.Uint32(header[10:]) != 3 {
			t.Error("expected GET_OUTPUTS")
		}
		copy(header, magic)
		binary.LittleEndian.PutUint32(header[6:10], uint32(len(payload)))
		binary.LittleEndian.PutUint32(header[10:], kind)
		// Fragment the header to exercise stream framing.
		for _, part := range [][]byte{header[:5], header[5:], []byte(payload)} {
			if _, err := conn.Write(part); err != nil {
				return
			}
		}
	}()
	t.Cleanup(func() { _ = listener.Close(); <-done })
	return socket
}

func TestSwayOutputs(t *testing.T) {
	socket := outputServer(t, `[
 {"name":"eDP-1","active":true,"scale":2,"rect":{"x":0,"y":0,"width":1280,"height":720}},
 {"name":"off","active":false},
 {"name":"DP-1","active":true,"scale":1.25,"rect":{"x":-1920,"y":-50,"width":1920,"height":1080}},
 {"name":"DP-2","active":true,"scale":1,"rect":{"x":-1920,"y":-50,"width":1920,"height":1080}}
 ]`, "i3-ipc", 3)
	monitors, err := NewDetector(NewSwayQuery(socket)).GetMonitors(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(monitors) != 3 {
		t.Fatalf("monitors = %+v", monitors)
	}
	want := []display.MonitorInfo{
		{ID: "DP-1", Name: "DP-1", Primary: true, X: -1920, Y: -50, Width: 1920, Height: 1080, Scale: 1.25},
		{ID: "DP-2", Name: "DP-2", X: -1920, Y: -50, Width: 1920, Height: 1080, Scale: 1},
		{ID: "eDP-1", Name: "eDP-1", Width: 1280, Height: 720, Scale: 2},
	}
	if !reflect.DeepEqual(monitors, want) {
		t.Fatalf("monitors = %+v, want %+v", monitors, want)
	}
}

func TestSwayReplyErrors(t *testing.T) {
	for _, test := range []struct {
		name, payload, magic string
		kind                 uint32
	}{
		{"magic", `[]`, "badipc", 3}, {"type", `[]`, "i3-ipc", 1},
		{"json", `{`, "i3-ipc", 3}, {"null", `null`, "i3-ipc", 3},
		{"object", `{}`, "i3-ipc", 3},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewSwayQuery(outputServer(t, test.payload, test.magic, test.kind)).Outputs(context.Background())
			if err == nil {
				t.Fatal("expected invalid reply error")
			}
		})
	}
}

func TestSwayQueryFailures(t *testing.T) {
	for _, socket := range []string{"", filepath.Join(t.TempDir(), "missing")} {
		_, err := NewSwayQuery(socket).Outputs(context.Background())
		if err == nil || !strings.Contains(err.Error(), "toolkit/monitor:") {
			t.Fatalf("error = %v", err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := NewSwayQuery("unused").Outputs(ctx); err == nil {
		t.Fatal("expected cancellation")
	}
}

func TestDetectorQuerySeam(t *testing.T) {
	sentinel := errors.New("query failed")
	_, err := NewDetector(outputQueryFunc(func(context.Context) ([]SwayOutput, error) { return nil, sentinel })).GetMonitors(context.Background())
	if !errors.Is(err, sentinel) {
		t.Fatalf("error = %v", err)
	}
	monitors, err := NewDetector(outputQueryFunc(func(context.Context) ([]SwayOutput, error) { return []SwayOutput{}, nil })).GetMonitors(context.Background())
	if err != nil || len(monitors) != 0 {
		t.Fatalf("monitors = %v, err = %v", monitors, err)
	}
	for _, payload := range []string{
		`[{"active":true,"scale":1,"rect":{"width":10,"height":10}}]`,
		`[{"active":true,"name":"DP-1","scale":0,"rect":{"width":10,"height":10}}]`,
		`[{"active":true,"name":"DP-1","scale":1,"rect":{"width":0,"height":10}}]`,
	} {
		_, err := NewDetector(NewSwayQuery(outputServer(t, payload, "i3-ipc", 3))).GetMonitors(context.Background())
		if err == nil {
			t.Fatal("expected invalid output error")
		}
	}
}

func TestSwayTruncatedAndOversizedReplies(t *testing.T) {
	for _, size := range []int{0, 5, 14, 15} {
		frame := make([]byte, size)
		copy(frame, "i3-ipc")
		if size >= 14 {
			binary.LittleEndian.PutUint32(frame[6:10], 10)
			binary.LittleEndian.PutUint32(frame[10:14], 3)
		}
		if _, err := readOutputReply(bytes.NewReader(frame)); err == nil {
			t.Fatal("accepted truncated frame")
		}
	}
	frame := make([]byte, 14)
	copy(frame, "i3-ipc")
	binary.LittleEndian.PutUint32(frame[6:10], maxOutputReply+1)
	binary.LittleEndian.PutUint32(frame[10:14], 3)
	if _, err := readOutputReply(bytes.NewReader(frame)); err == nil {
		t.Fatal("accepted oversized reply")
	}
}

func TestSwayCancellationDuringRead(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "sway.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		_ = conn.SetDeadline(time.Now().Add(time.Second))
		header := make([]byte, 14)
		_, _ = io.ReadFull(conn, header)
		cancel()
		_, _ = conn.Read(make([]byte, 1))
	}()
	if _, err := NewSwayQuery(socket).Outputs(ctx); err == nil {
		t.Fatal("expected canceled read")
	}
	<-done
}
