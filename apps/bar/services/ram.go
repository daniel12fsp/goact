package services

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"

	"toolkit/core"
)

type ramResult struct {
	usedGB  float64
	totalGB float64
	pct     int
}

// SysRAM provides memory usage from /proc/meminfo. The read function is
// injectable so logic can be tested without /proc; production wires readMeminfo.
type SysRAM struct {
	read func() (ramResult, error)
	memo *core.Memo[ramResult]
}

// NewSysRAM creates a RAM service reading from /proc/meminfo with a 15s memo TTL.
func NewSysRAM() *SysRAM {
	s := &SysRAM{read: readMeminfo}
	s.memo = core.NewMemo(func() (ramResult, error) { return s.read() }, 15*time.Second)
	return s
}

// readMeminfo reads and parses /proc/meminfo into a RAM sample.
func readMeminfo() (ramResult, error) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return ramResult{}, err
	}
	usedGB, totalGB, pct, err := parseMeminfo(data)
	return ramResult{usedGB: usedGB, totalGB: totalGB, pct: pct}, err
}

func (s *SysRAM) RAM() (float64, float64, int, error) {
	r, err := s.memo.Get()
	if err != nil {
		return 0, 0, 0, err
	}
	return r.usedGB, r.totalGB, r.pct, nil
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
