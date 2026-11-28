package components

// SearchTowerStatus describes background work without changing input state.
type SearchTowerStatus struct {
	// Label is alternative text for the icon, not visible status wording.
	Label  string
	Busy   bool
	Failed bool
}

// SearchTowerStatusProvider optionally exposes background readiness to the launcher.
type SearchTowerStatusProvider interface {
	UISearchStatus() SearchTowerStatus
}
