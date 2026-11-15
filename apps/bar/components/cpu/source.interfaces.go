package cpu

// UsageSource supplies live input without coupling rendering to the host environment.
type UsageSource interface {
	ReadCPUUsage() (float64, error)
}
