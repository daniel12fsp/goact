package services

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	barapp "toolkit/apps/bar/app/services"
	"toolkit/core"
)

// fakeRunner routes commands by "name args[0]" to canned output or error.
type fakeRunner struct {
	out map[string]string
	err map[string]error
	cwd map[string]bool // tracks which commands ran
}

func (f *fakeRunner) run(name string, args ...string) ([]byte, error) {
	key := name
	if len(args) > 0 {
		key = name + " " + args[0]
	}
	if f.cwd == nil {
		f.cwd = make(map[string]bool)
	}
	f.cwd[key] = true
	if e, ok := f.err[key]; ok {
		return nil, e
	}
	if out, ok := f.out[key]; ok {
		return []byte(out), nil
	}
	return nil, errors.New("fakeRunner: unexpected " + key)
}

// --- pulseService read ---

func TestPulseRead_NilService(t *testing.T) {
	t.Parallel()
	var p *pulseService
	if _, _, err := p.read(); err == nil {
		t.Fatal("nil service read = nil error, want error")
	}
}

func TestPulseRead_NilRunnerErrors(t *testing.T) {
	t.Parallel()
	p := newPulseService("volume", "@DEFAULT_AUDIO_SINK@", "@DEFAULT_SINK@", "sink")
	p.run = nil
	p.memo = nil
	if _, _, err := p.read(); err == nil {
		t.Fatal("read with nil runner = nil error, want error")
	}
}

func TestPulseRead_WpctlSuccess(t *testing.T) {
	t.Parallel()
	s := NewSysVolume()
	f := &fakeRunner{out: map[string]string{
		"wpctl get-volume": "Volume: 0.65\n",
	}}
	s.run = f.run
	s.memo = nil
	level, muted, err := s.Volume()
	if err != nil {
		t.Fatalf("Volume: %v", err)
	}
	if level != 65 || muted {
		t.Errorf("Volume = (%v, %v), want (65, false)", level, muted)
	}
}

// --- pulseService toggle ---

func TestPulseToggle_WpctlSuccess(t *testing.T) {
	t.Parallel()
	s := NewSysVolume()
	f := &fakeRunner{out: map[string]string{"wpctl set-mute": ""}}
	s.run = f.run
	s.ToggleMute()
	if !f.cwd["wpctl set-mute"] {
		t.Fatal("wpctl set-mute not called")
	}
}

func TestPulseToggle_FallbackToPactl(t *testing.T) {
	t.Parallel()
	s := NewSysVolume()
	f := &fakeRunner{
		err: map[string]error{"wpctl set-mute": errors.New("no wpctl")},
		out: map[string]string{"pactl set-sink-mute": ""},
	}
	s.run = f.run
	s.ToggleMute()
	if !f.cwd["pactl set-sink-mute"] {
		t.Fatal("pactl fallback not used")
	}
}

func TestPulseToggle_NilNoOp(t *testing.T) {
	t.Parallel()
	var p *pulseService
	p.toggle() // must not panic
	p = newPulseService("volume", "@SINK@", "@SINK@", "sink")
	p.run = nil
	p.toggle() // must not panic
}

// --- pulseService adjust ---

func TestPulseAdjust_PositiveDeltaUsesWpctl(t *testing.T) {
	t.Parallel()
	s := NewSysVolume()
	f := &fakeRunner{out: map[string]string{"wpctl set-volume": ""}}
	s.run = f.run
	s.AdjustVolume(5)
	if !f.cwd["wpctl set-volume"] {
		t.Fatal("wpctl set-volume not called for positive delta")
	}
}

func TestPulseAdjust_NegativeDeltaFallsBackToPactl(t *testing.T) {
	t.Parallel()
	s := NewSysVolume()
	f := &fakeRunner{
		err: map[string]error{"wpctl set-volume": errors.New("no wpctl")},
		out: map[string]string{"pactl set-sink-volume": ""},
	}
	s.run = f.run
	s.AdjustVolume(-5)
	if !f.cwd["pactl set-sink-volume"] {
		t.Fatal("pactl set-sink-volume fallback not used for negative delta")
	}
}

func TestPulseAdjust_ZeroDeltaNoOp(t *testing.T) {
	t.Parallel()
	s := NewSysVolume()
	called := false
	s.run = func(name string, args ...string) ([]byte, error) {
		called = true
		return nil, nil
	}
	s.AdjustVolume(0)
	if called {
		t.Fatal("adjust(0) ran a command, want no-op")
	}
}

