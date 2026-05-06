package cpu

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"

	"toolkit/log"
)

// I/O functions injectable for testing.
var (
	cpuStatPath   = "/proc/stat"
	cpuReadAllFn  func(string) (io.ReadCloser, error) = nil
)

func openCPUStat() (io.ReadCloser, error) {
	if cpuReadAllFn != nil {
		return cpuReadAllFn(cpuStatPath)
	}
	return os.Open(cpuStatPath)
}

type cpuStats struct {
	idle  uint64
	total uint64
}

type CPUTracker struct {
	mu      sync.Mutex
	prevCPU cpuStats
}

func (t *CPUTracker) readCPUUsage() (float64, error) {
	file, err := openCPUStat()
	if err != nil {
		return 0, fmt.Errorf("failed to open /proc/stat: %w", err)
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			log.Debug("cpu: close /proc/stat failed", "error", closeErr)
		}
	}()

	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		return 0, errors.New("failed to read cpu line")
	}

	fields := strings.Fields(scanner.Text())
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

	t.mu.Lock()
	defer t.mu.Unlock()

	if t.prevCPU.total == 0 {
		t.prevCPU = cpuStats{idle: idle, total: total}
		return 0, nil
	}

	deltaIdle := idle - t.prevCPU.idle
	deltaTotal := total - t.prevCPU.total
	t.prevCPU = cpuStats{idle: idle, total: total}

	if deltaTotal == 0 {
		return 0, nil
	}

	return float64(deltaTotal-deltaIdle) / float64(deltaTotal) * 100, nil
}
