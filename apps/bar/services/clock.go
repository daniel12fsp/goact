package services

import "time"

// clockLayout is the bar datetime widget's display format.
const clockLayout = "Mon 01(Jan)/02 03:04:05 PM"

// SysClock formats the current system time for the bar datetime widget.
type SysClock struct{}

// NewSysClock creates a clock service backed by the system clock.
func NewSysClock() *SysClock { return &SysClock{} }

func (SysClock) Now() string { return time.Now().Format(clockLayout) }
