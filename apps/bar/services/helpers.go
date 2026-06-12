// Package services provides platform-specific service implementations for bar.
package services

import (
	"fmt"
	"math"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// commandRunner executes external commands.
type commandRunner func(name string, args ...string) ([]byte, error)

func runCommand(name string, args ...string) ([]byte, error) {
	return exec.Command(name, args...).CombinedOutput()
}

func clampPercent(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

var percentRE = regexp.MustCompile(`(\d+(?:\.\d+)?)%`)

func parseWPCTLVolume(out []byte) (float64, bool, error) {
	text := strings.TrimSpace(string(out))
	fields := strings.Fields(text)
	for i, f := range fields {
		if strings.TrimSuffix(f, ":") == "Volume" && i+1 < len(fields) {
			v, err := strconv.ParseFloat(fields[i+1], 64)
			if err != nil {
				return 0, false, err
			}
			return clampPercent(v * 100), strings.Contains(text, "[MUTED]"), nil
		}
	}
	return 0, false, fmt.Errorf("wpctl volume: cannot parse %q", text)
}

func parsePactlVolume(out []byte) (float64, error) {
	match := percentRE.FindSubmatch(out)
	if len(match) != 2 {
		return 0, fmt.Errorf("pactl volume: cannot parse %q", strings.TrimSpace(string(out)))
	}
	v, err := strconv.ParseFloat(string(match[1]), 64)
	if err != nil {
		return 0, err
	}
	return clampPercent(v), nil
}

func parsePactlMute(out []byte) (bool, error) {
	text := strings.ToLower(strings.TrimSpace(string(out)))
	switch {
	case strings.Contains(text, "yes"):
		return true, nil
	case strings.Contains(text, "no"):
		return false, nil
	default:
		return false, fmt.Errorf("pactl mute: cannot parse %q", text)
	}
}
