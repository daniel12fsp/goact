package services

import (
	"os"
	"strconv"
	"strings"
)

// SysBattery provides battery state from /sys/class/power_supply.
type SysBattery struct {
	batteryPath string
}

// NewSysBattery discovers the first battery under /sys/class/power_supply.
func NewSysBattery() *SysBattery {
	entries, err := os.ReadDir("/sys/class/power_supply")
	if err != nil {
		return &SysBattery{batteryPath: ""}
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "BAT") && e.IsDir() {
			return &SysBattery{batteryPath: "/sys/class/power_supply/" + e.Name()}
		}
	}
	for _, e := range entries {
		s := &SysBattery{batteryPath: "/sys/class/power_supply/" + e.Name()}
		if s.hasBatteryType() {
			return s
		}
	}
	return &SysBattery{batteryPath: ""}
}

func (s *SysBattery) Battery() (int, string, error) {
	if s.batteryPath == "" {
		return 0, "", nil
	}
	capRaw, err := os.ReadFile(s.batteryPath + "/capacity")
	if err != nil {
		return 0, "", err
	}
	capacity, err := strconv.Atoi(strings.TrimSpace(string(capRaw)))
	if err != nil {
		return 0, "", err
	}

	statusRaw, err := os.ReadFile(s.batteryPath + "/status")
	if err != nil {
		return 0, "", err
	}
	status := strings.TrimSpace(string(statusRaw))
	return capacity, status, nil
}

func (s *SysBattery) hasBatteryType() bool {
	typeData, err := os.ReadFile(s.batteryPath + "/type")
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(typeData)) == "Battery"
}
