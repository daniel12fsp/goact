package render

import baricons "my_bar/internal/bar/icons"

type IconProvider = baricons.IconProvider

func NewIconProvider() *IconProvider {
	return baricons.NewIconProvider()
}