// --- pulseService launchMixer ---

func TestPulseLaunchMixer(t *testing.T) {
	t.Parallel()
	s := NewSysVolume()
	f := &fakeRunner{out: map[string]string{"pavucontrol": ""}}
	s.run = f.run
	s.LaunchMixer()
	if !f.cwd["pavucontrol"] {
		t.Fatal("pavucontrol not launched")
	}
}

func TestPulseLaunchMixer_NilNoOp(t *testing.T) {
	t.Parallel()
	var p *pulseService
	p.launchMixer() // must not panic
}

// SysMic control methods delegate to the shared pulse logic.
func TestSysMic_ToggleAdjustAndLaunch(t *testing.T) {
	t.Parallel()
	s := NewSysMic()
	f := &fakeRunner{
		out: map[string]string{
			"wpctl set-mute":          "",
			"pactl set-source-volume": "",
			"pavucontrol":             "",
		},
		err: map[string]error{"wpctl set-volume": errors.New("no wpctl")},
	}
	s.run = f.run

	s.ToggleMic()
	if !f.cwd["wpctl set-mute"] {
		t.Fatal("wpctl set-mute not called for mic toggle")
	}

	s.AdjustMic(-3)
	if !f.cwd["pactl set-source-volume"] {
		t.Fatal("pactl source fallback not used")
	}

	s.LaunchMixer()
	if !f.cwd["pavucontrol"] {
		t.Fatal("pavucontrol not launched for mic")
	}
}

// invalidate is a no-op on a nil or memo-less service.
func TestPulseInvalidate_NilNoOp(t *testing.T) {
	t.Parallel()
	var p *pulseService
	p.invalidate() // must not panic
}

// --- SysWM ---

func TestSysWM_NewConstructsRunner(t *testing.T) {
	t.Parallel()
	s := NewSysWM()
	if s == nil || s.run == nil {
		t.Fatal("NewSysWM returned unusable service")
	}
}

func TestSysWM_GetWorkspaces_ParsesJSON(t *testing.T) {
	t.Parallel()
	s := NewSysWM()
	s.run = (&fakeRunner{out: map[string]string{
		"i3-msg -t": `[{"num":1,"name":"1","focused":true,"urgent":false,"output":"eDP-1"},{"num":2,"name":"2","focused":false,"urgent":true,"output":"eDP-1"}]`,
	}}).run
	ws, err := s.GetWorkspaces()
	if err != nil {
		t.Fatalf("GetWorkspaces: %v", err)
	}
	if len(ws) != 2 {
		t.Fatalf("workspaces = %d, want 2", len(ws))
	}
	if !ws[0].Focused || ws[0].ID != "1" {
		t.Errorf("first workspace = %+v", ws[0])
	}
	if !ws[1].Urgent {
		t.Errorf("second workspace not urgent: %+v", ws[1])
	}
}

func TestSysWM_GetWorkspaces_RunError(t *testing.T) {
	t.Parallel()
	s := NewSysWM()
	s.run = (&fakeRunner{err: map[string]error{"i3-msg -t": errors.New("i3 missing")}}).run
	if _, err := s.GetWorkspaces(); err == nil {
		t.Fatal("GetWorkspaces with run error = nil, want error")
	}
}

func TestSysWM_GetWorkspaces_BadJSON(t *testing.T) {
	t.Parallel()
	s := NewSysWM()
	s.run = (&fakeRunner{out: map[string]string{"i3-msg -t": "not-json"}}).run
	if _, err := s.GetWorkspaces(); err == nil {
		t.Fatal("GetWorkspaces with bad JSON = nil, want error")
	}
}

func TestSysWM_SwitchWorkspace(t *testing.T) {
	t.Parallel()
	s := NewSysWM()
	f := &fakeRunner{out: map[string]string{"i3-msg workspace": ""}}
	s.run = f.run
	if err := s.SwitchWorkspace("3"); err != nil {
		t.Fatalf("SwitchWorkspace: %v", err)
	}
	if !f.cwd["i3-msg workspace"] {
		t.Fatal("i3-msg workspace not called")
	}
}

func TestSysWM_SwitchWorkspace_Error(t *testing.T) {
	t.Parallel()
	s := NewSysWM()
	s.run = (&fakeRunner{err: map[string]error{"i3-msg workspace": errors.New("boom")}}).run
	if err := s.SwitchWorkspace("3"); err == nil {
		t.Fatal("SwitchWorkspace with run error = nil, want error")
	}
}

