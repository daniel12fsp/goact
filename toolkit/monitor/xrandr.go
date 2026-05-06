// Package monitor provides utilities for detecting and managing display monitors.
package monitor

import (
	"fmt"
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

// GetMonitors returns the list of detected monitors.
func GetMonitors() ([]display.MonitorInfo, error) {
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

	lines := strings.Split(output, "\n")
	monitors := make([]display.MonitorInfo, 0, len(lines))

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if !strings.Contains(line, "connected") {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) < 3 {
			continue
		}

		name := parts[0]
		if parts[1] != "connected" {
			continue
		}

		isPrimary := false
		geometry := ""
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

		x, y, width, height, ok := parseGeometry(geometry)
		if !ok {
			continue
		}

		monitors = append(monitors, display.MonitorInfo{
			ID:      name,
			Name:    name,
			X:       x,
			Y:       y,
			Width:   width,
			Height:  height,
			Primary: isPrimary,
			Scale:   1.0,
		})
	}

	if len(monitors) == 0 {
		monitors = append(monitors, display.MonitorInfo{
			ID:      "default",
			Name:    "default",
			Width:   1920,
			Height:  1080,
			Primary: true,
		})
		return monitors, nil
	}

	primaryFound := false
	for _, m := range monitors {
		if m.Primary {
			primaryFound = true
			break
		}
	}
	if !primaryFound && len(monitors) > 0 {
		monitors[0].Primary = true
	}

	monitors = dedupeByGeometry(monitors)

	return monitors, nil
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

	type key struct {
		x int
		y int
		w int
		h int
	}

	best := make(map[key]display.MonitorInfo)
	for _, m := range monitors {
		k := key{x: m.X, y: m.Y, w: m.Width, h: m.Height}
		current, exists := best[k]
		if !exists || monitorRank(m) > monitorRank(current) {
			best[k] = m
		}
	}

	result := make([]display.MonitorInfo, 0, len(best))
	for _, m := range best {
		result = append(result, m)
	}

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

	primaryFound := false
	for _, m := range result {
		if m.Primary {
			primaryFound = true
			break
		}
	}
	if !primaryFound {
		result[0].Primary = true
	}

	return result
}

func monitorRank(m display.MonitorInfo) int {
	rank := 0
	if m.Primary {
		rank += 1000
	}
	rank += m.Width * m.Height
	return rank
}
