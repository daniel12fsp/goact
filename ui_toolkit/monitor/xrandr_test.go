package monitor

import "testing"

func TestParseXRandrOutputSkipsConnectedWithoutGeometry(t *testing.T) {
	output := "DP-0 connected primary 2560x1080+0+0\nDP-4 connected (normal left inverted right x axis y axis)\nHDMI-0 connected 1920x1080+2560+0\n"

	monitors, err := parseXRandrOutput(output)
	if err != nil {
		t.Fatalf("parseXRandrOutput returned error: %v", err)
	}

	if len(monitors) != 2 {
		t.Fatalf("expected 2 monitors, got %d", len(monitors))
	}
}

func TestParseXRandrOutputDedupeSameGeometry(t *testing.T) {
	output := "DP-0 connected primary 2560x1080+0+0\nDP-4 connected 2560x1080+0+0\nHDMI-0 connected 1920x1080+2560+0\n"

	monitors, err := parseXRandrOutput(output)
	if err != nil {
		t.Fatalf("parseXRandrOutput returned error: %v", err)
	}

	if len(monitors) != 2 {
		t.Fatalf("expected 2 monitors after dedupe, got %d", len(monitors))
	}

	if monitors[0].ID != "DP-0" {
		t.Fatalf("expected primary DP-0 to be kept, got %s", monitors[0].ID)
	}
}
