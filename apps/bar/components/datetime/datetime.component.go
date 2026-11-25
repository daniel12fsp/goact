package datetime

import (
	"context"
	"sync"
	"time"

	module "bar/components"
	"bar/components/shared"
	uicomponent "toolkit/ui/components"
)

// Module renders the current date/time in the bar.
type Module struct {
	source         Clock
	format         string
	mu             sync.RWMutex
	updateInterval time.Duration
	padding        [4]int
	segment        shared.SegmentConfig
	poller         shared.Poller
}

// Option is a functional option for configuring a Module.
type Option func(*Module)

// WithSource supplies the live data source for this component.
// A nil source preserves the default system implementation.
func WithSource(source Clock) Option {
	return func(m *Module) { m.source = source }
}

// WithConfig returns an Option that applies the given component configuration
// to a Module.
func WithConfig(cfg componentConfig) Option {
	return func(m *Module) {
		m.applyConfig(cfg)
	}
}

// New creates a new Module with the given options.
func New(opts ...Option) module.Component {
	defaults := defaultConfig()
	m := &Module{format: defaults.Format, padding: defaults.Padding, segment: defaults.Segment, updateInterval: defaults.UpdateInterval}
	for _, opt := range opts {
		if opt != nil {
			opt(m)
		}
	}
	return m
}

// Configure applies a component configuration to the Module.
func (m *Module) Configure(cfg interface{}) error {
	datetimeCfg, ok := cfg.(componentConfig)
	if !ok {
		return nil
	}
	m.applyConfig(datetimeCfg)
	return nil
}

func (m *Module) applyConfig(datetimeCfg componentConfig) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if datetimeCfg.Format != "" {
		m.format = datetimeCfg.Format
	}
	if datetimeCfg.UpdateInterval > 0 {
		m.updateInterval = datetimeCfg.UpdateInterval
	}

	m.padding = datetimeCfg.Padding
	m.segment = datetimeCfg.Segment
}

// Render produces the datetime render tree.
func (m *Module) Render(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	format := m.format
	padding := m.padding
	segment := m.segment
	m.mu.RUnlock()

	now := m.now()

	fg := shared.DefaultForeground(segment, shared.MustColorFromHex("#ffffffff"))

	return &module.RenderTree{
		Root: &module.Node{
			Popup:        calendarPopup(now),
			PopupContent: func(offset int) *module.Node { return calendarView(now, offset) },
			Interactive:  true,
			EventPayload: "datetime:calendar",
			Type:         module.NodeContainer,
			Style:        shared.SegmentContainerStyle(padding, segment),
			Children: []*module.Node{
				{
					Type: module.NodeText,
					Text: now.Format(format),
					Style: module.Style{
						Color:    fg,
						FontSize: 14,
					},
				},
			},
		},
	}, nil
}

// Start begins periodic date/time updates.
func (m *Module) Start(ctx context.Context, host module.Host) error {
	m.mu.RLock()
	interval := m.updateInterval
	m.mu.RUnlock()
	m.poller.Start(ctx)
	m.poller.Trigger(ctx, interval, time.Second, nil, nil)
	_ = host
	return nil
}

// Stop halts date/time updates.
func (m *Module) Stop() error {
	m.poller.Stop()
	return nil
}

// SetFormat updates the time format string (Go time layout).
func (m *Module) SetFormat(format string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.format = format
}

// HandleEvent processes UI events for the Module. Currently a no-op.
func (m *Module) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}

// Def is the component definition for the datetime module, used for
// auto-registration.
type Def struct{}

// ComponentName returns the name of the datetime component.
func (Def) ComponentName() string { return "datetime" }

// NewComponent creates a new Module instance.
func (Def) NewComponent() uicomponent.RuntimeComponent { return New() }

// Datetime is the singleton component definition for auto-registration.
var Datetime Def

func (m *Module) now() time.Time {
	if m.source != nil {
		return m.source.Now()
	}
	return time.Now()
}
