package services

import (
	"os"
	"strconv"
	"strings"
	"time"

	"toolkit/core"
)

type batteryResult struct {
	capacity int
	status   string
}

// SysBattery provides battery state from /sys/class/power_supply. The read
// function is injectable so logic can be tested without /sys; production wires
// readBattery against the discovered battery path.
type SysBattery struct {
	batteryPath string
	read        func() (batteryResult, error)
	memo        *core.Memo[batteryResult]
}

// NewSysBattery discovers the first battery under /sys/class/power_supply
// and creates a memo with 15s TTL.
func NewSysBattery() *SysBattery {
	s := &SysBattery{batteryPath: findBatteryPath()}
	s.read = s.readBatteryFiles
	if s.batteryPath != "" {
		s.memo = core.NewMemo(func() (batteryResult, error) { return s.read() }, 15*time.Second)
	}
	return s
}

// readBatteryFiles reads capacity and status for the discovered battery path.
func (s *SysBattery) readBatteryFiles() (batteryResult, error) {
	capRaw, err := os.ReadFile(s.batteryPath + "/capacity")
	if err != nil {
		return batteryResult{}, err
	}
	capacity, err := strconv.Atoi(strings.TrimSpace(string(capRaw)))
	if err != nil {
		return batteryResult{}, err
	}
	statusRaw, err := os.ReadFile(s.batteryPath + "/status")
	if err != nil {
		return batteryResult{}, err
	}
	status := strings.TrimSpace(string(statusRaw))
	return batteryResult{capacity: capacity, status: status}, nil
}

func findBatteryPath() string {
	entries, err := os.ReadDir("/sys/class/power_supply")
	if err != nil {
		return ""
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "BAT") && e.IsDir() {
			return "/sys/class/power_supply/" + e.Name()
		}
	}
	for _, e := range entries {
		typeData, err := os.ReadFile("/sys/class/power_supply/" + e.Name() + "/type")
		if err == nil && strings.TrimSpace(string(typeData)) == "Battery" {
			return "/sys/class/power_supply/" + e.Name()
		}
	}
	return ""
}

func (s *SysBattery) Battery() (int, string, error) {
	if s.memo == nil {
		return 0, "", nil
	}
	r, err := s.memo.Get()
	if err != nil {
		return 0, "", err
	}
	return r.capacity, r.status, nil
}
