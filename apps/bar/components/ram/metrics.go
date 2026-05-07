package ram

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"toolkit/log"
)

// memFile abstracts the os.File operations needed by readMemInfoImpl,
// allowing injection of mocks/spies for testing close-error paths.
type memFile interface {
	io.ReadCloser
}

// I/O functions injectable for testing.
var (
	readMemInfoFn  = readMemInfoImpl
	meminfoPath    = "/proc/meminfo"
	meminfoOpenFn  = defaultMeminfoOpen
)

func defaultMeminfoOpen() (memFile, error) {
	return os.Open(meminfoPath)
}

func readMemInfo() (total, free, available uint64, err error) {
	return readMemInfoFn()
}

func readMemInfoImpl() (total, free, available uint64, err error) {
	file, err := meminfoOpenFn()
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
		value, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			continue
		}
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
