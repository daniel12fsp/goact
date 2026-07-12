package app_test

import (
	"testing"

	automation "toolkit/automation/v2"
	"toolkit/core"
	"toolkit/testkit"
)

func startBarAutomationV2(t *testing.T, app core.AppDefinition) *automation.Session {
	t.Helper()

	s, err := automation.Start(automation.StartConfig{
		Mode:   automation.BackendHeadless,
		Width:  1200,
		Height: 32,
		AppFactory: func(string) (core.AppDefinition, error) {
			return app, nil
		},
	})
	if err != nil {
		t.Fatalf("automation/v2 Start: %v", err)
	}
	return s
}

func assertBarGoldenV2(t *testing.T, app core.AppDefinition, golden string) {
	t.Helper()

	s := startBarAutomationV2(t, app)
	defer func() {
		if result := s.Finish(); !result.Passed {
			t.Fatalf("automation/v2 Finish: %s", result.Error)
		}
	}()

	snap := s.Snapshot()
	if err := testkit.AssertPNGGolden(snap.Pixels, snap.Width, snap.Height, goldenPath(golden)); err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}
