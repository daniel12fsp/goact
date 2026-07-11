//go:build !nox11

package services

import (
	"sync"

	xgb "github.com/BurntSushi/xgb"
	"github.com/BurntSushi/xgb/randr"
	"github.com/BurntSushi/xgb/xproto"

	appservices "toolkit/apps/bar/app/services"
)

// x11MonitorService queries connected displays via RandR and delivers
// change notifications through the OnChange channel.
type x11MonitorService struct {
	mu     sync.Mutex
	conn   *xgb.Conn
	root   xproto.Window
	ch     chan struct{}
	stop   chan struct{}
	pollWg sync.WaitGroup
}

// NewSysMonitor returns the platform monitor service (X11 RandR with a single
// default monitor fallback when RandR is unavailable).
func NewSysMonitor() appservices.MonitorService {
	s := newX11MonitorService()
	if s == nil {
		return &fallbackMonitor{}
	}
	return s
}

// fallbackMonitor returns a single default monitor when RandR is unavailable.
type fallbackMonitor struct{}

func (f *fallbackMonitor) Monitors() ([]appservices.MonitorInfo, error) {
	return []appservices.MonitorInfo{
		{ID: "default", Name: "default", W: 1920, H: 1080, Primary: true},
	}, nil
}
func (f *fallbackMonitor) OnChange() <-chan struct{} { return nil }

// newX11MonitorService connects to the X11 display and starts listening
// for RandR ScreenChangeNotify events. Returns nil if connection fails.
func newX11MonitorService() *x11MonitorService {
	conn, err := xgb.NewConn()
	if err != nil {
		return nil
	}
	setup := xproto.Setup(conn)
	screen := setup.DefaultScreen(conn)
	if screen == nil {
		conn.Close()
		return nil
	}

	// Initialise the RandR extension before any RandR calls.
	if err := randr.Init(conn); err != nil {
		conn.Close()
		return nil
	}

	// Select RandR ScreenChangeNotify events on the root window.
	if err := randr.SelectInputChecked(conn, screen.Root,
		randr.NotifyMaskScreenChange).Check(); err != nil {
		conn.Close()
		return nil
	}

	s := &x11MonitorService{
		conn: conn,
		root: screen.Root,
		ch:   make(chan struct{}, 1),
		stop: make(chan struct{}),
	}
	s.startPolling()
	return s
}

// Monitors returns the list of connected RandR outputs.
func (s *x11MonitorService) Monitors() ([]appservices.MonitorInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	resources, err := randr.GetScreenResources(s.conn, s.root).Reply()
	if err != nil {
		return nil, err
	}

	outputs := resources.Outputs
	// Determine primary output.
	primary, err := randr.GetOutputPrimary(s.conn, s.root).Reply()
	if err != nil {
		primary = nil
	}

	var monitors []appservices.MonitorInfo
	for _, output := range outputs {
		info, err := randr.GetOutputInfo(s.conn, output, 0).Reply()
		if err != nil {
			continue
		}
		if info.Connection != randr.ConnectionConnected {
			continue
		}
		if info.Crtc == 0 {
			continue // output connected but not active
		}

		crtcInfo, err := randr.GetCrtcInfo(s.conn, info.Crtc, 0).Reply()
		if err != nil {
			continue
		}

		name := string(info.Name)
		monitors = append(monitors, appservices.MonitorInfo{
			ID:      name,
			Name:    name,
			X:       int(crtcInfo.X),
			Y:       int(crtcInfo.Y),
			W:       int(crtcInfo.Width),
			H:       int(crtcInfo.Height),
			Primary: primary != nil && primary.Output == output,
		})
	}
	return monitors, nil
}

// OnChange returns a channel that receives when monitors change.
func (s *x11MonitorService) OnChange() <-chan struct{} {
	return s.ch
}

// Close stops polling and releases the X11 connection.
func (s *x11MonitorService) Close() {
	close(s.stop)
	s.pollWg.Wait()
	s.conn.Close()
}

// startPolling launches a goroutine that reads RandR Notify events.
func (s *x11MonitorService) startPolling() {
	s.pollWg.Add(1)
	go func() {
		defer s.pollWg.Done()
		for {
			select {
			case <-s.stop:
				return
			default:
			}
			ev, err := s.conn.WaitForEvent()
			if err != nil {
				return
			}
			if ev == nil {
				continue
			}
			if _, ok := ev.(randr.NotifyEvent); ok {
				select {
				case s.ch <- struct{}{}:
				default:
				}
			}
		}
	}()
}
