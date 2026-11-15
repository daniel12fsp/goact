package datetime

import "time"

// Clock supplies live input without coupling rendering to the host environment.
type Clock interface {
	Now() time.Time
}
