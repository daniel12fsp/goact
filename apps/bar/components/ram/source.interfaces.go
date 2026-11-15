package ram

// MemorySource supplies live input without coupling rendering to the host environment.
type MemorySource interface {
	ReadMemory() (total, free, available uint64, err error)
}
