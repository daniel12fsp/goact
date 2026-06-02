package bar

import (
	"time"
)

// FakeCPUService implements CPUService with programmable return values.
//
// Use SetCPU to configure the next poll result. Use SetError to force
// a poll failure. Both are driven by a manual clock for deterministic tests.
type FakeCPUService struct {
	usage   float64
	pollErr error
	results []cpuResult
	cursor  int
}

type cpuResult struct {
	usage float64
	err   error
}

// NewFakeCPUService returns a CPUService that always reports 0 with no error.
func NewFakeCPUService() *FakeCPUService {
	return &FakeCPUService{}
}

// SetCPU sets the CPU percentage returned by the next call to CPU().
func (f *FakeCPUService) SetCPU(usage float64) { f.usage = usage }

// SetError sets the error returned by the next call to CPU().
func (f *FakeCPUService) SetError(err error) { f.pollErr = err }

// PushCPU pushes a sequence of (usage, error) results for CPU() to return
// in order. After the sequence is exhausted, SetCPU / SetError values are used.
func (f *FakeCPUService) PushCPU(usage float64, err error) {
	f.results = append(f.results, cpuResult{usage: usage, err: err})
}

// CPU returns the configured usage and error, cycling through any pushed
// results first.
func (f *FakeCPUService) CPU() (float64, error) {
	if f.cursor < len(f.results) {
		r := f.results[f.cursor]
		f.cursor++
		return r.usage, r.err
	}
	return f.usage, f.pollErr
}

// Reset clears all programmed state.
func (f *FakeCPUService) Reset() {
	f.usage = 0
	f.pollErr = nil
	f.results = nil
	f.cursor = 0
}

// FakeVolumeService implements VolumeService with programmable return values.
//
// Use SetVolume/SetMuted/SetError to configure the next poll result.
// Use PushVolume for a sequence of results.
type FakeVolumeService struct {
	level   float64
	muted   bool
	err     error
	results []volResult
	cursor  int
}

type volResult struct {
	level float64
	muted bool
	err   error
}

// NewFakeVolumeService returns a VolumeService that reports 0% volume,
// unmuted, with no error.
func NewFakeVolumeService() *FakeVolumeService {
	return &FakeVolumeService{}
}

// SetVolume sets the volume level returned by the next call to Volume().
func (f *FakeVolumeService) SetVolume(level float64) { f.level = level }

// SetMuted sets the mute state returned by the next call to Volume().
func (f *FakeVolumeService) SetMuted(muted bool) { f.muted = muted }

// SetError sets the error returned by the next call to Volume().
func (f *FakeVolumeService) SetError(err error) { f.err = err }

// PushVolume pushes a sequence of (level, muted, error) results.
func (f *FakeVolumeService) PushVolume(level float64, muted bool, err error) {
	f.results = append(f.results, volResult{level: level, muted: muted, err: err})
}

// Volume returns the configured level, muted state, and error.
func (f *FakeVolumeService) Volume() (float64, bool, error) {
	if f.cursor < len(f.results) {
		r := f.results[f.cursor]
		f.cursor++
		return r.level, r.muted, r.err
	}
	return f.level, f.muted, f.err
}

// Reset clears all programmed state.
func (f *FakeVolumeService) Reset() {
	f.level = 0
	f.muted = false
	f.err = nil
	f.results = nil
	f.cursor = 0
}

// FakeClockService implements ClockService using a configurable time source
// and layout.
type FakeClockService struct {
	clock  interface{ Now() time.Time }
	layout string
}

// NewFakeClockService returns a ClockService driven by the given clock and
// formatted with the given layout (defaults to time.Kitchen when empty).
func NewFakeClockService(clock interface{ Now() time.Time }, layout string) *FakeClockService {
	if layout == "" {
		layout = time.Kitchen
	}
	return &FakeClockService{clock: clock, layout: layout}
}

// Now returns the current time formatted according to the configured layout.
func (f *FakeClockService) Now() string {
	return f.clock.Now().Format(f.layout)
}
