package calendar

import (
	"errors"
	"os"
	"path/filepath"
)

// ConfigPath resolves the calendar config file location.
//
// BAR_CALENDARS_CONFIG overrides the default; otherwise the config lives under
// the user config dir at bar/calendars.json.
func ConfigPath() (string, error) {
	if path := os.Getenv("BAR_CALENDARS_CONFIG"); path != "" {
		return path, nil
	}
	base, err := userConfigDir()
	if err != nil {
		return "", errors.New("resolve user config dir for calendar config")
	}
	return filepath.Join(base, "bar", "calendars.json"), nil
}

// FullExportPath resolves the full calendars export location under the user
// config dir at bar/full_calendars.json.
func FullExportPath() (string, error) {
	base, err := userConfigDir()
	if err != nil {
		return "", errors.New("resolve user config dir for full calendar export")
	}
	return filepath.Join(base, "bar", "full_calendars.json"), nil
}

// CacheDir resolves the calendar cache directory used for raw ICS and the
// consolidated occurrence store.
//
// BAR_CALENDAR_CACHE overrides the default; otherwise it lives under the user
// cache dir at toolkit/bar/calendars.
func CacheDir() (string, error) {
	if dir := os.Getenv("BAR_CALENDAR_CACHE"); dir != "" {
		return dir, nil
	}
	base, err := os.UserCacheDir()
	if err != nil || base == "" {
		return "", errors.New("calendar cache dir unavailable")
	}
	return filepath.Join(base, "toolkit", "bar", "calendars"), nil
}

func userConfigDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	if base == "" {
		return "", errors.New("empty path")
	}
	return base, nil
}
