package app

import "toolkit/apps/bar/app/services"

// SetWorkspaces is a test helper that primes the workspace list without
// going through a WM service poll. Used by external test packages.
func SetWorkspaces(w *Workspace, ws []services.WorkspaceInfo) {
	w.workspaces = ws
}

// SetDateTimeOnOpen wires the datepicker open callback from external tests.
func SetDateTimeOnOpen(d *DateTime, fn func(monitorID string)) { d.onOpen = fn }
