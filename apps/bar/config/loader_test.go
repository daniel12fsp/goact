package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"toolkit/apps/bar/calendar"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "calendars.json")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func TestLoad_Valid(t *testing.T) {
	t.Parallel()
	path := writeConfig(t, `{
		"calendars": [
			{"id": "work", "url": "https://x/work.ics", "color": "#3A86FF",
			 "reminders": [{"match": "standup", "lead_minutes": 10}]}
		]
	}`)
	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(loaded.Sources) != 1 {
		t.Fatalf("got %d sources, want 1", len(loaded.Sources))
	}
	if loaded.Location != time.Local {
		t.Fatalf("location = %v, want time.Local", loaded.Location)
	}
	s := loaded.Sources[0]
	if s.ID != "work" || s.URL != "https://x/work.ics" {
		t.Errorf("source = %+v", s)
	}
	if s.Spec.Color != (calendar.Color{R: 0x3A, G: 0x86, B: 0xFF, A: 255}) {
		t.Errorf("color = %+v", s.Spec.Color)
	}
	if len(s.Spec.Reminders) != 1 {
		t.Fatalf("reminders = %d, want 1", len(s.Spec.Reminders))
	}
	if got := s.Spec.Reminders[0].Lead; got != 10*time.Minute {
		t.Errorf("lead = %v, want 10m", got)
	}
}

func TestLoad_MissingFileReturnsEmpty(t *testing.T) {
	t.Parallel()
	loaded, err := Load(filepath.Join(t.TempDir(), "nope.json"))
	if err != nil {
		t.Fatalf("missing file should not error, got %v", err)
	}
	if loaded.Sources != nil {
		t.Errorf("expected nil sources for missing file, got %v", loaded.Sources)
	}
	if loaded.Location != time.Local {
		t.Fatalf("location = %v, want time.Local", loaded.Location)
	}
}

func TestLoad_Timezone(t *testing.T) {
	t.Parallel()
	path := writeConfig(t, `{"timezone":"America/Manaus","calendars":[{"id":"a","url":"https://a"}]}`)
	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.Location.String() != "America/Manaus" {
		t.Fatalf("location = %v, want America/Manaus", loaded.Location)
	}
}

func TestLoad_BadTimezone(t *testing.T) {
	t.Parallel()
	path := writeConfig(t, `{"timezone":"Mars/Olympus","calendars":[{"id":"a","url":"https://a"}]}`)
	if _, err := Load(path); err == nil {
		t.Fatal("expected error for bad timezone")
	}
}

func TestLoad_DuplicateID(t *testing.T) {
	t.Parallel()
	path := writeConfig(t, `{"calendars":[
		{"id":"a","url":"https://a"},
		{"id":"a","url":"https://b"}
	]}`)
	if _, err := Load(path); err == nil {
		t.Fatal("expected error for duplicate id")
	}
}

func TestLoad_MissingURL(t *testing.T) {
	t.Parallel()
	path := writeConfig(t, `{"calendars":[{"id":"a"}]}`)
	if _, err := Load(path); err == nil {
		t.Fatal("expected error for missing url")
	}
}

func TestLoad_BadReminder(t *testing.T) {
	t.Parallel()
	path := writeConfig(t, `{"calendars":[{"id":"a","url":"https://a",
		"reminders":[{"match":"x","lead_minutes":0}]}]}`)
	if _, err := Load(path); err == nil {
		t.Fatal("expected error for reminder with zero lead")
	}
}
