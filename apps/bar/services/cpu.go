package services

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
)

type cpuSample struct {
	idle  uint64
	total uint64
}

// SysCPU provides CPU utilisation from /proc/stat.
type SysCPU struct {
	mu       sync.Mutex
	read     func() (cpuSample, error)
	prev     cpuSample
	havePrev bool
}

// NewSysCPU creates a CPU service reading from /proc/stat.
func NewSysCPU() *SysCPU {
	return &SysCPU{read: readProcStat}
}

func (s *SysCPU) CPU() (float64, error) {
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
