package sysutil

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

var (
	ErrNoBattery      = errors.New("no battery found")
	ErrNoAudioBackend = errors.New("no audio backend available")
)

var prevCPUStats cpuStats

type cpuStats struct {
	idle  uint64
	total uint64
}

func GetDiskUsage(mount string) (used, total uint64, err error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(mount, &stat); err != nil {
		return 0, 0, fmt.Errorf("failed to get disk stats for %s: %w", mount, err)
	}
	total = stat.Blocks * uint64(stat.Bsize)
	free := stat.Bavail * uint64(stat.Bsize)
	used = total - free
	return used, total, nil
}

func GetMemInfo() (total, free, available uint64, err error) {
	file, err := os.Open("/proc/meminfo")
	if err != nil {
		return 0, 0, 0, fmt.Errorf("failed to open /proc/meminfo: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		value, _ := strconv.ParseUint(fields[1], 10, 64)
		value *= 1024

		switch fields[0] {
		case "MemTotal:":
			total = value
		case "MemFree:":
			free = value
		case "MemAvailable:":
			available = value
		}
	}

	if err := scanner.Err(); err != nil {
		return 0, 0, 0, fmt.Errorf("failed to read meminfo: %w", err)
	}

	return total, free, available, nil
}

func GetCPUUsage() (float64, error) {
	file, err := os.Open("/proc/stat")
	if err != nil {
		return 0, fmt.Errorf("failed to open /proc/stat: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		return 0, errors.New("failed to read cpu line")
	}

	line := scanner.Text()
	fields := strings.Fields(line)
	if len(fields) < 5 {
		return 0, errors.New("invalid cpu stat format")
	}

	var idle, total uint64
	for i := 1; i < len(fields) && i <= 8; i++ {
		val, _ := strconv.ParseUint(fields[i], 10, 64)
		total += val
		if i == 4 {
			idle = val
		}
	}

	if prevCPUStats.total == 0 {
		prevCPUStats = cpuStats{idle: idle, total: total}
		return 0, nil
	}

	deltaIdle := idle - prevCPUStats.idle
	deltaTotal := total - prevCPUStats.total

	prevCPUStats = cpuStats{idle: idle, total: total}

	if deltaTotal == 0 {
		return 0, nil
	}

	usage := float64(deltaTotal-deltaIdle) / float64(deltaTotal) * 100
	return usage, nil
}

func GetBatteryInfo() (capacity int, status string, err error) {
	batteryPath := "/sys/class/power_supply"
	entries, err := os.ReadDir(batteryPath)
	if err != nil {
		return 0, "", fmt.Errorf("failed to read power_supply: %w", err)
	}

	var batteryDir string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "BAT") {
			batteryDir = filepath.Join(batteryPath, entry.Name())
			break
		}
	}

	if batteryDir == "" {
		for _, entry := range entries {
			entryPath := filepath.Join(batteryPath, entry.Name())
			typeData, err := os.ReadFile(filepath.Join(entryPath, "type"))
			if err != nil {
				continue
			}
			if strings.TrimSpace(string(typeData)) == "Battery" {
				batteryDir = entryPath
				break
			}
		}
	}

	if batteryDir == "" {
		return 0, "", ErrNoBattery
	}

	capacityData, err := os.ReadFile(filepath.Join(batteryDir, "capacity"))
	if err != nil {
		return 0, "", fmt.Errorf("failed to read capacity: %w", err)
	}
	capacity, err = strconv.Atoi(strings.TrimSpace(string(capacityData)))
	if err != nil {
		return 0, "", fmt.Errorf("failed to parse capacity: %w", err)
	}

	statusData, err := os.ReadFile(filepath.Join(batteryDir, "status"))
	if err != nil {
		return 0, "", fmt.Errorf("failed to read status: %w", err)
	}
	status = strings.TrimSpace(string(statusData))

	return capacity, status, nil
}

