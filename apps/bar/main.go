package main

import (
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof" // #nosec G108 -- pprof is behind BAR_PPROF_ADDR env var gate, only for local debugging
	"os"
	"time"

	app "toolkit/apps/bar/app"
	"toolkit/apps/bar/services"
	"toolkit/framework"
)

func main() {
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: bar")
		os.Exit(2)
	}

	// Start pprof HTTP server when BAR_PPROF_ADDR is set.
	if addr := os.Getenv("BAR_PPROF_ADDR"); addr != "" {
		go func() {
			log.Println("bar: pprof enabled")
			srv := &http.Server{
				Addr:        addr,
				ReadTimeout: 5 * time.Second,
			}
			if err := srv.ListenAndServe(); err != nil {
				log.Printf("bar: pprof server: %v", err)
			}
		}()
	}

	// Tray host: the X11 host object serves as both the tray state service
	// (TrayService) and the tray lifecycle (TrayHost); nil when headless.
	traySvc := services.NewSysTray()
	var trayHost app.TrayHost
	if h, ok := traySvc.(app.TrayHost); ok {
		trayHost = h
	}

	// Calendar service is optional: the bar keeps running without it.
	calendarSvc, err := services.NewBarCalendarService()
	if err != nil {
		fmt.Fprintf(os.Stderr, "bar: %v\n", err)
	}

	framework.Main(app.New(app.Config{
		WMService:           services.NewSysWM(),
		CPUService:          services.NewSysCPU(),
		RAMService:          services.NewSysRAM(),
		DiskService:         services.NewSysDisk(),
		BatteryService:      services.NewSysBattery(),
		NotificationService: services.NewSysNotification(),
		VolumeService:       services.NewSysVolume(),
		MicService:          services.NewSysMic(),
		ClockService:        services.NewSysClock(),
		TrayService:         traySvc,
		TrayHost:            trayHost,
		MonitorService:      services.NewSysMonitor(),
		CalendarService:     calendarSvc,
		Notifier:            services.NewDBusNotifier(),
	}))
}
