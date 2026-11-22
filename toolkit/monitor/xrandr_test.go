//go:build !wayland || x11

package monitor

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	display "toolkit/displayer"
)

func TestGetMonitorsPrefersSwayOutputNames(t *testing.T) {
	// A working XWayland query must not replace the compositor connector name:
	// workspace IPC reports DP-1, not XWAYLAND0.
	original := xrandrRunner
	t.Cleanup(func() { SetXRandrRunner(original) })
	SetXRandrRunner(&mockXRandr{output: []byte("XWAYLAND0 connected primary 1920x1080+0+0")})
	t.Setenv("SWAYSOCK", outputServer(t, `[
		{"name":"DP-1","active":true,"scale":1.25,"rect":{"x":0,"y":0,"width":1536,"height":864}}
	]`, "i3-ipc", 3))

	monitors, err := GetMonitors()
	if err != nil {
		t.Fatal(err)
	}
	want := []display.MonitorInfo{{ID: "DP-1", Name: "DP-1", Width: 1536, Height: 864, Scale: 1.25, Primary: true}}
	if !reflect.DeepEqual(monitors, want) {
		t.Fatalf("monitors = %+v, want %+v", monitors, want)
	}

	// Outside Sway, retain XRandR discovery.
	t.Setenv("SWAYSOCK", "")
	monitors, err = GetMonitors()
	if err != nil || len(monitors) != 1 || monitors[0].ID != "XWAYLAND0" {
		t.Fatalf("XRandR monitors = %+v, error = %v", monitors, err)
	}
}

func TestGetMonitorsSwayFailureDoesNotUseXRandr(t *testing.T) {
	t.Setenv("SWAYSOCK", filepath.Join(t.TempDir(), "missing.sock"))
	monitors, err := GetMonitors()
	if err == nil || monitors != nil {
		t.Fatalf("expected Sway discovery failure, got monitors = %+v, error = %v", monitors, err)
	}
}

type mockXRandr struct {
	output []byte
	err    error
}

func (m *mockXRandr) Output() ([]byte, error) {
	return m.output, m.err
}

func TestParseGeometryEmpty(t *testing.T) {
	x, y, w, h, ok := parseGeometry("")
	if ok {
		t.Fatal("expected parseGeometry to fail for empty string")
	}
	_ = x
	_ = y
	_ = w
	_ = h
}

func TestParseGeometryWrongFormatParts(t *testing.T) {
	x, y, w, h, ok := parseGeometry("2560x1080")
	if ok {
		t.Fatal("expected parseGeometry to fail for wrong format (not 3 parts)")
	}
	_ = x
	_ = y
	_ = w
	_ = h
}

func TestParseGeometryWrongWidthHeightFormat(t *testing.T) {
	x, y, w, h, ok := parseGeometry("invalid+0+0")
	if ok {
		t.Fatal("expected parseGeometry to fail for wrong widthxheight format")
	}
	_ = x
	_ = y
	_ = w
	_ = h
}

func TestParseGeometryInvalidWidth(t *testing.T) {
	x, y, w, h, ok := parseGeometry("0x1080+0+0")
	if ok {
		t.Fatal("expected parseGeometry to fail for width = 0")
	}
	_ = x
	_ = y
	_ = w
	_ = h
}

func TestParseGeometryInvalidHeight(t *testing.T) {
	x, y, w, h, ok := parseGeometry("2560x0+0+0")
	if ok {
		t.Fatal("expected parseGeometry to fail for height = 0")
	}
	_ = x
	_ = y
	_ = w
	_ = h
}

func TestParseGeometryNegativeWidth(t *testing.T) {
	x, y, w, h, ok := parseGeometry("-2560x1080+0+0")
	if ok {
		t.Fatal("expected parseGeometry to fail for negative width")
	}
	_ = x
	_ = y
	_ = w
	_ = h
}

func TestParseGeometryInvalidX(t *testing.T) {
	x, y, w, h, ok := parseGeometry("2560x1080+abc+0")
	if ok {
		t.Fatal("expected parseGeometry to fail for invalid x")
	}
	_ = x
	_ = y
	_ = w
	_ = h
}

