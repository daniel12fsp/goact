package ram

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"my_bar/internal/log"
)

func readMemInfo() (total, free, available uint64, err error) {
	file, err := os.Open("/proc/meminfo")
	if err != nil {
		return 0, 0, 0, fmt.Errorf("failed to open /proc/meminfo: %w", err)
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			log.Debug("ram: close /proc/meminfo failed", "error", closeErr)
		}
	}()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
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
