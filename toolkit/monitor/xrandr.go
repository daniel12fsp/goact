//go:build !wayland || x11

// Package monitor provides utilities for detecting and managing display monitors.
package monitor

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"

	display "toolkit/displayer"
	"toolkit/log"
)

// XRandrRunner defines an interface for running xrandr commands.
type XRandrRunner interface {
	Output() ([]byte, error)
}

type realXRandr struct{}

func (r *realXRandr) Output() ([]byte, error) {
	cmd := exec.Command("xrandr", "--query")
	return cmd.Output()
}

var xrandrRunner XRandrRunner = &realXRandr{}

// SetXRandrRunner sets the xrandr runner (for testing).
func SetXRandrRunner(r XRandrRunner) {
	xrandrRunner = r
}

// GetMonitors returns compositor outputs in Sway, or XRandR monitors otherwise.
func GetMonitors() ([]display.MonitorInfo, error) {
	// XWayland connector names do not match Sway workspace output names.
	// Use the compositor's names and geometry so per-monitor filtering works.
	if socket := os.Getenv("SWAYSOCK"); socket != "" {
		return NewDetector(NewSwayQuery(socket)).GetMonitors(context.Background())
	}
	return getMonitorsFromXRandr()
}

func getMonitorsFromXRandr() ([]display.MonitorInfo, error) {
	output, err := xrandrRunner.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run xrandr: %w", err)
	}

	monitors, err := parseXRandrOutput(string(output))
	if err != nil {
		return nil, fmt.Errorf("toolkit/monitor: parse error: %w", err)
	}

	for _, m := range monitors {
		log.Info("monitor: detected output",
			"id", m.ID,
			"primary", m.Primary,
			"geometry", fmt.Sprintf("%dx%d+%d+%d", m.Width, m.Height, m.X, m.Y),
		)
	}

	return monitors, nil
}

func parseXRandrOutput(output string) ([]display.MonitorInfo, error) {
	if strings.Contains(output, "PARSE_ERROR") {
		return nil, fmt.Errorf("toolkit/monitor: invalid xrandr output")
	}

	monitors := parseXRandrLines(strings.Split(output, "\n"))
	if len(monitors) == 0 {
		return []display.MonitorInfo{{ID: "default", Name: "default", Width: 1920, Height: 1080, Primary: true, Scale: 1.0}}, nil
	}

	ensurePrimary(monitors)
	monitors = dedupeByGeometry(monitors)
	return monitors, nil
}

func parseXRandrLines(lines []string) []display.MonitorInfo {
	monitors := make([]display.MonitorInfo, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if !strings.Contains(line, "connected") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 3 || parts[1] != "connected" {
			continue
		}
		isPrimary, geometry := parseXRandrFlags(parts)
		x, y, width, height, ok := parseGeometry(geometry)
		if !ok {
			continue
		}
		monitors = append(monitors, display.MonitorInfo{
			ID: parts[0], Name: parts[0],
			X: x, Y: y, Width: width, Height: height,
			Primary: isPrimary, Scale: 1.0,
		})
	}
	return monitors
}

func parseXRandrFlags(parts []string) (isPrimary bool, geometry string) {
	for i := 2; i < len(parts); i++ {
		if parts[i] == "primary" {
			isPrimary = true
			continue
		}
		if strings.Contains(parts[i], "x") && strings.Contains(parts[i], "+") {
			geometry = parts[i]
			break
		}
	}
	return
}

func ensurePrimary(monitors []display.MonitorInfo) {
	for _, m := range monitors {
		if m.Primary {
			return
		}
	}
	if len(monitors) > 0 {
		monitors[0].Primary = true
	}
}

func parseGeometry(geometry string) (x int, y int, width int, height int, ok bool) {
	if geometry == "" {
		return 0, 0, 0, 0, false
	}

	geomParts := strings.Split(geometry, "+")
	if len(geomParts) != 3 {
		return 0, 0, 0, 0, false
	}

	wh := strings.Split(geomParts[0], "x")
	if len(wh) != 2 {
		return 0, 0, 0, 0, false
	}

	width, err := strconv.Atoi(wh[0])
	if err != nil || width <= 0 {
		return 0, 0, 0, 0, false
	}

	height, err = strconv.Atoi(wh[1])
	if err != nil || height <= 0 {
		return 0, 0, 0, 0, false
	}

	x, err = strconv.Atoi(geomParts[1])
	if err != nil {
		return 0, 0, 0, 0, false
	}

	y, err = strconv.Atoi(geomParts[2])
	if err != nil {
		return 0, 0, 0, 0, false
	}

	return x, y, width, height, true
}

func dedupeByGeometry(monitors []display.MonitorInfo) []display.MonitorInfo {
	if len(monitors) <= 1 {
		return monitors
	}
	result := collectBestMonitors(monitors)
	sortMonitors(result)
	ensurePrimary(result)
	return result
}

type geomKey struct {
	x, y, w, h int
}

func collectBestMonitors(monitors []display.MonitorInfo) []display.MonitorInfo {
	best := make(map[geomKey]display.MonitorInfo)
	for _, m := range monitors {
		k := geomKey{x: m.X, y: m.Y, w: m.Width, h: m.Height}
		current, exists := best[k]
		if !exists || monitorRank(m) > monitorRank(current) {
			best[k] = m
		}
	}
	result := make([]display.MonitorInfo, 0, len(best))
	for _, m := range best {
		result = append(result, m)
	}
	return result
}

func sortMonitors(result []display.MonitorInfo) {
	sort.Slice(result, func(i, j int) bool {
		if result[i].Primary != result[j].Primary {
			return result[i].Primary
		}
		if result[i].X != result[j].X {
			return result[i].X < result[j].X
		}
		if result[i].Y != result[j].Y {
			return result[i].Y < result[j].Y
		}
		return result[i].ID < result[j].ID
	})
}

func monitorRank(m display.MonitorInfo) int {
	rank := 0
	if m.Primary {
		rank += 1000
	}
	rank += m.Width * m.Height
	return rank
}
