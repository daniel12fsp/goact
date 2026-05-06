package battery

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

var errNoBattery = errors.New("no battery found")

// I/O functions injectable for testing.
var (
	readBatteryInfoFn = readBatteryInfoImpl
	osReadDirFn      = os.ReadDir
	osReadFileFn     = os.ReadFile
)

func readBatteryInfo() (capacity int, status string, err error) {
	return readBatteryInfoFn()
}

func readBatteryInfoImpl() (capacity int, status string, err error) {
	batteryPath := "/sys/class/power_supply"
	entries, err := osReadDirFn(batteryPath)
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
			typeData, err := osReadFileFn(filepath.Join(entryPath, "type"))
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
		return 0, "", errNoBattery
	}

	capacityData, err := osReadFileFn(filepath.Join(batteryDir, "capacity"))
	if err != nil {
		return 0, "", fmt.Errorf("failed to read capacity: %w", err)
	}
	capacity, err = strconv.Atoi(strings.TrimSpace(string(capacityData)))
	if err != nil {
		return 0, "", fmt.Errorf("failed to parse capacity: %w", err)
	}

	statusData, err := osReadFileFn(filepath.Join(batteryDir, "status"))
	if err != nil {
		return 0, "", fmt.Errorf("failed to read status: %w", err)
	}

	return capacity, strings.TrimSpace(string(statusData)), nil
}
