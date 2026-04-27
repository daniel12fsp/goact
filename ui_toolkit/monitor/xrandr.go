package monitor

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	display "ui_toolkit/displayer"
)

func GetMonitors() ([]display.MonitorInfo, error) {
	return getMonitorsFromXRandr()
}

func getMonitorsFromXRandr() ([]display.MonitorInfo, error) {
	cmd := exec.Command("xrandr", "--query")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run xrandr: %w", err)
	}

	return parseXRandrOutput(string(output))
}

func parseXRandrOutput(output string) ([]display.MonitorInfo, error) {
	lines := strings.Split(output, "\n")
	var monitors []display.MonitorInfo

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

		x, y, width, height := 0, 0, 1920, 1080
		if geometry != "" {
			geomParts := strings.Split(geometry, "+")
			if len(geomParts) == 3 {
				wh := strings.Split(geomParts[0], "x")
				if len(wh) == 2 {
					if w, err := strconv.Atoi(wh[0]); err == nil {
						width = w
					}
					if h, err := strconv.Atoi(wh[1]); err == nil {
						height = h
					}
					if xVal, err := strconv.Atoi(geomParts[1]); err == nil {
						x = xVal
					}
					if yVal, err := strconv.Atoi(geomParts[2]); err == nil {
						y = yVal
					}
				}
			}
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

	return monitors, nil
}
