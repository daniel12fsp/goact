//go:build nox11

package services

import appservices "toolkit/apps/bar/app/services"

// NewSysMonitor returns a stub monitor service (single default monitor) when
// no X11 support is available.
func NewSysMonitor() appservices.MonitorService {
	return &stubMonitor{}
}

type stubMonitor struct{}

func (s *stubMonitor) Monitors() ([]appservices.MonitorInfo, error) {
	return []appservices.MonitorInfo{
		{ID: "default", Name: "default", W: 1920, H: 1080, Primary: true},
	}, nil
}

func (s *stubMonitor) OnChange() <-chan struct{} { return nil }
