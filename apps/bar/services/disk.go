package services

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// SysDisk provides disk usage via df.
type SysDisk struct{}

// NewSysDisk creates a disk service.
func NewSysDisk() *SysDisk { return &SysDisk{} }

func (s *SysDisk) Disk(mountPoint string) (float64, float64, int, error) {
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
