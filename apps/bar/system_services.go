package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"

	barapp "toolkit/apps/bar/app"
)

// ── CPU ──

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

// ── Volume ──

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

func (s *sysVolumeService) LaunchMixer() {
	if s == nil || s.run == nil {
		return
	}
	// Fire-and-forget; pavucontrol may not be installed.
	if out, err := s.run("pavucontrol"); err != nil {
		_ = out
	}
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

// ── RAM ──

type sysRAMService struct{ read func() ([]byte, error) }

func newSysRAMService() *sysRAMService {
	return &sysRAMService{read: func() ([]byte, error) { return os.ReadFile("/proc/meminfo") }}
}

func (s *sysRAMService) RAM() (float64, float64, int, error) {
	data, err := s.read()
	if err != nil {
		return 0, 0, 0, err
	}
	return parseMeminfo(data)
}

func parseMeminfo(data []byte) (float64, float64, int, error) {
	var totalKB, availKB, freeKB, buffersKB, cachedKB uint64
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		v, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			continue
		}
		switch fields[0] {
		case "MemTotal:":
			totalKB = v
		case "MemAvailable:":
			availKB = v
		case "MemFree:":
			freeKB = v
		case "Buffers:":
			buffersKB = v
		case "Cached:":
			cachedKB = v
		}
	}
	if totalKB == 0 {
		return 0, 0, 0, errors.New("ram: MemTotal not found in /proc/meminfo")
	}
	if availKB == 0 {
		// MemAvailable not present (older kernels) — estimate.
		availKB = freeKB + buffersKB + cachedKB
	}
	totalGB := float64(totalKB) / (1024 * 1024)
	usedGB := float64(totalKB-availKB) / (1024 * 1024)
	if totalGB == 0 {
		return 0, 0, 0, nil
	}
	pct := int(float64(totalKB-availKB) * 100 / float64(totalKB))
	return usedGB, totalGB, pct, nil
}

// ── Disk ──

type sysDiskService struct{}

func newSysDiskService() *sysDiskService { return &sysDiskService{} }

func (s *sysDiskService) Disk(mountPoint string) (float64, float64, int, error) {
	// Use df -B1 to get byte-level stats.
	out, err := exec.Command("df", "-B1", mountPoint).CombinedOutput()
	if err != nil {
		return 0, 0, 0, fmt.Errorf("disk: df failed: %w", err)
	}
	return parseDisk(out, mountPoint)
}

func parseDisk(out []byte, mountPoint string) (float64, float64, int, error) {
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) < 2 {
		return 0, 0, 0, fmt.Errorf("disk: unexpected df output for %s: %q", mountPoint, strings.TrimSpace(string(out)))
	}
	// Second line has the stats.
	fields := strings.Fields(lines[1])
	if len(fields) < 4 {
		return 0, 0, 0, fmt.Errorf("disk: cannot parse df output for %s", mountPoint)
	}
	totalBytes, err := strconv.ParseUint(fields[1], 10, 64)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("disk: parse total bytes: %w", err)
	}
	usedBytes, err := strconv.ParseUint(fields[2], 10, 64)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("disk: parse used bytes: %w", err)
	}
	totalGB := float64(totalBytes) / (1024 * 1024 * 1024)
	usedGB := float64(usedBytes) / (1024 * 1024 * 1024)
	if totalBytes == 0 {
		return usedGB, 0, 0, nil
	}
	pct := int(usedBytes * 100 / totalBytes)
	return usedGB, totalGB, pct, nil
}

// ── Battery ──

type sysBatteryService struct {
	batteryPath string
}

func newSysBatteryService() *sysBatteryService {
	// Find first BAT* directory under /sys/class/power_supply.
	entries, err := os.ReadDir("/sys/class/power_supply")
	if err != nil {
		return &sysBatteryService{batteryPath: ""}
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "BAT") && e.IsDir() {
			return &sysBatteryService{batteryPath: "/sys/class/power_supply/" + e.Name()}
		}
	}
	// Fallback: check the type file of each entry for "Battery".
	// Some systems name battery entries without the BAT prefix
	// (e.g. AC0, USB0) but still expose a type file set to "Battery".
	for _, e := range entries {
		s := &sysBatteryService{batteryPath: "/sys/class/power_supply/" + e.Name()}
		if s.hasBatteryType() {
			return s
		}
	}
	return &sysBatteryService{batteryPath: ""}
}

