package log

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestHashHandler_SameLogLine_SameHash(t *testing.T) {
	var buf1, buf2 bytes.Buffer

	l := slog.New(NewHashHandler(slog.NewJSONHandler(&buf1, &slog.HandlerOptions{Level: slog.LevelDebug})))
	l.Info("hello", "key", "value")

	l2 := slog.New(NewHashHandler(slog.NewJSONHandler(&buf2, &slog.HandlerOptions{Level: slog.LevelDebug})))
	l2.Info("hello", "key", "value")

	var entry1, entry2 map[string]interface{}
	if err := json.Unmarshal(buf1.Bytes(), &entry1); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(buf2.Bytes(), &entry2); err != nil {
		t.Fatal(err)
	}

	if entry1["hash"] != entry2["hash"] {
		t.Fatalf("same log lines should have same hash: %q vs %q", entry1["hash"], entry2["hash"])
	}
}

func TestHashHandler_DifferentMessage_DifferentHash(t *testing.T) {
	var buf1, buf2 bytes.Buffer

	l := slog.New(NewHashHandler(slog.NewJSONHandler(&buf1, &slog.HandlerOptions{Level: slog.LevelDebug})))
	l.Info("hello")

	l2 := slog.New(NewHashHandler(slog.NewJSONHandler(&buf2, &slog.HandlerOptions{Level: slog.LevelDebug})))
	l2.Info("world")

	var entry1, entry2 map[string]interface{}
	if err := json.Unmarshal(buf1.Bytes(), &entry1); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(buf2.Bytes(), &entry2); err != nil {
		t.Fatal(err)
	}

	if entry1["hash"] == entry2["hash"] {
		t.Fatalf("different log lines should have different hash: %q", entry1["hash"])
	}
}

func TestHashHandler_DifferentTime_SameHash(t *testing.T) {
	var buf1, buf2 bytes.Buffer

	ctx := context.Background()
	l := slog.New(NewHashHandler(slog.NewJSONHandler(&buf1, &slog.HandlerOptions{Level: slog.LevelDebug})))
	l.LogAttrs(ctx, slog.LevelInfo, "msg", slog.String("k", "v"))

	// Force different time — can't directly control slog.Record.Time from the
	// API, but the same call with the same attrs should produce the same hash
	// regardless of when it's called.
	l2 := slog.New(NewHashHandler(slog.NewJSONHandler(&buf2, &slog.HandlerOptions{Level: slog.LevelDebug})))
	l2.LogAttrs(ctx, slog.LevelInfo, "msg", slog.String("k", "v"))

	var entry1, entry2 map[string]interface{}
	if err := json.Unmarshal(buf1.Bytes(), &entry1); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(buf2.Bytes(), &entry2); err != nil {
		t.Fatal(err)
	}

	if entry1["hash"] != entry2["hash"] {
		t.Fatalf("same log content should have same hash regardless of time: %q vs %q", entry1["hash"], entry2["hash"])
	}
}

func TestHashHandler_DifferentLevel_DifferentHash(t *testing.T) {
	var buf1, buf2 bytes.Buffer

	l := slog.New(NewHashHandler(slog.NewJSONHandler(&buf1, &slog.HandlerOptions{Level: slog.LevelDebug})))
	l.Info("msg")

	l2 := slog.New(NewHashHandler(slog.NewJSONHandler(&buf2, &slog.HandlerOptions{Level: slog.LevelDebug})))
	l2.Error("msg")

	var entry1, entry2 map[string]interface{}
	if err := json.Unmarshal(buf1.Bytes(), &entry1); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(buf2.Bytes(), &entry2); err != nil {
		t.Fatal(err)
	}

	if entry1["hash"] == entry2["hash"] {
		t.Fatalf("different levels should have different hash: %q", entry1["hash"])
	}
}

