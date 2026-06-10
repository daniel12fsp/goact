package core

// mockTarget is a bare Target for tests.
type mockTarget struct{}

func (mockTarget) NodeIdentity() string { return "" }
