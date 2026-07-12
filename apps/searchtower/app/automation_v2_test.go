package app_test

import (
	"testing"

	searchtower "toolkit/apps/searchtower/app"
	automation "toolkit/automation/v2"
	"toolkit/core"
	"toolkit/testkit"
)

func startTowerAutomationV2(t *testing.T, factory func() *searchtower.App) *automation.Session {
	t.Helper()

	s, err := automation.Start(automation.StartConfig{
		Mode:   automation.BackendHeadless,
		Width:  640,
		Height: 480,
		AppFactory: func(string) (core.AppDefinition, error) {
			return factory(), nil
		},
	})
	if err != nil {
		t.Fatalf("automation/v2 Start: %v", err)
	}
	return s
}

func newTowerAutomationSession(t *testing.T, fm *integrationFakeMode) *automation.Session {
	t.Helper()
	return startTowerAutomationV2(t, func() *searchtower.App {
		return newTestApp(t, fm)
	})
}

func assertTowerGoldenV2(t *testing.T, s *automation.Session, golden string) {
	t.Helper()

	snap := s.Snapshot()
	if err := testkit.AssertPNGGolden(snap.Pixels, snap.Width, snap.Height, goldenPath(golden)); err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func finishTowerAutomationV2(t *testing.T, s *automation.Session) {
	t.Helper()
	if result := s.Finish(); !result.Passed {
		t.Fatalf("automation/v2 Finish: %s", result.Error)
	}
}
