package daemon

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"toolkit/apps/notification/internal"
)

// NotificationQueue is an in-memory notification store protected by a read-write mutex.
type NotificationQueue struct {
	mu            sync.RWMutex
	lastID        uint32
	notifications map[uint32]*internal.Notification

	OnSeen   func(*internal.Notification)
	OnClosed func(*internal.Notification, internal.CloseReason)
}

// NewQueue creates an empty notification queue.
func NewQueue() *NotificationQueue {
	return &NotificationQueue{
		lastID:        1,
		notifications: make(map[uint32]*internal.Notification),
	}
}

// LoadQueue reads a notification queue from a JSON file.
// Returns an empty queue if the file doesn't exist or is corrupt.
func LoadQueue(path string) *NotificationQueue {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		if os.IsNotExist(err) {
			slog.Info("Creating empty notification queue")
			return NewQueue()
		}
		slog.Warn("Failed to read queue file, starting empty", "path", path, "error", err)
		return NewQueue()
	}

	var notifications []internal.Notification
	if err := json.Unmarshal(data, &notifications); err != nil {
		slog.Warn("Failed to parse queue file, starting empty", "path", path, "error", err)
		return NewQueue()
	}

	q := NewQueue()
	q.mu.Lock()
	defer q.mu.Unlock()

	for i := range notifications {
		n := notifications[i]
		if n.ID == 0 {
			n.ID = q.lastID
			q.lastID++
		} else if n.ID >= q.lastID {
			q.lastID = n.ID + 1
		}
		q.notifications[n.ID] = &n
	}
	slog.Info("Loaded notification queue", "count", len(q.notifications))
	return q
}

// Save writes the notification queue to a JSON file.
func (q *NotificationQueue) Save(path string) error {
	q.mu.RLock()
	defer q.mu.RUnlock()

	list := make([]internal.Notification, 0, len(q.notifications))
	for _, n := range q.notifications {
		list = append(list, *n)
	}

	data, err := json.Marshal(list)
	if err != nil {
		return fmt.Errorf("marshal queue: %w", err)
	}
	if err := os.WriteFile(filepath.Clean(path), data, 0o600); err != nil {
		return fmt.Errorf("write queue file: %w", err)
	}
	slog.Info("Saved notification queue", "count", len(list))
	return nil
}

// Put inserts or replaces a notification. Assigns a new ID if id==0.
func (q *NotificationQueue) Put(n *internal.Notification) {
	q.mu.Lock()
	defer q.mu.Unlock()

	// Check single-notification replace.
	if slices.Contains(internal.SingleNotification, n.Application) {
		for _, existing := range q.notifications {
			if existing.Application == n.Application {
				n.ID = existing.ID
				q.notifications[n.ID] = n
				slog.Info("Replaced notification", "id", n.ID, "app", n.Application)
				return
			}
		}
	}

	// Check explicit replaces_id.
	if n.ID != 0 {
		if _, ok := q.notifications[n.ID]; ok {
			q.notifications[n.ID] = n
			slog.Info("Replaced notification", "id", n.ID)
			return
		}
	}

	// New notification.
	n.ID = q.lastID
	q.lastID++
	q.notifications[n.ID] = n
	slog.Info("Added notification", "id", n.ID, "app", n.Application)
}

// Remove deletes a notification by ID and fires OnClosed.
func (q *NotificationQueue) Remove(id uint32) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.removeLocked(id)
}

func (q *NotificationQueue) removeLocked(id uint32) {
	n, ok := q.notifications[id]
	if !ok {
		return
	}
	slog.Info("Removing notification", "id", id)
	delete(q.notifications, id)
	if q.OnClosed != nil {
		q.OnClosed(n, internal.CloseReasonDismissed)
	}
}

// RemoveAll deletes multiple notifications by ID.
func (q *NotificationQueue) RemoveAll(ids []uint32) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, id := range ids {
		q.removeLocked(id)
	}
}

// RemoveByApp deletes all notifications for a given application.
func (q *NotificationQueue) RemoveByApp(app string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	var toRemove []uint32
	for id, n := range q.notifications {
		if n.Application == app {
			toRemove = append(toRemove, id)
		}
	}
	for _, id := range toRemove {
		q.removeLocked(id)
	}
}

// Clear deletes all notifications and resets the ID counter.
func (q *NotificationQueue) Clear() {
	q.mu.Lock()
	defer q.mu.Unlock()
	for id := range q.notifications {
		q.removeLocked(id)
	}
	q.lastID = 1
}

// See marks a notification as seen (urgency → Normal) and fires OnSeen.
func (q *NotificationQueue) See(id uint32) {
	q.mu.Lock()
	defer q.mu.Unlock()

	n, ok := q.notifications[id]
	if !ok {
		slog.Warn("Unable to find notification to see", "id", id)
		return
	}
	n.Urgency = internal.UrgencyNormal
	slog.Info("Seeing notification", "id", id)
	if q.OnSeen != nil {
		q.OnSeen(n)
	}
}

// Cleanup removes expired notifications for apps in the allowed-to-expire list.
func (q *NotificationQueue) Cleanup() {
	q.mu.Lock()
	defer q.mu.Unlock()

	now := time.Now()
	var toRemove []uint32
	for _, n := range q.notifications {
		if n.Deadline == nil {
			continue
		}
		if !slices.Contains(internal.AllowedToExpire, n.Application) {
			continue
		}
		if n.Deadline.Before(now) {
			toRemove = append(toRemove, n.ID)
		}
	}
	for _, id := range toRemove {
		n := q.notifications[id]
		slog.Info("Expired notification", "id", id)
		if q.OnClosed != nil {
			q.OnClosed(n, internal.CloseReasonExpired)
		}
		delete(q.notifications, id)
	}
}

// Count returns total and critical notification counts.
func (q *NotificationQueue) Count() (total, critical int) {
	q.mu.RLock()
	defer q.mu.RUnlock()
	for _, n := range q.notifications {
		total++
		if n.Urgency == internal.UrgencyCritical {
			critical++
		}
	}
	return
}

// List returns a slice of all notifications.
func (q *NotificationQueue) List() []*internal.Notification {
	q.mu.RLock()
	defer q.mu.RUnlock()
	list := make([]*internal.Notification, 0, len(q.notifications))
	for _, n := range q.notifications {
		list = append(list, n)
	}
	return list
}
