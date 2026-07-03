package calendar

import (
	"regexp"
	"strconv"
	"time"
)

// durRe matches an RFC 5545 duration: [+|-]P(nW)?(nD)?(T(nH)?(nM)?(nS)?)?
// Weeks are mutually exclusive with the date/time parts per the spec, but we
// accept either form.
var durRe = regexp.MustCompile(`^([+-]?)P(?:(\d+)W)?(?:(\d+)D)?(?:T(?:(\d+)H)?(?:(\d+)M)?(?:(\d+)S)?)?$`)

// parseDuration parses an RFC 5545 DURATION value (e.g. "PT1H30M", "P1D",
// "-PT15M"). Returns ok=false for malformed or empty input.
func parseDuration(s string) (time.Duration, bool) {
	if s == "" {
		return 0, false
	}
	m := durRe.FindStringSubmatch(s)
	if m == nil {
		return 0, false
	}
	neg := m[1] == "-"
	var d time.Duration
	add := func(group string, unit time.Duration) {
		if group == "" {
			return
		}
		n, err := strconv.Atoi(group)
		if err != nil {
			return
		}
		d += time.Duration(n) * unit
	}
	add(m[2], 7*24*time.Hour) // weeks
	add(m[3], 24*time.Hour)   // days
	add(m[4], time.Hour)      // hours
	add(m[5], time.Minute)    // minutes
	add(m[6], time.Second)    // seconds
	if d == 0 {
		return 0, false
	}
	if neg {
		d = -d
	}
	return d, true
}