func TestParseGeometryInvalidY(t *testing.T) {
	x, y, w, h, ok := parseGeometry("2560x1080+0+abc")
	if ok {
		t.Fatal("expected parseGeometry to fail for invalid y")
	}
	_ = x
	_ = y
	_ = w
	_ = h
}

func TestParseGeometryValid(t *testing.T) {
	x, y, w, h, ok := parseGeometry("2560x1080+100+200")
	if !ok {
		t.Fatal("expected parseGeometry to succeed")
	}
	if x != 100 || y != 200 || w != 2560 || h != 1080 {
		t.Fatalf("expected 100,200,2560,1080, got %d,%d,%d,%d", x, y, w, h)
	}
}

func TestDedupeByGeometryEmpty(t *testing.T) {
	result := dedupeByGeometry(nil)
	if len(result) != 0 {
		t.Fatalf("expected 0 monitors, got %d", len(result))
	}
}

func TestDedupeByGeometryEmptySlice(t *testing.T) {
	result := dedupeByGeometry([]display.MonitorInfo{})
	if len(result) != 0 {
		t.Fatalf("expected 0 monitors, got %d", len(result))
	}
}

func TestDedupeByGeometrySingle(t *testing.T) {
	input := []display.MonitorInfo{
		{ID: "DP-0", Width: 1920, Height: 1080, Primary: false},
	}
	result := dedupeByGeometry(input)
	if len(result) != 1 {
		t.Fatalf("expected 1 monitor, got %d", len(result))
	}
}

func TestDedupeByGeometryDifferentGeometry(t *testing.T) {
	input := []display.MonitorInfo{
		{ID: "DP-0", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: false},
		{ID: "DP-1", X: 1920, Y: 0, Width: 2560, Height: 1080, Primary: false},
	}
	result := dedupeByGeometry(input)
	if len(result) != 2 {
		t.Fatalf("expected 2 monitors, got %d", len(result))
	}
}

func TestDedupeByGeometryMultipleSameGeometryDifferentRank(t *testing.T) {
	input := []display.MonitorInfo{
		{ID: "DP-0", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: false},
		{ID: "DP-1", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: true},
	}
	result := dedupeByGeometry(input)
	if len(result) != 1 {
		t.Fatalf("expected 1 monitor after dedupe, got %d", len(result))
	}
	if result[0].ID != "DP-1" {
		t.Fatalf("expected primary monitor to be kept, got %s", result[0].ID)
	}
}

func TestDedupeByGeometrySetsPrimaryIfNone(t *testing.T) {
	input := []display.MonitorInfo{
		{ID: "DP-0", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: false},
		{ID: "DP-1", X: 1920, Y: 0, Width: 2560, Height: 1080, Primary: false},
	}
	result := dedupeByGeometry(input)
	if !result[0].Primary {
		t.Fatal("expected first monitor to be primary")
	}
}

func TestMonitorRankNonPrimary(t *testing.T) {
	m := display.MonitorInfo{Width: 1920, Height: 1080, Primary: false}
	rank := monitorRank(m)
	if rank != 1920*1080 {
		t.Fatalf("expected rank %d, got %d", 1920*1080, rank)
	}
}

func TestMonitorRankPrimary(t *testing.T) {
	m := display.MonitorInfo{Width: 1920, Height: 1080, Primary: true}
	rank := monitorRank(m)
	expected := 1000 + 1920*1080
	if rank != expected {
		t.Fatalf("expected rank %d, got %d", expected, rank)
	}
}

func TestGetMonitorsFromXRandrSuccess(t *testing.T) {
	orig := xrandrRunner
	defer func() { xrandrRunner = orig }()

	xrandrRunner = &mockXRandr{
		output: []byte("DP-0 connected primary 1920x1080+0+0\n"),
	}

	monitors, err := GetMonitors()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(monitors) != 1 {
		t.Fatalf("expected 1 monitor, got %d", len(monitors))
	}
	if monitors[0].ID != "DP-0" {
		t.Fatalf("expected DP-0, got %s", monitors[0].ID)
	}
}

