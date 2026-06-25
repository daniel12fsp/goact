package daemon

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"toolkit/apps/notification/internal"
)

func TestQueueNew(t *testing.T) {
	q := NewQueue()
	if q.lastID != 1 {
		t.Errorf("expected lastID=1, got %d", q.lastID)
	}
	total, crit := q.Count()
	if total != 0 || crit != 0 {
		t.Errorf("expected empty queue, got total=%d crit=%d", total, crit)
	}
}

func TestQueuePut(t *testing.T) {
	q := NewQueue()
	n := &internal.Notification{
		Application: "test-app",
		Summary:     "hello",
		Urgency:     internal.UrgencyNormal,
	}
	q.Put(n)
	if n.ID != 1 {
		t.Errorf("expected ID=1, got %d", n.ID)
	}

	total, _ := q.Count()
	if total != 1 {
		t.Errorf("expected total=1, got %d", total)
	}
}

func TestQueuePutIncrementID(t *testing.T) {
	q := NewQueue()
	q.Put(&internal.Notification{Application: "a"})
	q.Put(&internal.Notification{Application: "b"})
	q.Put(&internal.Notification{Application: "c"})

	list := q.List()
	slices.SortFunc(list, func(a, b *internal.Notification) int { return cmp.Compare(a.ID, b.ID) })
	if len(list) != 3 {
		t.Fatalf("expected 3 notifications, got %d", len(list))
	}
	if list[0].ID != 1 || list[1].ID != 2 || list[2].ID != 3 {
		t.Errorf("expected sequential IDs, got %d %d %d", list[0].ID, list[1].ID, list[2].ID)
	}
}

func TestQueuePutReplace(t *testing.T) {
	q := NewQueue()
	n1 := &internal.Notification{Application: "VLC media player", Summary: "first"}
	q.Put(n1)

	n2 := &internal.Notification{Application: "VLC media player", Summary: "second"}
	q.Put(n2)

	list := q.List()
	if len(list) != 1 {
		t.Fatalf("expected 1 notification after replace, got %d", len(list))
	}
	if list[0].Summary != "second" {
		t.Errorf("expected 'second', got %q", list[0].Summary)
	}
	if list[0].ID != n1.ID {
		t.Errorf("expected ID=%d to be reused, got %d", n1.ID, list[0].ID)
	}
}

func TestQueueRemove(t *testing.T) {
	q := NewQueue()
	n := &internal.Notification{Application: "test"}
	q.Put(n)
	q.Remove(n.ID)

	total, _ := q.Count()
	if total != 0 {
		t.Errorf("expected empty after remove, got total=%d", total)
	}
}

func TestQueueRemoveAll(t *testing.T) {
	q := NewQueue()
	q.Put(&internal.Notification{Application: "a"})
	q.Put(&internal.Notification{Application: "b"})
	q.Put(&internal.Notification{Application: "c"})

	q.RemoveAll([]uint32{1, 3})
	list := q.List()
	if len(list) != 1 {
		t.Fatalf("expected 1 remaining, got %d", len(list))
	}
	if list[0].ID != 2 {
		t.Errorf("expected ID=2, got %d", list[0].ID)
	}
}

func TestQueueRemoveByApp(t *testing.T) {
	q := NewQueue()
	q.Put(&internal.Notification{Application: "app-a", Summary: "1"})
	q.Put(&internal.Notification{Application: "app-b", Summary: "2"})
	q.Put(&internal.Notification{Application: "app-a", Summary: "3"})

	q.RemoveByApp("app-a")
	list := q.List()
	if len(list) != 1 {
		t.Fatalf("expected 1 remaining, got %d", len(list))
	}
	if list[0].Application != "app-b" {
		t.Errorf("expected app-b, got %q", list[0].Application)
	}
}

func TestQueueClear(t *testing.T) {
	q := NewQueue()
	q.Put(&internal.Notification{Application: "app-a"})
	q.Put(&internal.Notification{Application: "app-b"})
	closed := 0
	q.OnClosed = func(*internal.Notification, internal.CloseReason) { closed++ }

	q.Clear()

	if total, _ := q.Count(); total != 0 {
		t.Fatalf("count after clear = %d, want 0", total)
	}
	if closed != 2 {
		t.Fatalf("closed callbacks = %d, want 2", closed)
	}
	n := &internal.Notification{Application: "app-c"}
	q.Put(n)
	if n.ID != 1 {
		t.Fatalf("next ID after clear = %d, want 1", n.ID)
	}
}

