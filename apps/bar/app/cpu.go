package app

import (
	"context"
	"fmt"
	"time"

	toolkitimage "toolkit/image"
	"toolkit/signal"
	"toolkit/ui"
)

var cpuErrStyle = ui.NewStyle(
	ui.Foreground(ui.RGB(255, 0, 0)),
)

// CPUSignals exposes CPU segment signals for testing.
type CPUSignals struct {
	Usage *signal.Signal[float64]
	Err   *signal.Signal[bool]
}

// CPUSegment renders CPU usage from signals and runs its own poll goroutine.
type CPUSegment struct {
	signals  CPUSignals
	svc      CPUService
	icon     *toolkitimage.Component
	interval time.Duration

	ctx    context.Context
	cancel context.CancelFunc
}

// DefaultCPUPollInterval is the default poll cadence.
const DefaultCPUPollInterval = 2 * time.Second

// NewCPUSegment creates a CPUSegment. Goroutine starts when Start is called.
func NewCPUSegment(svc CPUService, imgProvider toolkitimage.PixelProvider, pollInterval time.Duration) *CPUSegment {
	s := &CPUSegment{
		svc:      svc,
		icon:     toolkitimage.NewWithProvider(IconCPUSource, imgProvider),
		interval: pollInterval,
	}
	s.signals.Usage = signal.New("cpu.usage", 0.0)
	s.signals.Err = signal.New("cpu.err", false)
	return s
}

// Signals returns the test harness for signal access.
func (s *CPUSegment) Signals() CPUSignals { return s.signals }

// Icon returns the image component for test provider injection.
func (s *CPUSegment) Icon() *toolkitimage.Component { return s.icon }

// Usage returns the current usage value.
func (s *CPUSegment) Usage() float64 { return s.signals.Usage.Get() }

// HasErr returns whether there is a poll error.
func (s *CPUSegment) HasErr() bool { return s.signals.Err.Get() }

// Start begins the background CPU poll goroutine.
func (s *CPUSegment) Start(ctx context.Context) {
	s.ctx, s.cancel = context.WithCancel(ctx)
	go s.poll()
}

// Close stops the poll goroutine.
func (s *CPUSegment) Close() {
	if s.cancel != nil {
		s.cancel()
	}
}

// Render returns the CPU segment render tree.
func (s *CPUSegment) Render() *ui.Node {
	usage := s.signals.Usage.Get()
	hasErr := s.signals.Err.Get()

	var textNode *ui.Node
	if hasErr {
		textNode = ui.Text("ERR", ui.WithStyle(cpuErrStyle))
	} else {
		textNode = ui.Text(fmt.Sprintf("%d%%", int(usage)))
	}

	return ui.View([]any{s.icon.Render(nil), textNode})
}

func (s *CPUSegment) poll() {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			usage, err := s.svc.CPU()
			s.signals.Usage.Set(usage)
			s.signals.Err.Set(err != nil)
		}
	}
}
