package disk

// UsageSource supplies live input without coupling rendering to the host environment.
type UsageSource interface {
	ReadDiskUsage(mount string) (used, total uint64, err error)
}