func TestQueueSee(t *testing.T) {
	q := NewQueue()
	var seen *internal.Notification
	q.OnSeen = func(n *internal.Notification) { seen = n }

	n := &internal.Notification{Application: "test", Urgency: internal.UrgencyCritical}
	q.Put(n)
	q.See(n.ID)

	if n.Urgency != internal.UrgencyNormal {
		t.Errorf("expected UrgencyNormal after see, got %d", n.Urgency)
	}
	if seen == nil || seen.ID != n.ID {
		t.Error("OnSeen not called")
	}
}

func TestQueueClosed(t *testing.T) {
	q := NewQueue()
	var closed *internal.Notification
	var reason internal.CloseReason
	q.OnClosed = func(n *internal.Notification, r internal.CloseReason) {
		closed = n
		reason = r
	}

	n := &internal.Notification{Application: "test"}
	q.Put(n)
	q.Remove(n.ID)

	if closed == nil || closed.ID != n.ID {
		t.Error("OnClosed not called")
	}
	if reason != internal.CloseReasonDismissed {
		t.Errorf("expected CloseReasonDismissed, got %d", reason)
	}
}

func TestQueueCount(t *testing.T) {
	q := NewQueue()
	q.Put(&internal.Notification{Urgency: internal.UrgencyCritical})
	q.Put(&internal.Notification{Urgency: internal.UrgencyNormal})
	q.Put(&internal.Notification{Urgency: internal.UrgencyLow})

	total, critical := q.Count()
	if total != 3 {
		t.Errorf("expected total=3, got %d", total)
	}
	if critical != 1 {
		t.Errorf("expected critical=1, got %d", critical)
	}
}

func TestQueueCleanup(t *testing.T) {
	q := NewQueue()

	past := time.Now().Add(-1 * time.Hour)
	future := time.Now().Add(1 * time.Hour)

	q.Put(&internal.Notification{
		Application: "notify-send",
		Deadline:    &past,
		Summary:     "expired",
	})
	q.Put(&internal.Notification{
		Application: "notify-send",
		Deadline:    &future,
		Summary:     "not-expired",
	})
	q.Put(&internal.Notification{
		Application: "other-app",
		Deadline:    &past,
		Summary:     "not-allowed",
	})

	q.Cleanup()

	list := q.List()
	if len(list) != 2 {
		t.Fatalf("expected 2 remaining, got %d", len(list))
	}
	for _, n := range list {
		if n.Summary == "expired" {
			t.Error("expired notification not removed")
		}
	}
}

func TestQueueSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notifications.json")

	q := NewQueue()
	q.Put(&internal.Notification{
		Application: "app1",
		Summary:     "test summary",
		Body:        "test body",
		Urgency:     internal.UrgencyCritical,
	})
	q.Put(&internal.Notification{Application: "app2", Urgency: internal.UrgencyLow})

	if err := q.Save(path); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded := LoadQueue(path)
	list := loaded.List()
	if len(list) != 2 {
		t.Fatalf("expected 2 loaded, got %d", len(list))
	}

	found := false
	for _, n := range list {
		if n.Application == "app1" {
			found = true
			if n.Summary != "test summary" {
				t.Errorf("expected summary 'test summary', got %q", n.Summary)
			}
			if n.Body != "test body" {
				t.Errorf("expected body 'test body', got %q", n.Body)
			}
			if n.Urgency != internal.UrgencyCritical {
				t.Errorf("expected UrgencyCritical, got %d", n.Urgency)
			}
		}
	}
	if !found {
		t.Error("app1 notification not found after load")
	}
}

func TestQueueLoadMissingFile(t *testing.T) {
	q := LoadQueue("/nonexistent/path/notifications.json")
	total, _ := q.Count()
	if total != 0 {
		t.Errorf("expected empty queue for missing file, got total=%d", total)
	}
}

func TestQueueLoadCorruptFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notifications.json")
	if err := os.WriteFile(path, []byte("not valid json"), 0644); err != nil {
		t.Fatal(err)
	}

	q := LoadQueue(path)
	total, _ := q.Count()
	if total != 0 {
		t.Errorf("expected empty queue for corrupt file, got total=%d", total)
	}
}
