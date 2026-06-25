package internal

import "time"

// Urgency levels match the D-Bus notification spec.
type Urgency uint8

const (
	UrgencyLow      Urgency = 0
	UrgencyNormal   Urgency = 1
	UrgencyCritical Urgency = 2
)

// CloseReason codes match the D-Bus NotificationClosed signal.
type CloseReason uint32

const (
	CloseReasonExpired   CloseReason = 1
	CloseReasonDismissed CloseReason = 2
	CloseReasonClosed    CloseReason = 3
	CloseReasonReserved  CloseReason = 4
)

// Notification is the shared data model between daemon and GUI.
// JSON tags match the Python Notification.asdict() output for queue file compatibility.
type Notification struct {
	ID          uint32            `json:"id"`
	Deadline    *time.Time        `json:"deadline,omitempty"`
	Summary     string            `json:"summary,omitempty"`
	Body        string            `json:"body,omitempty"`
	Application string            `json:"application,omitempty"`
	Icon        string            `json:"icon,omitempty"`
	Urgency     Urgency           `json:"urgency"`
	Actions     []string          `json:"actions,omitempty"`
	Hints       map[string]string `json:"hints,omitempty"`
	Timestamp   float64           `json:"timestamp,omitempty"`
}