// Detect returns a boolean without panicking (i3-msg presence is env-dependent).
func TestSysWM_DetectReturnsBool(t *testing.T) {
	t.Parallel()
	_ = NewSysWM().Detect()
}

// --- notifications ---

// Count on a service without a client returns zero counts without error.
func TestSysNotification_Count_NilClient(t *testing.T) {
	t.Parallel()
	var s *SysNotification
	if total, crit, err := s.Count(); total != 0 || crit != 0 || err != nil {
		t.Fatalf("nil Count = (%d,%d,%v), want (0,0,nil)", total, crit, err)
	}
	s = &SysNotification{}
	if total, crit, err := s.Count(); total != 0 || crit != 0 || err != nil {
		t.Fatalf("empty Count = (%d,%d,%v), want (0,0,nil)", total, crit, err)
	}
}

// projectRoot resolves to the repository root regardless of working directory.
func TestProjectRoot(t *testing.T) {
	t.Parallel()
	root, err := projectRoot()
	if err != nil {
		t.Fatalf("projectRoot: %v", err)
	}
	if !strings.HasSuffix(root, "ui_toolkit_v1") {
		t.Errorf("projectRoot = %q, want path ending in ui_toolkit_v1", root)
	}
}

// NewSysNotification constructs a service wired to the default daemon socket.
func TestNewSysNotification(t *testing.T) {
	t.Parallel()
	s := NewSysNotification()
	if s == nil || s.client == nil {
		t.Fatal("NewSysNotification returned a service without a client")
	}
}

// --- RAM ---

// SysRAM reads through its injected reader, caching via the memo.
func TestSysRAM_ReadsViaInjectedReader(t *testing.T) {
	t.Parallel()
	s := NewSysRAM()
	s.read = func() (ramResult, error) {
		return ramResult{usedGB: 7.2, totalGB: 15.6, pct: 46}, nil
	}
	used, total, pct, err := s.RAM()
	if err != nil {
		t.Fatalf("RAM: %v", err)
	}
	if used != 7.2 || total != 15.6 || pct != 46 {
		t.Errorf("RAM = (%v, %v, %v), want (7.2, 15.6, 46)", used, total, pct)
	}
}

// Reader errors propagate through the memo to the caller.
func TestSysRAM_PropagatesReaderError(t *testing.T) {
	t.Parallel()
	s := NewSysRAM()
	s.read = func() (ramResult, error) { return ramResult{}, errors.New("no meminfo") }
	if _, _, _, err := s.RAM(); err == nil {
		t.Fatal("RAM = nil error, want error")
	}
}

// --- Disk ---

// SysDisk parses df output from its injected runner.
func TestSysDisk_ReadsViaInjectedRunner(t *testing.T) {
	t.Parallel()
	s := NewSysDisk()
	s.run = (&fakeRunner{out: map[string]string{
		"df -B1": "Filesystem     1B-blocks      Used Available Use% Mounted on\n/dev/sda1     536870912000 128849018880 408021893120  25% /\n",
	}}).run
	used, total, pct, err := s.Disk("/")
	if err != nil {
		t.Fatalf("Disk: %v", err)
	}
	if used != 120.0 || total != 500.0 || pct != 24 {
		t.Errorf("Disk = (%v, %v, %v), want (120, 500, 24)", used, total, pct)
	}
}

// Runner errors propagate as a wrapped df failure.
func TestSysDisk_PropagatesRunnerError(t *testing.T) {
	t.Parallel()
	s := NewSysDisk()
	s.run = (&fakeRunner{err: map[string]error{"df -B1": errors.New("no df")}}).run
	if _, _, _, err := s.Disk("/"); err == nil {
		t.Fatal("Disk = nil error, want error")
	}
}

// --- Battery ---

// A service with no battery discovered returns zero state without error.
func TestSysBattery_NilMemoReturnsZero(t *testing.T) {
	t.Parallel()
	s := &SysBattery{} // no path, no memo
	cap, status, err := s.Battery()
	if cap != 0 || status != "" || err != nil {
		t.Fatalf("Battery = (%d, %q, %v), want (0, \"\", nil)", cap, status, err)
	}
}