func (s *sysBatteryService) Battery() (int, string, error) {
	if s.batteryPath == "" {
		return 0, "", nil // Unavailable — no battery hardware.
	}
	capRaw, err := os.ReadFile(s.batteryPath + "/capacity")
	if err != nil {
		return 0, "", err
	}
	capacity, err := strconv.Atoi(strings.TrimSpace(string(capRaw)))
	if err != nil {
		return 0, "", err
	}

	statusRaw, err := os.ReadFile(s.batteryPath + "/status")
	if err != nil {
		return 0, "", err
	}
	status := strings.TrimSpace(string(statusRaw))
	return capacity, status, nil
}

// hasBatteryType reads the type file for this power_supply entry
// to check whether it is a battery.
func (s *sysBatteryService) hasBatteryType() bool {
	typeData, err := os.ReadFile(s.batteryPath + "/type")
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(typeData)) == "Battery"
}

// ── Microphone ──

type sysMicService struct {
	run commandRunner
}

func newSysMicService() *sysMicService {
	return &sysMicService{run: runCommand}
}

func (s *sysMicService) Mic() (float64, bool, error) {
	if s == nil || s.run == nil {
		return 0, false, errors.New("mic: no command runner")
	}

	out, err := s.run("wpctl", "get-volume", "@DEFAULT_AUDIO_SOURCE@")
	if err == nil {
		level, muted, parseErr := parseWPCTLVolume(out)
		if parseErr == nil {
			return level, muted, nil
		}
		err = parseErr
	}

	volOut, volErr := s.run("pactl", "get-source-volume", "@DEFAULT_SOURCE@")
	muteOut, muteErr := s.run("pactl", "get-source-mute", "@DEFAULT_SOURCE@")
	if volErr == nil && muteErr == nil {
		level, parseVolErr := parsePactlVolume(volOut)
		muted, parseMuteErr := parsePactlMute(muteOut)
		if parseVolErr == nil && parseMuteErr == nil {
			return level, muted, nil
		}
		return 0, false, errors.Join(parseVolErr, parseMuteErr)
	}

	return 0, false, fmt.Errorf("mic: wpctl/source failed: %w", err)
}

func (s *sysMicService) LaunchMixer() {
	if s == nil || s.run == nil {
		return
	}
	// Fire-and-forget; pavucontrol may not be installed.
	if out, err := s.run("pavucontrol"); err != nil {
		_ = out
	}
}

func (s *sysMicService) ToggleMic() {
	if s == nil || s.run == nil {
		return
	}
	if _, err := s.run("wpctl", "set-mute", "@DEFAULT_AUDIO_SOURCE@", "toggle"); err == nil {
		return
	}
	if _, err := s.run("pactl", "set-source-mute", "@DEFAULT_SOURCE@", "toggle"); err != nil {
		return
	}
}

func (s *sysMicService) AdjustMic(delta float64) {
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
	if _, err := s.run("wpctl", "set-volume", "@DEFAULT_AUDIO_SOURCE@", wpctlAmount); err == nil {
		return
	}
	if _, err := s.run("pactl", "set-source-volume", "@DEFAULT_SOURCE@", pactlAmount); err != nil {
		return
	}
}

// ── WM (i3) ──

type sysWMService struct {
	run commandRunner
}

func newSysWMService() *sysWMService {
	return &sysWMService{run: runCommand}
}

func (s *sysWMService) Detect() bool {
	_, err := exec.LookPath("i3-msg")
	return err == nil
}

type i3Workspace struct {
	ID      int    `json:"id"`
	Num     int    `json:"num"`
	Name    string `json:"name"`
	Visible bool   `json:"visible"`
	Focused bool   `json:"focused"`
	Urgent  bool   `json:"urgent"`
	Output  string `json:"output"`
}

func (s *sysWMService) GetWorkspaces() ([]barapp.WorkspaceInfo, error) {
	out, err := s.run("i3-msg", "-t", "get_workspaces")
	if err != nil {
		return nil, fmt.Errorf("i3 get_workspaces: %w", err)
	}
	var raw []i3Workspace
	if err := json.Unmarshal(out, &raw); err != nil {
		return nil, fmt.Errorf("i3 get_workspaces parse: %w", err)
	}
	result := make([]barapp.WorkspaceInfo, len(raw))
	for i, w := range raw {
		id := w.Name
		if id == "" {
			id = strconv.Itoa(w.Num)
		}
		result[i] = barapp.WorkspaceInfo{
			ID:      id,
			Name:    w.Name,
			Focused: w.Focused,
			Urgent:  w.Urgent,
			Output:  w.Output,
		}
	}
	return result, nil
}

func (s *sysWMService) SwitchWorkspace(id string) error {
	_, err := s.run("i3-msg", "workspace", id)
	if err != nil {
		return fmt.Errorf("i3 switch workspace %q: %w", id, err)
	}
	return nil
}

// ── Helpers ──

func clampPercent(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}
