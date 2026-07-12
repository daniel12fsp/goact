package app

import (
	"testing"

	automation "toolkit/automation/v2"
	"toolkit/core"
	"toolkit/testkit"
)

func newShortEditorAutomationSession(t *testing.T, mode automation.BackendMode) *automation.Session {
	t.Helper()

	s, err := automation.Start(automation.StartConfig{
		Mode:    mode,
		Width:   640,
		Height:  480,
		Fixture: "short-editor",
		AppFactory: func(string) (core.AppDefinition, error) {
			return newShortEditorGoldenApp(t), nil
		},
	})
	if err != nil {
		t.Fatalf("automation/v2 Start: %v", err)
	}
	return s
}

func assertShortEditorGoldenV2(t *testing.T, s *automation.Session, golden string) {
	t.Helper()

	snap := s.Snapshot()
	if err := testkit.AssertPNGGolden(snap.Pixels, snap.Width, snap.Height, shortEditorGoldenPath(golden)); err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func finishShortEditorAutomationV2(t *testing.T, s *automation.Session) {
	t.Helper()
	if result := s.Finish(); !result.Passed {
		t.Fatalf("automation/v2 Finish: %s", result.Error)
	}
}
