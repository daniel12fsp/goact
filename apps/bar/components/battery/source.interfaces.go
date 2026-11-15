package battery

// InfoSource supplies live input without coupling rendering to the host environment.
type InfoSource interface {
	ReadBatteryInfo() (capacity int, status string, err error)
}
