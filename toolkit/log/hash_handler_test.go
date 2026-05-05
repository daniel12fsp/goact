package log

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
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