// readBatteryFiles parses capacity and status files at the discovered path.
func TestSysBattery_ReadBatteryFiles_ParsesCapacityAndStatus(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeFile(t, dir+"/capacity", "85")
	writeFile(t, dir+"/status", "Discharging")
	s := &SysBattery{batteryPath: dir}
	res, err := s.readBatteryFiles()
	if err != nil {
		t.Fatalf("readBatteryFiles: %v", err)
	}
	if res.capacity != 85 || res.status != "Discharging" {
		t.Errorf("readBatteryFiles = (%d, %q), want (85, Discharging)", res.capacity, res.status)
	}
}

// A missing capacity file surfaces a read error.
func TestSysBattery_ReadBatteryFiles_MissingFileErrors(t *testing.T) {
	t.Parallel()
	s := &SysBattery{batteryPath: t.TempDir()}
	if _, err := s.readBatteryFiles(); err == nil {
		t.Fatal("readBatteryFiles missing capacity = nil error, want error")
	}
}

// SysBattery reads through its injected reader via the memo.
func TestSysBattery_ReadsViaInjectedReader(t *testing.T) {
	t.Parallel()
	s := NewSysBattery()
	s.read = func() (batteryResult, error) {
		return batteryResult{capacity: 42, status: "Charging"}, nil
	}
	s.memo = core.NewMemo(s.read, 15*time.Second)
	cap, status, err := s.Battery()
	if err != nil {
		t.Fatalf("Battery: %v", err)
	}
	if cap != 42 || status != "Charging" {
		t.Errorf("Battery = (%d, %q), want (42, Charging)", cap, status)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// runCommand executes a real command and returns its combined output.
func TestRunCommand_Echo(t *testing.T) {
	t.Parallel()
	out, err := runCommand("echo", "hello")
	if err != nil {
		t.Fatalf("runCommand echo: %v", err)
	}
	if strings.TrimSpace(string(out)) != "hello" {
		t.Errorf("runCommand echo = %q, want hello", out)
	}
}

// runCommand surfaces non-zero exit output as an error.
func TestRunCommand_MissingExecutable(t *testing.T) {
	t.Parallel()
	if _, err := runCommand("no-such-binary-xyzzy"); err == nil {
		t.Fatal("runCommand missing binary = nil error, want error")
	}
}

// --- parser error paths ---

func TestParseWPCTLVolume_NoVolumeField(t *testing.T) {
	t.Parallel()
	if _, _, err := parseWPCTLVolume([]byte("no volume here")); err == nil {
		t.Fatal("parseWPCTLVolume = nil error for malformed input, want error")
	}
}

func TestParsePactlVolume_NoPercent(t *testing.T) {
	t.Parallel()
	if _, err := parsePactlVolume([]byte("nothing useful")); err == nil {
		t.Fatal("parsePactlVolume = nil error for missing percent, want error")
	}
}

func TestParsePactlMute_Garbage(t *testing.T) {
	t.Parallel()
	if _, err := parsePactlMute([]byte("maybe")); err == nil {
		t.Fatal("parsePactlMute = nil error for garbage, want error")
	}
}

func TestParseDisk_TooFewLines(t *testing.T) {
	t.Parallel()
	if _, _, _, err := parseDisk([]byte("header only")); err == nil {
		t.Fatal("parseDisk = nil error for header-only output, want error")
	}
}

func TestParseDisk_TooFewFields(t *testing.T) {
	t.Parallel()
	if _, _, _, err := parseDisk([]byte("Filesystem Size\n/dev/sda1\n")); err == nil {
		t.Fatal("parseDisk = nil error for too few fields, want error")
	}
}

// --- constructors ---

// NewSysCPU wires the default reader and is usable through CPU().
func TestSysCPU_NewAndRead(t *testing.T) {
	t.Parallel()
	s := NewSysCPU()
	if s == nil {
		t.Fatal("NewSysCPU returned nil")
	}
	s.read = func() (cpuSample, error) { return cpuSample{idle: 900, total: 1000}, nil }
	if _, err := s.CPU(); err != nil {
		t.Fatalf("CPU: %v", err)
	}
}

// NewDBusNotifier constructs a notifier without connecting to the bus.
func TestNewDBusNotifier(t *testing.T) {
	t.Parallel()
	if NewDBusNotifier() == nil {
		t.Fatal("NewDBusNotifier returned nil")
	}
}

// silence unused import guard if barapp only appears in type assertions.
var _ barapp.WorkspaceInfo
