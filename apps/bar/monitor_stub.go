//go:build nox11

package main

import appservices "toolkit/apps/bar/app/services"

// newMonitorService returns a stub monitor service (single default monitor).
func newMonitorService() appservices.MonitorService {
	return &stubMonitor{}
}

type stubMonitor struct{}

func (s *stubMonitor) Monitors() ([]appservices.MonitorInfo, error) {
	return []appservices.MonitorInfo{
		{ID: "default", Name: "default", W: 1920, H: 1080, Primary: true},
	}, nil
}

func (s *stubMonitor) OnChange() <-chan struct{} { return nil }