func TestGetMonitorsFromXRandrError(t *testing.T) {
	orig := xrandrRunner
	defer func() { xrandrRunner = orig }()

	xrandrRunner = &mockXRandr{
		err: errors.New("xrandr failed"),
	}

	_, err := GetMonitors()
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestParseXRandrOutputEmptyOutputCreatesDefault(t *testing.T) {
	monitors, err := parseXRandrOutput("")
	if err != nil {
		t.Fatalf("parseXRandrOutput returned error: %v", err)
	}

	if len(monitors) != 1 {
		t.Fatalf("expected 1 default monitor, got %d", len(monitors))
	}
	if monitors[0].ID != "default" {
		t.Fatalf("expected default monitor, got %s", monitors[0].ID)
	}
	if !monitors[0].Primary {
		t.Fatal("expected default monitor to be primary")
	}
}

func TestParseXRandrOutputNoPrimarySetsFirstAsPrimary(t *testing.T) {
	output := "DP-0 connected 1920x1080+0+0\nDP-1 connected 2560x1080+1920+0\n"

	monitors, err := parseXRandrOutput(output)
	if err != nil {
		t.Fatalf("parseXRandrOutput returned error: %v", err)
	}

	if !monitors[0].Primary {
		t.Fatal("expected first monitor to be primary")
	}
}

func TestParseXRandrOutputAlreadyHasPrimary(t *testing.T) {
	output := "DP-0 connected 1920x1080+0+0\nDP-1 connected primary 2560x1080+1920+0\n"

	monitors, err := parseXRandrOutput(output)
	if err != nil {
		t.Fatalf("parseXRandrOutput returned error: %v", err)
	}

	if !monitors[0].Primary {
		t.Fatal("expected first monitor (DP-1 after sort) to be primary")
	}
	if monitors[0].ID != "DP-1" {
		t.Fatalf("expected DP-1 first, got %s", monitors[0].ID)
	}
}

func TestParseXRandrOutputSkipsLinesWithoutConnected(t *testing.T) {
	output := "Screen 0: minimum 8 x 8, current 3840 x 1080\nDP-0 connected primary 1920x1080+0+0\n"

	monitors, err := parseXRandrOutput(output)
	if err != nil {
		t.Fatalf("parseXRandrOutput returned error: %v", err)
	}

	if len(monitors) != 1 {
		t.Fatalf("expected 1 monitor, got %d", len(monitors))
	}
}

func TestParseXRandrOutputSkipsInsufficientParts(t *testing.T) {
	output := "DP-0 connected\nDP-1 connected primary 1920x1080+0+0\n"

	monitors, err := parseXRandrOutput(output)
	if err != nil {
		t.Fatalf("parseXRandrOutput returned error: %v", err)
	}

	if len(monitors) != 1 {
		t.Fatalf("expected 1 monitor, got %d", len(monitors))
	}
}

func TestParseXRandrOutputSkipsInvalidGeometry(t *testing.T) {
	output := "DP-0 connected invalid_geometry\nDP-1 connected primary 1920x1080+0+0\n"

	monitors, err := parseXRandrOutput(output)
	if err != nil {
		t.Fatalf("parseXRandrOutput returned error: %v", err)
	}

	if len(monitors) != 1 {
		t.Fatalf("expected 1 monitor, got %d", len(monitors))
	}
}

func TestParseXRandrOutputMultiplePrimary(t *testing.T) {
	output := "DP-0 connected primary 1920x1080+0+0\nDP-1 connected primary 2560x1080+1920+0\n"

	monitors, err := parseXRandrOutput(output)
	if err != nil {
		t.Fatalf("parseXRandrOutput returned error: %v", err)
	}

	if len(monitors) != 2 {
		t.Fatalf("expected 2 monitors, got %d", len(monitors))
	}
}

func TestParseXRandrOutputSortsByPrimaryThenPosition(t *testing.T) {
	output := "DP-0 connected 1920x1080+1920+0\nDP-1 connected primary 1920x1080+0+0\n"

	monitors, err := parseXRandrOutput(output)
	if err != nil {
		t.Fatalf("parseXRandrOutput returned error: %v", err)
	}

	if monitors[0].ID != "DP-1" {
		t.Fatalf("expected primary first, got %s", monitors[0].ID)
	}
}

func TestParseXRandrOutputSkipsDisconnected(t *testing.T) {
	output := "DP-0 connected primary 1920x1080+0+0\nDP-1 disconnected\nHDMI-0 connected 1920x1080+1920+0\n"

	monitors, err := parseXRandrOutput(output)
	if err != nil {
		t.Fatalf("parseXRandrOutput returned error: %v", err)
	}

	if len(monitors) != 2 {
		t.Fatalf("expected 2 monitors, got %d", len(monitors))
	}
}

func TestGetMonitorsFromXRandrParsesError(t *testing.T) {
	orig := xrandrRunner
	defer func() { xrandrRunner = orig }()

	xrandrRunner = &mockXRandr{
		output: []byte("invalid output"),
	}

	monitors, err := GetMonitors()
	if err != nil {
		t.Fatalf("expected no error even with invalid output, got %v", err)
	}
	if len(monitors) < 1 {
		t.Fatalf("expected at least 1 default monitor")
	}
}

func TestDedupeByGeometryEmptyResult(t *testing.T) {
	input := []display.MonitorInfo{}
	result := dedupeByGeometry(input)
	if len(result) != 0 {
		t.Fatalf("expected 0 monitors, got %d", len(result))
	}
}

func TestDedupeByGeometrySortTieBreaker(t *testing.T) {
	input := []display.MonitorInfo{
		{ID: "B-monitor", X: 10, Y: 0, Width: 1920, Height: 1080, Primary: false},
		{ID: "A-monitor", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: false},
	}
	result := dedupeByGeometry(input)
	if len(result) != 2 {
		t.Fatalf("expected 2 monitors, got %d", len(result))
	}
	if result[0].ID != "A-monitor" {
		t.Fatalf("expected A-monitor first (sorted by X), got %s", result[0].ID)
	}
}

func TestParseXRandrOutputSecondPartNotConnected(t *testing.T) {
	output := "DP-0 connected primary 1920x1080+0+0\nSomeDevice disconnected 1920x1080+1920+0\n"

	monitors, err := parseXRandrOutput(output)
	if err != nil {
		t.Fatalf("parseXRandrOutput returned error: %v", err)
	}

	if len(monitors) != 1 {
		t.Fatalf("expected 1 monitor, got %d", len(monitors))
	}
}

func TestSetXRandrRunner(t *testing.T) {
	orig := xrandrRunner
	defer func() { xrandrRunner = orig }()

	mock := &mockXRandr{output: []byte("")}
	SetXRandrRunner(mock)
	if xrandrRunner != mock {
		t.Fatal("SetXRandrRunner did not set the runner")
	}
}

func TestGetMonitorsMultipleLogs(t *testing.T) {
	orig := xrandrRunner
	defer func() { xrandrRunner = orig }()

	xrandrRunner = &mockXRandr{
		output: []byte("DP-0 connected primary 1920x1080+0+0\nDP-1 connected 2560x1080+1920+0\n"),
	}

	monitors, err := GetMonitors()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(monitors) != 2 {
		t.Fatalf("expected 2 monitors, got %d", len(monitors))
	}
}

func TestGetMonitorsFromXRandrEmptyOutput(t *testing.T) {
	orig := xrandrRunner
	defer func() { xrandrRunner = orig }()

	xrandrRunner = &mockXRandr{
		output: []byte(""),
	}

	monitors, err := GetMonitors()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(monitors) != 1 {
		t.Fatalf("expected 1 default monitor, got %d", len(monitors))
	}
}

func TestDedupeByGeometrySortByY(t *testing.T) {
	input := []display.MonitorInfo{
		{ID: "first", X: 0, Y: 100, Width: 1920, Height: 1080, Primary: false},
		{ID: "second", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: false},
	}
	result := dedupeByGeometry(input)
	if len(result) != 2 {
		t.Fatalf("expected 2 monitors, got %d", len(result))
	}
	if result[0].ID != "second" {
		t.Fatalf("expected second first (sorted by Y), got %s", result[0].ID)
	}
}

func TestDedupeByGeometryReplacesWithHigherRank(t *testing.T) {
	input := []display.MonitorInfo{
		{ID: "non-primary", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: false},
		{ID: "primary", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: true},
	}
	result := dedupeByGeometry(input)
	if len(result) != 1 {
		t.Fatalf("expected 1 monitor, got %d", len(result))
	}
	if result[0].ID != "primary" {
		t.Fatalf("expected primary to win, got %s", result[0].ID)
	}
}

func TestRealXRandrOutput(t *testing.T) {
	runner := &realXRandr{}
	_, err := runner.Output()
	if err != nil {
		t.Logf("realXRandr.Output failed (expected if no xrandr): %v", err)
	}
}

func TestDedupeByGeometryPrimaryAlreadySet(t *testing.T) {
	input := []display.MonitorInfo{
		{ID: "first", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: true},
		{ID: "second", X: 100, Y: 0, Width: 1920, Height: 1080, Primary: false},
		{ID: "third", X: 200, Y: 0, Width: 1920, Height: 1080, Primary: false},
	}
	result := dedupeByGeometry(input)
	if len(result) != 3 {
		t.Fatalf("expected 3 monitors, got %d", len(result))
	}
	if !result[0].Primary {
		t.Fatal("expected first to remain primary")
	}
}

func TestGetMonitorsFromXRandrLogPath(t *testing.T) {
	orig := xrandrRunner
	defer func() { xrandrRunner = orig }()

	xrandrRunner = &mockXRandr{
		output: []byte("DP-0 connected primary 1920x1080+0+0\nDP-1 connected 1920x1080+1920+0\n"),
	}

	_, err := getMonitorsFromXRandr()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDedupeByGeometryNoPrimaryAfterSort(t *testing.T) {
	input := []display.MonitorInfo{
		{ID: "a", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: false},
		{ID: "b", X: 100, Y: 0, Width: 1920, Height: 1080, Primary: false},
	}
	result := dedupeByGeometry(input)
	if len(result) != 2 {
		t.Fatalf("expected 2 monitors, got %d", len(result))
	}
	if !result[0].Primary {
		t.Fatal("expected first to become primary after dedupe")
	}
}

func TestDedupeByGeometryReplacesWithHigherRankOnly(t *testing.T) {
	input := []display.MonitorInfo{
		{ID: "first", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: false},
		{ID: "second", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: false},
		{ID: "third", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: true},
	}
	result := dedupeByGeometry(input)
	if len(result) != 1 {
		t.Fatalf("expected 1 monitor, got %d", len(result))
	}
	if !result[0].Primary {
		t.Fatal("expected primary to win")
	}
}

func TestDedupemapIteration(t *testing.T) {
	input := []display.MonitorInfo{
		{ID: "a", X: 0, Y: 0, Width: 1024, Height: 768, Primary: false},
		{ID: "b", X: 0, Y: 0, Width: 1024, Height: 768, Primary: false},
		{ID: "c", X: 0, Y: 0, Width: 1024, Height: 768, Primary: false},
	}
	result := dedupeByGeometry(input)
	if len(result) != 1 {
		t.Fatalf("expected 1 monitor, got %d", len(result))
	}
}

func TestGetMonitorsFromXRandrWithThreeMonitors(t *testing.T) {
	orig := xrandrRunner
	defer func() { xrandrRunner = orig }()

	xrandrRunner = &mockXRandr{
		output: []byte("DP-0 connected primary 1920x1080+0+0\nDP-1 connected 1920x1080+1920+0\nDP-2 connected 1920x1080+3840+0\n"),
	}

	monitors, err := GetMonitors()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(monitors) != 3 {
		t.Fatalf("expected 3 monitors, got %d", len(monitors))
	}
}

func TestGetMonitorsFromXRandrParseError(t *testing.T) {
	orig := xrandrRunner
	defer func() { xrandrRunner = orig }()

	xrandrRunner = &mockXRandr{
		output: []byte("PARSE_ERROR\nDP-0 connected 1920x1080+0+0\n"),
	}

	_, err := GetMonitors()
	if err == nil {
		t.Fatal("expected error from parseXRandrOutput")
	}
}

func TestDedupelowerrankNotReplaced(t *testing.T) {
	input := []display.MonitorInfo{
		{ID: "higher", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: true},
		{ID: "lower", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: false},
	}
	result := dedupeByGeometry(input)
	if len(result) != 1 {
		t.Fatalf("expected 1 monitor, got %d", len(result))
	}
	if result[0].ID != "higher" {
		t.Fatalf("expected higher rank to stay, got %s", result[0].ID)
	}
}

func TestDedupMapExistsLowerRank(t *testing.T) {
	input := []display.MonitorInfo{
		{ID: "first", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: true},
		{ID: "second", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: false},
	}
	result := dedupeByGeometry(input)
	if len(result) != 1 {
		t.Fatalf("expected 1 monitor, got %d", len(result))
	}
	if result[0].ID != "first" {
		t.Fatalf("expected first (primary/higher) to win, got %s", result[0].ID)
	}
}

func TestDedupMapTwoMonitorsSameGeomBothNonPrimary(t *testing.T) {
	input := []display.MonitorInfo{
		{ID: "a", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: false},
		{ID: "b", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: false},
	}
	result := dedupeByGeometry(input)
	if len(result) != 1 {
		t.Fatalf("expected 1 monitor after dedupe, got %d", len(result))
	}
	if !result[0].Primary {
		t.Fatal("expected primary to be set on remaining monitor")
	}
}

func TestDedupSortIdTiebreaker(t *testing.T) {
	input := []display.MonitorInfo{
		{ID: "z-monitor", X: 10, Y: 0, Width: 1920, Height: 1080, Primary: false},
		{ID: "a-monitor", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: false},
	}
	result := dedupeByGeometry(input)
	if len(result) != 2 {
		t.Fatalf("expected 2 monitors, got %d", len(result))
	}
	if result[0].ID != "a-monitor" {
		t.Fatalf("expected a-monitor first (sorted by X), got %s", result[0].ID)
	}
}

func TestDedupSortAllConditions(t *testing.T) {
	input := []display.MonitorInfo{
		{ID: "b", X: 5, Y: 5, Width: 800, Height: 600, Primary: false},
		{ID: "a", X: 5, Y: 5, Width: 800, Height: 600, Primary: false},
	}
	result := dedupeByGeometry(input)
	if len(result) != 1 {
		t.Fatalf("expected 1 monitor, got %d", len(result))
	}
	if result[0].ID != "b" {
		t.Fatalf("expected b (first map iteration), got %s", result[0].ID)
	}
}

func TestDedupWithThreeDifferentGeomNoPrimary(t *testing.T) {
	input := []display.MonitorInfo{
		{ID: "c", X: 20, Y: 0, Width: 800, Height: 600, Primary: false},
		{ID: "b", X: 10, Y: 0, Width: 1024, Height: 768, Primary: false},
		{ID: "a", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: false},
	}
	result := dedupeByGeometry(input)
	if len(result) != 3 {
		t.Fatalf("expected 3 monitors, got %d", len(result))
	}
	if !result[0].Primary {
		t.Fatal("expected first to be set as primary")
	}
}

func TestDedupMapDoesNotExist(t *testing.T) {
	input := []display.MonitorInfo{
		{ID: "a", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: false},
	}
	result := dedupeByGeometry(input)
	if len(result) != 1 {
		t.Fatalf("expected 1 monitor, got %d", len(result))
	}
}

func TestDedupEarlyReturnZeroMonitors(t *testing.T) {
	result := dedupeByGeometry(nil)
	if result != nil {
		t.Fatal("expected nil return for nil input")
	}
}

func TestDedupNewKeyAdded(t *testing.T) {
	input := []display.MonitorInfo{
		{ID: "first", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: false},
		{ID: "second", X: 100, Y: 0, Width: 1920, Height: 1080, Primary: false},
	}
	result := dedupeByGeometry(input)
	if len(result) != 2 {
		t.Fatalf("expected 2 monitors, got %d", len(result))
	}
}

func TestDedupTwoMonitorsTwoKeysBothExist(t *testing.T) {
	input := []display.MonitorInfo{
		{ID: "a", X: 0, Y: 0, Width: 1920, Height: 1080, Primary: false},
		{ID: "b", X: 0, Y: 0, Width: 800, Height: 600, Primary: false},
		{ID: "c", X: 100, Y: 0, Width: 1920, Height: 1080, Primary: false},
		{ID: "d", X: 100, Y: 0, Width: 800, Height: 600, Primary: false},
	}
	result := dedupeByGeometry(input)
	if len(result) != 4 {
		t.Fatalf("expected 4 monitors, got %d", len(result))
	}
}