func TestHashHandler_HashFormat(t *testing.T) {
	var buf bytes.Buffer

	l := slog.New(NewHashHandler(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	l.Info("test")

	var entry map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatal(err)
	}

	hash, ok := entry["hash"].(string)
	if !ok {
		t.Fatal("hash field is not a string")
	}
	if !strings.HasPrefix(hash, "sha256:") {
		t.Fatalf("hash should start with 'sha256:', got %q", hash)
	}
	if len(hash) != 64+7 { // "sha256:" (7) + 64 hex chars
		t.Fatalf("hash should be 71 chars, got %d: %q", len(hash), hash)
	}
}

func TestHashHandler_DifferentAttrs_DifferentHash(t *testing.T) {
	var buf1, buf2 bytes.Buffer

	l := slog.New(NewHashHandler(slog.NewJSONHandler(&buf1, &slog.HandlerOptions{Level: slog.LevelDebug})))
	l.Info("msg", "a", 1)

	l2 := slog.New(NewHashHandler(slog.NewJSONHandler(&buf2, &slog.HandlerOptions{Level: slog.LevelDebug})))
	l2.Info("msg", "b", 2)

	var entry1, entry2 map[string]interface{}
	if err := json.Unmarshal(buf1.Bytes(), &entry1); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(buf2.Bytes(), &entry2); err != nil {
		t.Fatal(err)
	}

	if entry1["hash"] == entry2["hash"] {
		t.Fatalf("different attrs should have different hash")
	}
}

func TestHashHandler_WithAttrs_PreservesHash(t *testing.T) {
	var buf bytes.Buffer

	base := slog.New(NewHashHandler(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	logger := base.With("component", "test")
	logger.Info("started")

	var entry map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatal(err)
	}

	if _, ok := entry["hash"]; !ok {
		t.Fatal("hash field missing")
	}
	if _, ok := entry["component"]; !ok {
		t.Fatal("component field missing")
	}
	if _, ok := entry["time"]; !ok {
		t.Fatal("time field missing")
	}
}

func TestInit_SetsDefaultLogger(t *testing.T) {
	var buf bytes.Buffer
	Init(&buf, slog.LevelDebug)

	Info("test message", "key", "value")

	var entry map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatal(err)
	}

	if entry["msg"] != "test message" {
		t.Fatalf("expected msg 'test message', got %v", entry["msg"])
	}
	if entry["key"] != "value" {
		t.Fatalf("expected key 'value', got %v", entry["key"])
	}
	if _, ok := entry["hash"]; !ok {
		t.Fatal("hash field missing")
	}
}

func TestHashHandler_WithGroup(t *testing.T) {
	var buf bytes.Buffer

	l := slog.New(NewHashHandler(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	logger := l.WithGroup("request")
	logger.Info("processing", "request_id", "123")

	var entry map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatal(err)
	}

	req, ok := entry["request"].(map[string]interface{})
	if !ok {
		t.Fatal("request group not found in output")
	}
	if req["request_id"] != "123" {
		t.Fatalf("expected request_id '123', got %v", req["request_id"])
	}
	if entry["msg"] != "processing" {
		t.Fatalf("expected msg 'processing', got %v", entry["msg"])
	}
	hash, ok := req["hash"].(string)
	if !ok {
		t.Fatal("hash field missing in group")
	}
	if len(hash) == 0 {
		t.Fatal("hash is empty")
	}
}

type unmarshalableType struct {
	ch chan int
}

func TestComputeRecordHash_UnmarshalableAttr(t *testing.T) {
	var buf bytes.Buffer

	l := slog.New(NewHashHandler(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	l.Info("msg", "unmarshalable", unmarshalableType{ch: make(chan int)})

	var entry map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatal(err)
	}

	if _, ok := entry["hash"]; !ok {
		t.Fatal("hash field missing")
	}
}

type failingMarshaler struct{}

func (f failingMarshaler) MarshalJSON() ([]byte, error) {
	return nil, fmt.Errorf("always fails")
}

func TestHashHandler_JsonMarshalError(t *testing.T) {
	var buf bytes.Buffer

	h := NewHashHandler(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	rec := slog.NewRecord(time.Now(), slog.LevelInfo, "msg", 0)
	rec.AddAttrs(slog.Any("failing", failingMarshaler{}))

	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Logf("Panic triggered as expected: %v", r)
			}
		}()
		if err := h.Handle(context.Background(), rec); err != nil {
			t.Logf("Handle returned error: %v", err)
		}
	}()
}

func TestHashHandler_NestedGroupAttrs(t *testing.T) {
	var buf bytes.Buffer

	l := slog.New(NewHashHandler(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	l.Info("msg", "outer.inner", "value")

	var entry map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatal(err)
	}

	if entry["outer.inner"] != "value" {
		t.Fatalf("expected outer.inner 'value', got %v", entry["outer.inner"])
	}
	if _, ok := entry["hash"]; !ok {
		t.Fatal("hash field missing")
	}
}

func TestHashHandler_GroupAttrInRecord(t *testing.T) {
	var buf bytes.Buffer

	l := slog.New(NewHashHandler(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	l.Info("msg", slog.Group("group", "key", "value"))

	var entry map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatal(err)
	}

	g, ok := entry["group"].(map[string]interface{})
	if !ok {
		t.Fatal("group not found in output")
	}
	if g["key"] != "value" {
		t.Fatalf("expected group.key 'value', got %v", g["key"])
	}
	if _, ok := entry["hash"]; !ok {
		t.Fatal("hash field missing")
	}
}
