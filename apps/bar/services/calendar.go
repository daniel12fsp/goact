package services

import (
	"fmt"
	"time"

	barapp "toolkit/apps/bar/app/services"
	"toolkit/apps/bar/calendar"
	"toolkit/apps/bar/config"
)

// NewBarCalendarService wires the calendar domain service from user config and
// cache paths and returns it as the bar's CalendarService component. All domain
// logic (fetch, engine, ETags, persistence) lives in the calendar package; this
// function only resolves bar-runtime inputs.
func NewBarCalendarService() (barapp.CalendarService, error) {
	configPath, err := calendar.ConfigPath()
	if err != nil {
		return nil, fmt.Errorf("calendar config path: %w", err)
	}
	loaded, err := config.Load(configPath)
	if err != nil {
		return nil, fmt.Errorf("calendar config: %w", err)
	}
	cacheDir, err := calendar.CacheDir()
	if err != nil {
		return nil, fmt.Errorf("calendar cache dir: %w", err)
	}
	storage, err := calendar.NewFileStorage(cacheDir)
	if err != nil {
		return nil, fmt.Errorf("calendar storage: %w", err)
	}
	fullPath, err := calendar.FullExportPath()
	if err != nil {
		return nil, fmt.Errorf("calendar full export path: %w", err)
	}
	return calendar.NewService(loaded.Sources, storage, time.Now, fullPath, loaded.Location), nil
}
