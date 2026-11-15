package microphone

// LevelSource supplies live input without coupling rendering to the host environment.
type LevelSource interface {
	ReadLevel() (volume int, muted bool, err error)
}
