package x11

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestParseLocalDisplayNumber(t *testing.T) {
	cases := []struct {
		name    string
		display string
		wantN   int
		wantOK  bool
	}{
		{name: "simple", display: ":0", wantN: 0, wantOK: true},
		{name: "screen", display: ":1.0", wantN: 1, wantOK: true},
		{name: "unix_prefix", display: "unix/:2", wantN: 2, wantOK: true},
		{name: "remote_host", display: "localhost:3", wantOK: false},
		{name: "tcp_prefix_remote", display: "tcp/localhost:4.0", wantOK: false},
		{name: "explicit_socket_path", display: "/tmp/launch-12/:0", wantOK: false},
		{name: "no_colon", display: "0", wantOK: false},
		{name: "empty", display: "", wantOK: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := parseLocalDisplayNumber(tc.display)
			if ok != tc.wantOK {
				t.Fatalf("ok = %v, want %v (got=%d)", ok, tc.wantOK, got)
			}
			if ok && got != tc.wantN {
				t.Fatalf("n = %d, want %d", got, tc.wantN)
			}
		})
	}
}

func TestIsMissingX11SocketFile(t *testing.T) {
	err := errors.New("cannot connect to :0: dial unix /tmp/.X11-unix/X0: connect: no such file or directory")
	if !isMissingX11SocketFile(err, 0) {
		t.Fatal("expected true")
	}
	if isMissingX11SocketFile(err, 1) {
		t.Fatal("expected false for different display")
	}
}

func TestReadXAuthCookieHex(t *testing.T) {
	host, err := os.Hostname()
	if err != nil {
		t.Fatalf("hostname: %v", err)
	}

	tmp := t.TempDir()
	path := filepath.Join(tmp, "Xauthority")
	cookie := bytes.Repeat([]byte{0xab}, 16)
	writeXAuthorityFile(t, path, host, "0", cookie)

	t.Setenv("XAUTHORITY", path)
	got, err := readXAuthCookieHex(0)
	if err != nil {
		t.Fatalf("readXAuthCookieHex: %v", err)
	}
	want := bytes.Repeat([]byte("ab"), 16)
	if got != string(want) {
		t.Fatalf("cookie = %q, want %q", got, string(want))
	}
}

func TestReadXAuthCookieHex_NotFound(t *testing.T) {
	host, err := os.Hostname()
	if err != nil {
		t.Fatalf("hostname: %v", err)
	}

	tmp := t.TempDir()
	path := filepath.Join(tmp, "Xauthority")
	cookie := bytes.Repeat([]byte{0xab}, 16)
	writeXAuthorityFile(t, path, host, "1", cookie) // display mismatch

	t.Setenv("XAUTHORITY", path)
	_, err = readXAuthCookieHex(0)
	if err == nil {
		t.Fatal("expected error")
	}
}

func writeXAuthorityFile(t *testing.T, path, host, display string, cookie []byte) {
	t.Helper()

	var buf bytes.Buffer
	// familyLocal (256)
	mustBinaryWrite(t, &buf, uint16(256))
	mustWriteString(t, &buf, host)
	mustWriteString(t, &buf, display)
	mustWriteString(t, &buf, "MIT-MAGIC-COOKIE-1")
	mustWriteBytes(t, &buf, cookie)

	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatalf("write Xauthority file: %v", err)
	}
}

func mustWriteString(t *testing.T, w *bytes.Buffer, s string) {
	t.Helper()
	mustBinaryWrite(t, w, uint16(len(s)))
	if _, err := w.WriteString(s); err != nil {
		t.Fatalf("write string: %v", err)
	}
}

func mustWriteBytes(t *testing.T, w *bytes.Buffer, b []byte) {
	t.Helper()
	mustBinaryWrite(t, w, uint16(len(b)))
	if _, err := w.Write(b); err != nil {
		t.Fatalf("write bytes: %v", err)
	}
}

func mustBinaryWrite(t *testing.T, w *bytes.Buffer, v uint16) {
	t.Helper()
	if err := binary.Write(w, binary.BigEndian, v); err != nil {
		t.Fatalf("binary write: %v", err)
	}
}