func GetAudioVolume() (volume int, muted bool, err error) {
	backend := DetectAudioBackend()
	if backend == "" {
		return 0, false, ErrNoAudioBackend
	}

	switch backend {
	case "pipewire", "pulseaudio":
		return getPulseAudioVolume()
	case "alsa":
		return getALSAPulseVolume()
	default:
		return 0, false, ErrNoAudioBackend
	}
}

func GetMicLevel() (volume int, muted bool, err error) {
	backend := DetectAudioBackend()
	if backend == "" {
		return 0, false, ErrNoAudioBackend
	}

	switch backend {
	case "pipewire", "pulseaudio":
		return getPulseAudioMicLevel()
	case "alsa":
		return getALSAMicLevel()
	default:
		return 0, false, ErrNoAudioBackend
	}
}

func DetectAudioBackend() string {
	if hasCommand("pactl") {
		if err := exec.Command("pactl", "info").Run(); err == nil {
			if hasCommand("pw-cli") {
				if err := exec.Command("pw-cli", "info", "0").Run(); err == nil {
					return "pipewire"
				}
			}
			return "pulseaudio"
		}
	}

	if hasCommand("amixer") {
		if err := exec.Command("amixer", "scontrols").Run(); err == nil {
			return "alsa"
		}
	}

	return ""
}

func hasCommand(cmd string) bool {
	_, err := exec.LookPath(cmd)
	return err == nil
}

func getPulseAudioVolume() (volume int, muted bool, err error) {
	cmd := exec.Command("pactl", "get-sink-volume", "@DEFAULT_SINK@")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return 0, false, fmt.Errorf("failed to get volume: %w", err)
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "Volume:") {
			fields := strings.Fields(line)
			for i, field := range fields {
				if strings.HasSuffix(field, "%") && i > 0 {
					pct := strings.TrimSuffix(field, "%")
					vol, _ := strconv.Atoi(pct)
					return vol, false, nil
				}
			}
		}
	}

	cmd = exec.Command("pactl", "get-sink-mute", "@DEFAULT_SINK@")
	output, err = cmd.CombinedOutput()
	if err == nil {
		muted = strings.Contains(string(output), "yes")
	}

	return 0, muted, nil
}

func getPulseAudioMicLevel() (volume int, muted bool, err error) {
	cmd := exec.Command("pactl", "get-source-volume", "@DEFAULT_SOURCE@")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return 0, false, fmt.Errorf("failed to get mic level: %w", err)
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "Volume:") {
			fields := strings.Fields(line)
			for i, field := range fields {
				if strings.HasSuffix(field, "%") && i > 0 {
					pct := strings.TrimSuffix(field, "%")
					vol, _ := strconv.Atoi(pct)
					return vol, false, nil
				}
			}
		}
	}

	cmd = exec.Command("pactl", "get-source-mute", "@DEFAULT_SOURCE@")
	output, err = cmd.CombinedOutput()
	if err == nil {
		muted = strings.Contains(string(output), "yes")
	}

	return 0, muted, nil
}

func getALSAPulseVolume() (volume int, muted bool, err error) {
	cmd := exec.Command("amixer", "get", "Master")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return 0, false, fmt.Errorf("failed to get volume: %w", err)
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "Playback") {
			if strings.Contains(line, "[off]") {
				return 0, true, nil
			}
			idx := strings.Index(line, "[")
			if idx != -1 {
				line = line[idx+1:]
				idx = strings.Index(line, "%")
				if idx != -1 {
					volStr := line[:idx]
					vol, _ := strconv.Atoi(volStr)
					return vol, false, nil
				}
			}
		}
	}

	return 0, false, nil
}

func getALSAMicLevel() (volume int, muted bool, err error) {
	cmd := exec.Command("amixer", "get", "Capture")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return 0, false, fmt.Errorf("failed to get mic level: %w", err)
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "Capture") {
			if strings.Contains(line, "[off]") {
				return 0, true, nil
			}
			idx := strings.Index(line, "[")
			if idx != -1 {
				line = line[idx+1:]
				idx = strings.Index(line, "%")
				if idx != -1 {
					volStr := line[:idx]
					vol, _ := strconv.Atoi(volStr)
					return vol, false, nil
				}
			}
		}
	}

	return 0, false, nil
}
