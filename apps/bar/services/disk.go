package services

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"toolkit/core"
)

// SysDisk provides disk usage via df. The run function is injectable so logic
// can be tested without shelling out; production wires runCommand.
type SysDisk struct {
	run  commandRunner
	memo *core.Memo[diskResult]
}

type diskResult struct {
	usedGB  float64
	totalGB float64
	pct     int
}

// NewSysDisk creates a disk service with a 15s memo TTL.
func NewSysDisk() *SysDisk {
	s := &SysDisk{run: runCommand}
	s.memo = core.NewMemo(func() (diskResult, error) {
		out, err := s.run("df", "-B1", "/")
		if err != nil {
			return diskResult{}, fmt.Errorf("disk: df failed: %w", err)
		}
		usedGB, totalGB, pct, err := parseDisk(out)
		return diskResult{usedGB: usedGB, totalGB: totalGB, pct: pct}, err
	}, 15*time.Second)
	return s
}

func (s *SysDisk) Disk(mountPoint string) (float64, float64, int, error) {
	r, err := s.memo.Get()
	if err != nil {
		return 0, 0, 0, err
	}
	return r.usedGB, r.totalGB, r.pct, nil
}

func parseDisk(out []byte) (float64, float64, int, error) {
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) < 2 {
		return 0, 0, 0, fmt.Errorf("disk: unexpected df output: %q", strings.TrimSpace(string(out)))
	}
	fields := strings.Fields(lines[1])
	if len(fields) < 4 {
		return 0, 0, 0, fmt.Errorf("disk: cannot parse df output")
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
