package main

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

type cpuSample struct {
	idle  uint64
	total uint64
}

type sysCPUService struct {
	mu       sync.Mutex
	read     func() (cpuSample, error)
	prev     cpuSample
	havePrev bool
}

func newSysCPUService() *sysCPUService {
	return &sysCPUService{read: readProcStat}
}

func (s *sysCPUService) CPU() (float64, error) {
	if s == nil || s.read == nil {
		return 0, errors.New("cpu: no stat reader")
	}
	cur, err := s.read()
	if err != nil {
		return 0, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	usage := cpuUsage(cpuSample{}, cur)
	if s.havePrev {
		usage = cpuUsage(s.prev, cur)
	}
	s.prev = cur
	s.havePrev = true
	return usage, nil
}

func readProcStat() (cpuSample, error) {
	data, err := os.ReadFile("/proc/stat")
	if err != nil {
		return cpuSample{}, err
	}
	return parseCPUStat(data)
}

func parseCPUStat(data []byte) (cpuSample, error) {
	line, _, ok := bytes.Cut(data, []byte("\n"))
	if !ok {
		line = data
	}
	fields := strings.Fields(string(line))
	if len(fields) < 5 || fields[0] != "cpu" {
		return cpuSample{}, errors.New("cpu stat: missing aggregate cpu line")
	}

	vals := make([]uint64, len(fields)-1)
	for i, f := range fields[1:] {
		v, err := strconv.ParseUint(f, 10, 64)
		if err != nil {
			return cpuSample{}, fmt.Errorf("cpu stat: parse field %d: %w", i+1, err)
		}
		vals[i] = v
	}

	var total uint64
	for _, v := range vals {
		total += v
	}
	idle := vals[3]
	if len(vals) > 4 {
		idle += vals[4]
	}
	if total == 0 {
		return cpuSample{}, errors.New("cpu stat: zero total ticks")
	}
	return cpuSample{idle: idle, total: total}, nil
}

func cpuUsage(prev, cur cpuSample) float64 {
	total := cur.total
	idle := cur.idle
	if prev.total > 0 && cur.total >= prev.total && cur.idle >= prev.idle {
		total = cur.total - prev.total
		idle = cur.idle - prev.idle
	}
	if total == 0 {
		return 0
	}
	busy := total - idle
	return clampPercent(float64(busy) * 100 / float64(total))
}

type commandRunner func(name string, args ...string) ([]byte, error)

type sysVolumeService struct {
	run commandRunner
}

func newSysVolumeService() *sysVolumeService {
	return &sysVolumeService{run: runCommand}
}

func runCommand(name string, args ...string) ([]byte, error) {
	return exec.Command(name, args...).CombinedOutput()
}

func (s *sysVolumeService) Volume() (float64, bool, error) {
	if s == nil || s.run == nil {
		return 0, false, errors.New("volume: no command runner")
	}

	out, err := s.run("wpctl", "get-volume", "@DEFAULT_AUDIO_SINK@")
	if err == nil {
		level, muted, parseErr := parseWPCTLVolume(out)
		if parseErr == nil {
			return level, muted, nil
		}
		err = parseErr
	}
	wpctlErr := err

	volOut, volErr := s.run("pactl", "get-sink-volume", "@DEFAULT_SINK@")
	muteOut, muteErr := s.run("pactl", "get-sink-mute", "@DEFAULT_SINK@")
	if volErr == nil && muteErr == nil {
		level, parseVolErr := parsePactlVolume(volOut)
		muted, parseMuteErr := parsePactlMute(muteOut)
		if parseVolErr == nil && parseMuteErr == nil {
			return level, muted, nil
		}
		return 0, false, errors.Join(parseVolErr, parseMuteErr)
	}

	return 0, false, fmt.Errorf("volume: wpctl failed: %w; pactl volume failed: %w; pactl mute failed: %w", wpctlErr, volErr, muteErr)
}

func (s *sysVolumeService) ToggleMute() {
	if s == nil || s.run == nil {
		return
	}
	if _, err := s.run("wpctl", "set-mute", "@DEFAULT_AUDIO_SINK@", "toggle"); err == nil {
		return
	}
	if _, err := s.run("pactl", "set-sink-mute", "@DEFAULT_SINK@", "toggle"); err != nil {
		return
	}
}

func (s *sysVolumeService) AdjustVolume(delta float64) {
	if s == nil || s.run == nil || delta == 0 {
		return
	}
	amount := fmt.Sprintf("%.0f%%", math.Abs(delta))
	wpctlAmount := amount + "+"
	pactlAmount := "+" + amount
	if delta < 0 {
		wpctlAmount = amount + "-"
		pactlAmount = "-" + amount
	}
	if _, err := s.run("wpctl", "set-volume", "@DEFAULT_AUDIO_SINK@", wpctlAmount); err == nil {
		return
	}
	if _, err := s.run("pactl", "set-sink-volume", "@DEFAULT_SINK@", pactlAmount); err != nil {
		return
	}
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

func clampPercent(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}
