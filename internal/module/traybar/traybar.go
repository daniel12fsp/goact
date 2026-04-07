package traybar

import (
	"context"
	"sync"

	"my_bar/internal/display/tray"
	"my_bar/internal/log"
	"my_bar/internal/module"
	"my_bar/internal/registry"
)

func init() {
	registry.Register("traybar", New)
}

type TraybarModule struct {
	host     module.ModuleHost
	trayHost tray.Host
	iconSize int
	spacing  int
	mu       sync.RWMutex
	stopChan chan struct{}
}

func New() module.Module {
	return &TraybarModule{
		iconSize: tray.DefaultIconSize,
		spacing:  tray.DefaultSpacing,
		stopChan: make(chan struct{}),
	}
}

func (m *TraybarModule) Name() string {
	return "traybar"
}

func (m *TraybarModule) Capabilities() []module.Capability {
	return []module.Capability{module.CapIPC}
}

func (m *TraybarModule) Output(ctx context.Context) (*module.RenderTree, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	defer func() {
		if r := recover(); r != nil {
			log.Error("traybar: panic in Output", "panic", r)
		}
	}()

	if m.trayHost == nil {
		log.Debug("traybar: no tray host available")
		return m.errorOutput("No Tray")
	}

	if !m.trayHost.IsOwning() {
		log.Debug("traybar: tray not owning selection")
		return m.errorOutput("Tray Busy")
	}

	icons := m.trayHost.GetIcons()
	if len(icons) == 0 {
		log.Debug("traybar: no icons to display")
		return m.emptyOutput()
	}

	log.Debug("traybar: rendering output", "icon_count", len(icons))

	children := make([]*module.Node, 0, len(icons))
	for range icons {
		children = append(children, &module.Node{
			Type: module.NodeIcon,
			Style: module.Style{
				Margin: [4]int{0, m.spacing, 0, m.spacing},
			},
		})
	}

	return &module.RenderTree{
		Root: &module.Node{
			Type:     module.NodeContainer,
			Children: children,
		},
	}, nil
}

func (m *TraybarModule) errorOutput(msg string) (*module.RenderTree, error) {
	defer func() {
		if r := recover(); r != nil {
			log.Error("traybar: panic in errorOutput", "panic", r)
		}
	}()

	return &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Children: []*module.Node{
				{
					Type: module.NodeIcon,
					Text: "!",
					Style: module.Style{
						Color: &module.Color{R: 255, G: 100, B: 100, A: 255},
					},
				},
				{
					Type: module.NodeText,
					Text: msg,
					Style: module.Style{
						Color:   &module.Color{R: 255, G: 100, B: 100, A: 255},
						Padding: [4]int{0, 4, 0, 4},
					},
				},
			},
		},
	}, nil
}

func (m *TraybarModule) emptyOutput() (*module.RenderTree, error) {
	defer func() {
		if r := recover(); r != nil {
			log.Error("traybar: panic in emptyOutput", "panic", r)
		}
	}()

	return &module.RenderTree{
		Root: &module.Node{
			Type:     module.NodeContainer,
			Children: []*module.Node{},
		},
	}, nil
}

func (m *TraybarModule) Start(ctx context.Context, host module.ModuleHost) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	defer func() {
		if r := recover(); r != nil {
			log.Error("traybar: panic in Start", "panic", r)
		}
	}()

	log.Info("traybar: starting module")

	m.host = host

	th, err := tray.NewTrayHost(tray.TrayConfig{
		Screen:   0,
		IconSize: m.iconSize,
	})
	if err != nil {
		log.Error("traybar: failed to create tray host", "error", err)
		return nil
	}

	if err := th.AcquireSelection(); err != nil {
		log.Error("traybar: failed to acquire selection", "error", err)
		th.Close()
		return nil
	}

	m.trayHost = th

	go m.runEventLoop(ctx)

	log.Info("traybar: started successfully")
	return nil
}

func (m *TraybarModule) runEventLoop(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			log.Error("traybar: panic in event loop", "panic", r)
		}
	}()

	log.Debug("traybar: event loop started")

	eventChan := make(chan error, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Error("traybar: panic in ProcessEvents goroutine", "panic", r)
			}
		}()
		log.Debug("traybar: starting ProcessEvents")
		eventChan <- m.trayHost.ProcessEvents()
	}()

	for {
		select {
		case <-m.stopChan:
			log.Debug("traybar: event loop stopped via stopChan")
			return
		case <-ctx.Done():
			log.Debug("traybar: event loop stopped via context")
			return
		case err := <-eventChan:
			if err != nil {
				log.Error("traybar: ProcessEvents error", "error", err)
			}
			return
		}
	}
}

func (m *TraybarModule) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	defer func() {
		if r := recover(); r != nil {
			log.Error("traybar: panic in Stop", "panic", r)
		}
	}()

	log.Info("traybar: stopping module")

	close(m.stopChan)

	if m.trayHost != nil {
		err := m.trayHost.Close()
		if err != nil {
			log.Error("traybar: error closing tray host", "error", err)
			return err
		}
		m.trayHost = nil
		log.Info("traybar: tray host closed")
	}

	log.Info("traybar: module stopped")
	return nil
}

func (m *TraybarModule) SetIconSize(size int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	defer func() {
		if r := recover(); r != nil {
			log.Error("traybar: panic in SetIconSize", "panic", r)
		}
	}()

	log.Debug("traybar: setting icon size", "size", size)
	m.iconSize = size
}

func (m *TraybarModule) SetSpacing(spacing int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	defer func() {
		if r := recover(); r != nil {
			log.Error("traybar: panic in SetSpacing", "panic", r)
		}
	}()

	log.Debug("traybar: setting spacing", "spacing", spacing)
	m.spacing = spacing
}
