package services

import (
	"errors"
	"os"
	"strconv"
	"strings"
)

// SysRAM provides memory usage from /proc/meminfo.
type SysRAM struct{ read func() ([]byte, error) }

// NewSysRAM creates a RAM service reading from /proc/meminfo.
func NewSysRAM() *SysRAM {
	return &SysRAM{read: func() ([]byte, error) { return os.ReadFile("/proc/meminfo") }}
}

func (s *SysRAM) RAM() (float64, float64, int, error) {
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
