// Package log provides slog handlers with deterministic hash injection.
package log

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
)

// hashHandler is a slog.Handler wrapper that injects a deterministic "hash"
// field into every log record. The hash is computed from all record fields
// except "time", enabling easy deduplication of log entries.
type hashHandler struct {
	inner slog.Handler
	attrs []slog.Attr // accumulated from WithAttrs calls
	group string      // current group from WithGroup calls
}

// NewHashHandler wraps inner with a hash-injecting handler.
func NewHashHandler(inner slog.Handler) slog.Handler {
	return &hashHandler{inner: inner}
}

func (h *hashHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}

func (h *hashHandler) Handle(ctx context.Context, r slog.Record) error {
	// Compute hash from all fields except time.
	hash := computeRecordHash(r, h.attrs)
	r.AddAttrs(slog.String("hash", hash))
	return h.inner.Handle(ctx, r)
}

func (h *hashHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &hashHandler{
		inner: h.inner.WithAttrs(attrs),
		attrs: append(append([]slog.Attr{}, h.attrs...), attrs...),
		group: h.group,
	}
}

func (h *hashHandler) WithGroup(name string) slog.Handler {
	return &hashHandler{
		inner: h.inner.WithGroup(name),
		attrs: h.attrs,
		group: h.group + name + ".",
	}
}

// computeRecordHash builds a canonical map of all record fields (excluding
// time), serialises it to JSON, and returns a "sha256:<hex>" digest.
func computeRecordHash(r slog.Record, preAttrs []slog.Attr) string {
	m := map[string]interface{}{
		"level": r.Level.String(),
		"msg":   r.Message,
	}

	// Collect attrs from the record itself.
	r.Attrs(func(a slog.Attr) bool {
		a.Value = a.Value.Resolve()
		collectAttrs(m, a, "")
		return true
	})

	// Collect attrs from WithAttrs/WithGroup (prepended attrs).
	for _, a := range preAttrs {
		a.Value = a.Value.Resolve()
		collectAttrs(m, a, "")
	}

	data, err := json.Marshal(m)
	if err != nil {
		panic("log: hash serialisation should never fail: " + err.Error())
	}
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// collectAttrs recursively flattens slog attrs (including groups) into m.
func collectAttrs(m map[string]interface{}, a slog.Attr, prefix string) {
	key := prefix + a.Key
	if a.Value.Kind() == slog.KindGroup {
		for _, child := range a.Value.Group() {
			child.Value = child.Value.Resolve()
			collectAttrs(m, child, key+".")
		}
		return
	}
	m[key] = a.Value.Any()
}
