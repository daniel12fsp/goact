package main

import (
	"flag"

	app "toolkit/apps/datepicker/app"
	"toolkit/framework"
)

func main() {
	monitorX := flag.Int("monitor-x", 0, "monitor X offset")
	monitorY := flag.Int("monitor-y", 0, "monitor Y offset")
	monitorW := flag.Int("monitor-w", 0, "monitor width")
	monitorH := flag.Int("monitor-h", 0, "monitor height")
	flag.Parse()

	cfg := app.DefaultConfig()
	if *monitorW > 0 {
		cfg.MonitorX = *monitorX
		cfg.MonitorY = *monitorY
		cfg.MonitorW = *monitorW
		cfg.MonitorH = *monitorH
	}
	framework.Main(app.New(cfg))
}
