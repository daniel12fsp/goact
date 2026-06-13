package core

import "toolkit/ferror"

// ResolveLaunchSizes resolves both width and height of a LaunchConfig.
func (c LaunchConfig) ResolveLaunchSizes(baseWidth, baseHeight int) (widthPx, heightPx int, err error) {
	w, err := c.Width.Resolve(baseWidth)
	if err != nil {
		return 0, 0, ferror.ErrorfWith("core", "ResolveLaunchSizes", err, "baseWidth=%d", baseWidth)
	}
	h, err := c.Height.Resolve(baseHeight)
	if err != nil {
		return 0, 0, ferror.ErrorfWith("core", "ResolveLaunchSizes", err, "baseHeight=%d", baseHeight)
	}
	return w, h, nil
}
