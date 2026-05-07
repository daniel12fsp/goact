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
	osReadDirFn       = os.ReadDir
	osReadFileFn      = os.ReadFile
)

func readBatteryInfo() (capacity int, status string, err error) {
	return readBatteryInfoFn()
}

func readBatteryInfoImpl() (capacity int, status string, err error) {
	batteryPath := "/sys/class/power_supply"
	batteryDir, err := findBatteryDir(batteryPath)
	if err != nil {
		return 0, "", err
	}

	capacity, err = readCapacityFile(batteryDir)
	if err != nil {
		return 0, "", err
	}

	status, err = readStatusFile(batteryDir)
	if err != nil {
		return 0, "", err
	}

	return capacity, status, nil
}

func findBatteryDir(batteryPath string) (string, error) {
	entries, err := osReadDirFn(batteryPath)
	if err != nil {
		return "", fmt.Errorf("failed to read power_supply: %w", err)
	}

	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "BAT") {
			return filepath.Join(batteryPath, entry.Name()), nil
		}
	}

	return findBatteryDirByType(batteryPath, entries)
}

func findBatteryDirByType(batteryPath string, entries []os.DirEntry) (string, error) {
	for _, entry := range entries {
		entryPath := filepath.Join(batteryPath, entry.Name())
		typeData, err := osReadFileFn(filepath.Join(entryPath, "type"))
		if err != nil {
			continue
		}
		if strings.TrimSpace(string(typeData)) == "Battery" {
			return entryPath, nil
		}
	}
	return "", errNoBattery
}

func readCapacityFile(batteryDir string) (int, error) {
	capacityData, err := osReadFileFn(filepath.Join(batteryDir, "capacity"))
	if err != nil {
		return 0, fmt.Errorf("failed to read capacity: %w", err)
	}
	capacity, err := strconv.Atoi(strings.TrimSpace(string(capacityData)))
	if err != nil {
		return 0, fmt.Errorf("failed to parse capacity: %w", err)
	}
	return capacity, nil
}

func readStatusFile(batteryDir string) (string, error) {
	statusData, err := osReadFileFn(filepath.Join(batteryDir, "status"))
	if err != nil {
		return "", fmt.Errorf("failed to read status: %w", err)
	}
	return strings.TrimSpace(string(statusData)), nil
}
